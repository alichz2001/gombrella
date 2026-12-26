package natsrpc

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const checkSubject = "rpc.test.Health.Check"

type healthServer struct{ started, finished chan struct{} }

func (s healthServer) Check(ctx context.Context, in *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if in.Service == "trace" {
		return nil, status.Error(codes.Aborted, trace.SpanContextFromContext(ctx).TraceID().String())
	}
	switch in.Service {
	case "missing":
		return nil, kerrors.NotFound("SERVICE_NOT_FOUND", "no such service")
	case "coded": // a code with no gRPC equivalent
		return nil, kerrors.New(422, "UNPROCESSABLE", "cannot do that").WithMetadata(map[string]string{"field": "service"})
	case "expired":
		return nil, context.DeadlineExceeded
	case "panic":
		panic("boom")
	case "slow":
		<-ctx.Done()
		return nil, ctx.Err()
	case "huge":
		return nil, status.Error(codes.Internal, strings.Repeat("x", 2<<20))
	case "inflight":
		close(s.started)
		time.Sleep(200 * time.Millisecond)
		close(s.finished)
	}
	md, _ := metadata.FromIncomingContext(ctx)
	if got := md.Get("x-caller"); len(got) != 1 || got[0] != "test" {
		return nil, status.Errorf(codes.InvalidArgument, "x-caller = %q", got)
	}
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

// connect needs a NATS server: TEST_NATS_URL=nats://127.0.0.1:4223.
func connect(t *testing.T) *nats.Conn {
	t.Helper()
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("TEST_NATS_URL not set")
	}
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	return nc
}

const holdSubject = "rpc.test.Pool.Hold"

// held is a handler that stays busy until release is closed, and its caller.
type held struct {
	nc      *nats.Conn
	started chan struct{}
	release chan struct{}
	results chan error
	calls   atomic.Int32
}

func (h *held) hold(context.Context, *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	h.calls.Add(1)
	h.started <- struct{}{}
	<-h.release
	return &healthpb.HealthCheckResponse{}, nil
}

// send calls the handler and puts the outcome in results.
func (h *held) send(ctx context.Context) {
	h.results <- Request(ctx, h.nc, holdSubject, &healthpb.HealthCheckRequest{}, &healthpb.HealthCheckResponse{}, nil)
}

// holdPool returns once one call occupies the only worker of a pool with room for one more.
func holdPool(t *testing.T) (h *held, ctx context.Context, stop func()) {
	t.Helper()
	h = &held{
		nc:      connect(t),
		started: make(chan struct{}, 8),
		release: make(chan struct{}),
		results: make(chan error, 8),
	}
	stop, err := Serve(h.nc, "test.Pool", Pool{Workers: 1, Backlog: 1}, nil, Unary(holdSubject, h.hold))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	go h.send(ctx)
	<-h.started
	return h, ctx, stop
}

// signalAfter closes done once f returns.
func signalAfter(f func(), done chan struct{}) {
	f()
	close(done)
}

func TestPoolRejectsBeyondBacklog(t *testing.T) {
	h, ctx, stop := holdPool(t)

	go h.send(ctx) // one of these two waits for the worker,
	go h.send(ctx) // the other finds the backlog full.
	if err := <-h.results; !errors.Is(err, ErrServerBusy) {
		t.Fatalf("full pool: %v, want ErrServerBusy", err)
	}
	close(h.release)
	for range 2 {
		if err := <-h.results; err != nil {
			t.Fatalf("admitted call: %v", err)
		}
	}
	stop()
	if got := h.calls.Load(); got != 2 {
		t.Fatalf("%d calls ran, want 2", got)
	}
}

func TestPoolSkipsCallThatExpiredWaiting(t *testing.T) {
	h, _, stop := holdPool(t)
	short, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	go h.send(short)
	if err := <-h.results; !errors.Is(err, ErrDeadlineExceeded) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiting call: %v, want ErrDeadlineExceeded", err)
	}
	time.Sleep(50 * time.Millisecond) // let the server's copy of the deadline pass too
	close(h.release)
	if err := <-h.results; err != nil {
		t.Fatalf("running call: %v", err)
	}
	stop()
	if got := h.calls.Load(); got != 1 {
		t.Fatalf("%d calls ran, want 1: the other caller had already given up", got)
	}
}

