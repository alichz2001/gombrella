package errors

import (
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrProfileUnspecified     = errors.InternalServer(v1.ErrorReason_PROFILE_UNSPECIFIED.String(), "unspecified profile error")
	ErrProfileNotFound        = errors.NotFound(v1.ErrorReason_PROFILE_NOT_FOUND.String(), "profile not found")
	ErrProfileInvalidArgument = errors.BadRequest(v1.ErrorReason_PROFILE_INVALID_ARGUMENT.String(), "invalid profile ID")
)
