package gerrors

import "time"

// RetryState holds retry metadata. Attempts and MaxAttempts include the initial call.
// Retryable must only be set when repeating the operation is safe.
type RetryState struct {
	Retryable      bool
	Attempts       int
	MaxAttempts    int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
}

// WithRetryable marks whether the operation is safe to repeat without changing its attempt budget.
func (e *Error) WithRetryable(retryable bool) *Error {
	state := e.Retry()
	state.Retryable = retryable
	return e.WithRetry(state)
}

// WithRetryConfig sets the attempt budget and backoff without opting any operation into retries.
// The budget includes the initial attempt. Set both backoffs to zero for no delay.
func (e *Error) WithRetryConfig(maxAttempts int, initialBackoff, maxBackoff time.Duration) *Error {
	state := e.Retry()
	state.MaxAttempts = maxAttempts
	state.InitialBackoff = initialBackoff
	state.MaxBackoff = maxBackoff
	return e.WithRetry(state)
}

func (e Error) WithRetry(state RetryState) *Error {
	e.retry = state
	return &e
}

func (e *Error) Retry() RetryState { return e.retry }