func TestStopFinishesWaitingCalls(t *testing.T) {
	h, ctx, stop := holdPool(t)
	go h.send(ctx)                     // waits for the worker
	time.Sleep(100 * time.Millisecond) // let it reach the server

	stopped := make(chan struct{})
	go signalAfter(stop, stopped)
	select {
	case <-stopped:
		t.Fatal("stop returned with calls unfinished")
	case <-time.After(100 * time.Millisecond):
	}
	close(h.release)
	for range 2 {
		if err := <-h.results; err != nil {
			t.Fatalf("call received before stop: %v", err)
		}
	}
	<-stopped
	if got := h.calls.Load(); got != 2 {
		t.Fatalf("%d calls ran, want 2", got)
	}
}

func TestStopAfterConnClosed(t *testing.T) {
	nc := connect(t)
	stop, err := Serve(nc, "test.Closed", Pool{}, nil, Unary("rpc.test.Closed.Check", healthServer{}.Check))
	if err != nil {
		t.Fatal(err)
	}
	nc.Close()

	stopped := make(chan struct{})
	go signalAfter(stop, stopped)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stop hangs on a closed connection")
	}
	stop() // a second stop does nothing
}

// jsonOrProto reads protobuf JSON from senders that say so, protobuf from the rest.
func jsonOrProto(header nats.Header, data []byte, msg proto.Message) error {
	switch header.Get("Content-Type") {
	case "application/json":
		return protojson.Unmarshal(data, msg)
	case "text/plain":
		return kerrors.New(415, "UNSUPPORTED_CONTENT", "plain text is not supported")
	}
	return DecodeProto(header, data, msg)
}

// rawRequest sends data as a foreign client would and returns the error reply.
func rawRequest(t *testing.T, ctx context.Context, nc *nats.Conn, contentType, data string) *kerrors.Status {
	t.Helper()
	reply, err := nc.RequestMsgWithContext(ctx, &nats.Msg{
		Subject: checkSubject,
		Header:  nats.Header{"Content-Type": {contentType}, "x-caller": {"test"}},
		Data:    []byte(data),
	})
	if err != nil {
		t.Fatal(err)
	}
	st := &kerrors.Status{}
	if err := proto.Unmarshal(reply.Data, st); err != nil {
		t.Fatal(err)
	}
	return st
}

func refuse(nats.Header, []byte, proto.Message) error { return errors.New("refused by decoder") }

func TestCustomDecoder(t *testing.T) {
	nc := connect(t)
	stop, err := Serve(nc, "test.Health", Pool{}, jsonOrProto, Unary(checkSubject, healthServer{}.Check))
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Senders that are not the generated client.
	for _, c := range []struct {
		contentType, data string
		code              int32
		reason            string
	}{
		{"application/json", `{"service":"missing"}`, 404, "SERVICE_NOT_FOUND"}, // the handler saw the JSON field
		{"application/json", `{`, 400, "NATS_BAD_REQUEST"},
		{"text/plain", `hi`, 415, "UNSUPPORTED_CONTENT"}, // the decoder's own error
	} {
		if st := rawRequest(t, ctx, nc, c.contentType, c.data); st.Code != c.code || st.Reason != c.reason {
			t.Fatalf("%s %s: %d %s, want %d %s", c.contentType, c.data, st.Code, st.Reason, c.code, c.reason)
		}
	}

	// The client decodes replies with the decoder it is given.
	ctx = metadata.AppendToOutgoingContext(ctx, "x-caller", "test")
	err = Request(ctx, nc, checkSubject, &healthpb.HealthCheckRequest{}, &healthpb.HealthCheckResponse{}, refuse)
	if !errors.Is(err, ErrInternal) || !strings.Contains(err.Error(), "refused by decoder") {
		t.Fatalf("client decoder: %v, want its error", err)
	}
}

