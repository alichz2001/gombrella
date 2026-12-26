package biz

import "github.com/alichz2001/gombrella/internal/gerrors"

var (
	// ErrNotificatorNotFound indicates the requested notificator was not found.
	ErrNotificatorNotFound = gerrors.New("notificator: notificator not found",
		gerrors.WithReason(int32(v1.ErrorReason_ERROR_REASON_NOT_FOUND)),
	)

	// ErrNotificatorInvalidArgument indicates invalid argument.
	ErrNotificatorInvalidArgument = gerrors.New("notificator: invalid argument",
		gerrors.WithReason(int32(v1.ErrorReason_ERROR_REASON_INVALID_ARGUMENT)),
	)

	// ErrNotificatorInternal indicates internal error.
	ErrNotificatorInternal = gerrors.New("notificator: internal error",
		gerrors.WithReason(int32(v1.ErrorReason_ERROR_REASON_INTERNAL)),
	)

	// ErrHealthNotFound indicates health check was not found.
	ErrHealthNotFound = gerrors.New("health: health check not found",
		gerrors.WithReason(int32(v1.ErrorReason_ERROR_REASON_NOT_FOUND)),
	)

	// ErrHealthInternal indicates health check internal error.
	ErrHealthInternal = gerrors.New("health: internal error",
		gerrors.WithReason(int32(v1.ErrorReason_ERROR_REASON_INTERNAL)),
	)
)
