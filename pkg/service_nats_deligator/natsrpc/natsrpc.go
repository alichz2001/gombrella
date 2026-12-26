// Package natsrpc is the NATS request-reply runtime of the code that
// service_nats_deligator generates. Anyone allowed to publish on a subject can
// call its method, so restrict it with NATS permissions. Interceptors do not
// run and gRPC call options are ignored. Calls fail with Kratos errors.
package natsrpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

const (
	// statusHeader marks a reply whose body is a Kratos errors.Status, not a response.
	statusHeader = "Rpc-Status"
	// timeoutHeader carries the caller's remaining time, so the handler stops with it.
	timeoutHeader = "Rpc-Timeout"
	// defaultTimeout bounds calls without a deadline: NATS does not report a server that dies mid-call.
	defaultTimeout = 30 * time.Second
	// Pool defaults.
	defaultWorkers = 64
	defaultBacklog = 256
)

// traceContext carries the caller's span, so both sides of a call share one trace.
var traceContext propagation.TraceContext

// Decoder fills msg from what was received: a request on a server, a reply on a client.
type Decoder func(header nats.Header, data []byte, msg proto.Message) error

// DecodeProto is the default Decoder: the protobuf wire format.
func DecodeProto(_ nats.Header, data []byte, msg proto.Message) error {
	return proto.Unmarshal(data, msg)
}

// apply runs d, or DecodeProto when d is nil.
func (d Decoder) apply(header nats.Header, data []byte, msg proto.Message) error {
	if d == nil {
		d = DecodeProto
	}
	return d(header, data, msg)
}

// Request sends in on subject and waits for the reply, which decode reads into out.
func Request(ctx context.Context, nc *nats.Conn, subject string, in, out proto.Message, decode Decoder) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
	}
	data, err := proto.Marshal(in)
	if err != nil {
		return because(ErrInternal, err)
	}
	res, err := nc.RequestMsgWithContext(ctx, &nats.Msg{Subject: subject, Header: outgoingHeader(ctx), Data: data})
	if err != nil {
		return requestError(subject, err)
	}
	if res.Header.Get(statusHeader) != "" {
		return replyError(res.Data)
	}
	if err := decode.apply(res.Header, res.Data, out); err != nil {
		return ownOr(ErrInternal, fmt.Errorf("decode response: %w", err))
	}
	return nil
}

// outgoingHeader carries the caller's metadata, remaining time and span. ctx has a deadline.
func outgoingHeader(ctx context.Context) nats.Header {
	// shortcut: "-bin" metadata is not base64-encoded, so raw bytes get mangled; encode it if anything sends it.
	header := nats.Header{}
	md, _ := metadata.FromOutgoingContext(ctx)
	for k, v := range md {
		header[k] = v
	}
	deadline, _ := ctx.Deadline()
	header.Set(timeoutHeader, time.Until(deadline).String())
	span := propagation.MapCarrier{}
	traceContext.Inject(ctx, span)
	for k, v := range span {
		header.Set(k, v)
	}
	return header
}

// Method is one subject and the handler that answers it.
type Method struct {
	subject string
	handle  func(context.Context, *nats.Msg, Decoder) (proto.Message, error)
}

// message is a pointer to T that is a protobuf message.
type message[T any] interface {
	*T
	proto.Message
}

// unary is a typed handler that knows its request type.
type unary[Req any, P message[Req], Res proto.Message] func(context.Context, P) (Res, error)

func (f unary[Req, P, Res]) handle(ctx context.Context, msg *nats.Msg, decode Decoder) (proto.Message, error) {
	in := P(new(Req))
	if err := decode.apply(msg.Header, msg.Data, in); err != nil {
		return nil, ownOr(ErrBadRequest, err)
	}
	return f(ctx, in)
}

// Unary answers subject with f.
func Unary[Req any, P message[Req], Res proto.Message](subject string, f func(context.Context, P) (Res, error)) Method {
	return Method{subject, unary[Req, P, Res](f).handle}
}

// Pool sizes the workers of one Serve call. Zero or less takes the default.
type Pool struct {
	Workers int // calls handled at once
	Backlog int // calls that may wait for a worker; beyond that they get ResourceExhausted
}

// Serve answers methods, sharing each subject's requests with the other members
// of queue, and reads them with decode (nil means protobuf). stop stops receiving
// and waits for received calls; it does not close nc.
func Serve(nc *nats.Conn, queue string, pool Pool, decode Decoder, methods ...Method) (stop func(), err error) {
	s := newServer(pool, decode)
	for _, m := range methods {
		if err := s.subscribe(nc, queue, m); err != nil {
			s.stop()
			return nil, err
		}
	}
	// Return only once the NATS server knows the subscriptions.
	if err := nc.Flush(); err != nil {
		s.stop()
		return nil, err
	}
	return sync.OnceFunc(s.stop), nil
}

