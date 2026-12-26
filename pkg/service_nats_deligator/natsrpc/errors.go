package natsrpc

import (
	"context"
	"errors"
	"fmt"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/proto"
)

// The transport's own errors; match them with errors.Is. A handler's Kratos
// error is not replaced by one of these: it reaches the caller as it is.
var (
	ErrBadRequest       = kerrors.BadRequest("NATS_BAD_REQUEST", "cannot decode request")
	ErrMessageTooLarge  = kerrors.New(413, "NATS_MESSAGE_TOO_LARGE", "message is over the NATS payload limit")
	ErrServerBusy       = kerrors.TooManyRequests("NATS_SERVER_BUSY", "server is busy")
	ErrCanceled         = kerrors.ClientClosed("NATS_CANCELED", "call canceled")
	ErrInternal         = kerrors.InternalServer("NATS_INTERNAL", "NATS call failed")
	ErrStreaming        = kerrors.New(501, "NATS_STREAMING_UNSUPPORTED", "streaming is not supported over NATS request-reply")
	ErrUnavailable      = kerrors.ServiceUnavailable("NATS_UNAVAILABLE", "no reply over NATS")
	ErrDeadlineExceeded = kerrors.GatewayTimeout("NATS_DEADLINE_EXCEEDED", "call deadline exceeded")
)

// because is kind, saying why. errors.Is matches both kind and cause.
func because(kind *kerrors.Error, cause error) *kerrors.Error {
	err := kind.WithCause(cause) // a copy
	err.Message += ": " + cause.Error()
	return err
}

// ownOr returns the Kratos error already in err, or else kind because of err.
func ownOr(kind *kerrors.Error, err error) *kerrors.Error {
	if own := new(kerrors.Error); errors.As(err, &own) {
		return own
	}
	return because(kind, err)
}

// handlerError is how a handler's error reaches the caller.
func handlerError(err error) *kerrors.Error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return ownOr(ErrDeadlineExceeded, err)
	case errors.Is(err, context.Canceled):
		return ownOr(ErrCanceled, err)
	}
	return kerrors.FromError(err)
}

// requestError classifies a request that got no reply.
func requestError(subject string, err error) *kerrors.Error {
	cause := fmt.Errorf("%s: %w", subject, err)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return because(ErrDeadlineExceeded, cause)
	case errors.Is(err, context.Canceled):
		return because(ErrCanceled, cause)
	case errors.Is(err, nats.ErrMaxPayload):
		return because(ErrMessageTooLarge, cause)
	default:
		return because(ErrUnavailable, cause)
	}
}

// errorReply carries err as a Kratos Status.
func errorReply(err *kerrors.Error) *nats.Msg {
	data, marshalErr := proto.Marshal(&err.Status)
	if marshalErr != nil {
		data, _ = proto.Marshal(&ErrInternal.Status)
	}
	return &nats.Msg{Header: nats.Header{statusHeader: {"error"}}, Data: data}
}

// replyError is the error that an errorReply carried.
func replyError(data []byte) error {
	err := new(kerrors.Error)
	if decodeErr := proto.Unmarshal(data, &err.Status); decodeErr != nil {
		return because(ErrInternal, decodeErr)
	}
	return err
}
