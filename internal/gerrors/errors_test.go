package gerrors

import (
	"errors"
	"fmt"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/grpc/status"
)

func TestWrapPreservesKratosError(t *testing.T) {
	cause := errors.New("original cause")
	base := kerrors.ServiceUnavailable("UNAVAILABLE", "dependency unavailable").
		WithMetadata(map[string]string{"region": "test"}).
		WithCause(cause)
	wrapped := Wrap(base).WithRetryConfig(3, time.Millisecond, time.Second).WithRetryable(true)

	var got *kerrors.Error
	if !errors.As(wrapped, &got) || got != base || !errors.Is(wrapped, cause) {
		t.Fatal("wrapper did not preserve the original Kratos error and cause")
	}
	if status.Code(wrapped) != status.Code(base) || wrapped.Error() != base.Error() {
		t.Fatal("wrapper changed the Kratos status or message")
	}
	var gotWrapper *Error
	if !errors.As(fmt.Errorf("call failed: %w", wrapped), &gotWrapper) || !gotWrapper.Retry().Retryable {
		t.Fatal("retry metadata did not stay on the wrapper")
	}
}

func TestRetryState(t *testing.T) {
	base := Wrap(kerrors.ServiceUnavailable("UNAVAILABLE", "dependency unavailable"))
	withBudget := base.WithRetryConfig(2, time.Millisecond, time.Second)
	want := RetryState{MaxAttempts: 2, InitialBackoff: time.Millisecond, MaxBackoff: time.Second}
	if withBudget.Retry() != want || base.Retry() != (RetryState{}) {
		t.Fatal("retry config was lost or changed the original wrapper")
	}
	want.Attempts = 1
	want.Retryable = true
	if withBudget.WithRetry(want).Retry() != want || withBudget.Retry().Retryable {
		t.Fatal("retry metadata was lost or changed the original wrapper")
	}
}
