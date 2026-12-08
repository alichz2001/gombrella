package outbound_wrapper

import (
	"net/http"
	"time"

	"github.com/alichz2001/gombrella/internal/gerrors"
	kerrors "github.com/go-kratos/kratos/v3/errors"
)

var (
	// A retry budget does not make the operation safe to replay.
	ErrUnavailable = gerrors.Wrap(kerrors.ServiceUnavailable(enumReason(ErrorReason_OUTBOUND_UNAVAILABLE), "upstream service unavailable")).
			WithRetryConfig(3, 100*time.Millisecond, 400*time.Millisecond)
	ErrDeadlineExceeded = gerrors.Wrap(kerrors.GatewayTimeout(enumReason(ErrorReason_OUTBOUND_DEADLINE_EXCEEDED), "upstream call deadline exceeded"))

	ErrCanceled        = gerrors.Wrap(kerrors.New(499, enumReason(ErrorReason_OUTBOUND_CANCELED), "upstream call canceled"))
	ErrRateLimited     = gerrors.Wrap(kerrors.New(http.StatusTooManyRequests, enumReason(ErrorReason_OUTBOUND_RATE_LIMITED), "upstream rate limit exceeded"))
	ErrAuthFailed      = gerrors.Wrap(kerrors.New(http.StatusBadGateway, enumReason(ErrorReason_OUTBOUND_AUTH_FAILED), "upstream authentication failed"))
	ErrInvalidResponse = gerrors.Wrap(kerrors.New(http.StatusBadGateway, enumReason(ErrorReason_OUTBOUND_INVALID_RESPONSE), "invalid upstream response"))
	ErrUnknown         = gerrors.Wrap(kerrors.InternalServer(enumReason(ErrorReason_OUTBOUND_UNKNOWN), "unexpected outbound call failure"))
)

func enumReason(reason ErrorReason) string {
	return ErrorReason_name[int32(reason)]
}
