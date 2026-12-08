package outbound_wrapper

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/alichz2001/gombrella/internal/gerrors"
)

// FromTransport classifies failures from the network, not from an upstream response.
func FromTransport(err error) *gerrors.Error {
	var timeout net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return ErrCanceled
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
		return ErrDeadlineExceeded
	default:
		return ErrUnavailable
	}
}

// FromHTTPStatus maps common upstream statuses. Nil means the provider owns the mapping.
func FromHTTPStatus(code int) *gerrors.Error {
	switch {
	case code == http.StatusTooManyRequests:
		return ErrRateLimited
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return ErrAuthFailed
	case code == http.StatusGatewayTimeout || code == http.StatusRequestTimeout:
		return ErrDeadlineExceeded
	case code >= 500 && code < 600:
		return ErrUnavailable
	default:
		return nil
	}
}