// check asks the server about service.
func check(ctx context.Context, nc *nats.Conn, service string) (*healthpb.HealthCheckResponse, error) {
	out := new(healthpb.HealthCheckResponse)
	return out, Request(ctx, nc, checkSubject, &healthpb.HealthCheckRequest{Service: service}, out, nil)
}

// checkInto is check for a goroutine: it reports only the error.
func checkInto(ctx context.Context, nc *nats.Conn, service string, result chan<- error) {
	_, err := check(ctx, nc, service)
	result <- err
}

func TestUnary(t *testing.T) {
	nc := connect(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-caller", "test")

	if _, err := check(ctx, nc, ""); !errors.Is(err, ErrUnavailable) || !errors.Is(err, nats.ErrNoResponders) {
		t.Fatalf("no server: %v, want ErrUnavailable", err)
	}
	canceled, cancelNow := context.WithCancel(ctx)
	cancelNow()
	if _, err := check(canceled, nc, ""); !errors.Is(err, ErrCanceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v, want ErrCanceled", err)
	}

	server := healthServer{started: make(chan struct{}), finished: make(chan struct{})}
	method := Unary(checkSubject, server.Check)
	stop, err := Serve(nc, "test.Health", Pool{}, nil, method)
	if err != nil {
		t.Fatal(err)
	}

	traced := trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	}))
	if _, err = check(traced, nc, "trace"); status.Convert(err).Message() != (trace.TraceID{1}).String() {
		t.Fatalf("handler saw trace %v, want the caller's", err)
	}

	res, err := check(ctx, nc, "")
	if err != nil || res.Status != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("Check = %v, %v", res, err)
	}
	_, err = check(ctx, nc, "missing")
	if status.Code(err) != codes.NotFound || kerrors.Reason(err) != "SERVICE_NOT_FOUND" {
		t.Fatalf("kratos error = %v (reason %q)", err, kerrors.Reason(err))
	}
	_, err = check(ctx, nc, "coded")
	got := new(kerrors.Error)
	if !errors.As(err, &got) || got.Code != 422 || got.Reason != "UNPROCESSABLE" || got.Metadata["field"] != "service" {
		t.Fatalf("handler's error = %v, want it unchanged", err)
	}
	if _, err = check(ctx, nc, "expired"); !errors.Is(err, ErrDeadlineExceeded) {
		t.Fatalf("handler context error: %v, want ErrDeadlineExceeded", err)
	}
	if _, err = check(ctx, nc, "panic"); !errors.Is(err, ErrInternal) {
		t.Fatalf("panic: %v, want ErrInternal", err)
	}
	short, cancelShort := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancelShort()
	if _, err = check(short, nc, "slow"); !errors.Is(err, ErrDeadlineExceeded) {
		t.Fatalf("deadline: %v, want ErrDeadlineExceeded", err)
	}
	for _, name := range []string{strings.Repeat("x", 2<<20), "huge"} { // request, then reply, over the NATS limit
		if _, err = check(ctx, nc, name); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("oversize: %v, want ErrMessageTooLarge", err)
		}
	}

	inflight := make(chan error, 1)
	go checkInto(ctx, nc, "inflight", inflight)
	<-server.started

	// The handler's context carries the caller's deadline, so stop does not hang on "slow".
	done := make(chan struct{})
	go signalAfter(stop, done)
	select {
	case <-done:
		select {
		case <-server.finished:
		default:
			t.Fatal("stop returned before the running handler finished")
		}
	case <-ctx.Done():
		t.Fatal("stop did not return")
	}
	if err := <-inflight; err != nil {
		t.Fatalf("request running during stop: %v", err)
	}
	if _, err := check(ctx, nc, ""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("after stop: %v, want ErrUnavailable", err)
	}

	nc.Close()
	if _, err := Serve(nc, "test.Health", Pool{}, nil, method); err == nil {
		t.Fatal("Serve on a closed connection: want error")
	}
}