// server is one Serve call: subscriptions put jobs in a queue, workers answer them.
type server struct {
	subs      []*nats.Subscription
	receiving sync.WaitGroup // subscriptions that can still add a job
	jobs      chan job       // jobs waiting for a worker
	workers   sync.WaitGroup
	decode    Decoder
}

// newServer starts the workers.
func newServer(pool Pool, decode Decoder) *server {
	s := &server{jobs: make(chan job, cmp.Or(max(pool.Backlog, 0), defaultBacklog)), decode: decode}
	for range cmp.Or(max(pool.Workers, 0), defaultWorkers) {
		s.workers.Add(1)
		go s.work()
	}
	return s
}

func (s *server) work() {
	defer s.workers.Done()
	for j := range s.jobs {
		j.answer(s.decode)
	}
}

func (s *server) subscribe(nc *nats.Conn, queue string, m Method) error {
	sub, err := nc.QueueSubscribe(m.subject, queue, endpoint{m, s.jobs}.receive)
	if err != nil {
		return err
	}
	s.receiving.Add(1)
	// nats.go calls this once, after the subscription's last message.
	sub.SetClosedHandler(s.subscriptionClosed)
	s.subs = append(s.subs, sub)
	return nil
}

func (s *server) subscriptionClosed(string) {
	s.receiving.Done()
}

// stop stops receiving, then lets the workers finish every job already received.
func (s *server) stop() {
	for _, sub := range s.subs {
		if err := sub.Drain(); err != nil {
			slog.Error("natsrpc: drain", "subject", sub.Subject, "error", err)
		}
	}
	s.receiving.Wait()
	close(s.jobs) // safe: nothing adds a job any more
	s.workers.Wait()
}

// endpoint receives the requests of one method.
type endpoint struct {
	method Method
	jobs   chan<- job
}

func (e endpoint) receive(msg *nats.Msg) {
	select {
	case e.jobs <- job{msg: msg, method: e.method, received: time.Now()}:
	default:
		_ = msg.RespondMsg(errorReply(ErrServerBusy))
	}
}

// job is one received request.
type job struct {
	msg      *nats.Msg
	method   Method
	received time.Time
}

// answer runs the handler and replies with its response or its error.
func (j job) answer(decode Decoder) {
	data, err := j.run(decode)
	res := &nats.Msg{Data: data}
	if err != nil {
		res = errorReply(handlerError(err))
	}
	if err := j.msg.RespondMsg(res); err != nil {
		// Typically a reply over the payload limit; tell the caller instead of letting it time out.
		_ = j.msg.RespondMsg(errorReply(because(ErrMessageTooLarge, err)))
	}
}

// run calls the handler and encodes its response.
func (j job) run(decode Decoder) (data []byte, err error) {
	defer recoverPanic(j.msg.Subject, &err)

	ctx, cancel := incomingContext(j.msg.Header, j.received)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err // the caller gave up while the job waited
	}
	res, err := j.method.handle(ctx, j.msg, decode)
	if err != nil {
		return nil, err
	}
	return proto.Marshal(res)
}

// incomingContext rebuilds the caller's context from what outgoingHeader wrote.
// The caller's time runs from received, so it includes the wait for a worker.
func incomingContext(header nats.Header, received time.Time) (context.Context, context.CancelFunc) {
	timeout := defaultTimeout
	md := metadata.MD{}
	for k, v := range header {
		if k != timeoutHeader {
			md.Append(k, v...)
		} else if d, err := time.ParseDuration(header.Get(k)); err == nil {
			timeout = d
		}
	}
	// NATS header keys are case-sensitive, so read the exact keys Request wrote.
	span := propagation.MapCarrier{}
	for _, k := range traceContext.Fields() {
		span[k] = header.Get(k)
	}
	remote := traceContext.Extract(context.Background(), span)
	return context.WithDeadline(metadata.NewIncomingContext(remote, md), received.Add(timeout))
}

// recoverPanic, deferred, turns a handler panic into ErrInternal: one bad
// request must not take the process down. The network gRPC server recovers too.
func recoverPanic(subject string, err *error) {
	if p := recover(); p != nil {
		slog.Error("natsrpc: handler panic", "subject", subject, "panic", p, "stack", string(debug.Stack()))
		*err = because(ErrInternal, errors.New("handler panicked"))
	}
}
