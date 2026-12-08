// Package gerrors adds local retry information to Kratos errors.
package gerrors

import (
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/grpc/status"
)

type Error struct {
	err   *kerrors.Error
	retry RetryState
}

// Wrap adds retry information without changing the Kratos error. It returns nil for nil input.
func Wrap(err *kerrors.Error) *Error {
	if err == nil {
		return nil
	}
	return &Error{err: err}
}

func (e *Error) Error() string              { return e.err.Error() }
func (e *Error) Unwrap() error              { return e.err }
func (e *Error) GRPCStatus() *status.Status { return e.err.GRPCStatus() }
