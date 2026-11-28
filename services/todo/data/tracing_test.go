package data

import (
	"context"
	"errors"
	"testing"

	"github.com/alichz2001/gombrella/services/todo/biz"
	todoerrors "github.com/alichz2001/gombrella/services/todo/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestTodoRepoTracing(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		_ = tp.Shutdown(context.Background())
	})

	ctx, parent := tp.Tracer("test").Start(context.Background(), "parent")
	defer parent.End()
	// The invalid limit returns before accessing the database.
	_, err := NewTodoRepo(nil).ListTodos(ctx, biz.ListLimit(0))
	if !errors.Is(err, todoerrors.ErrTodoInvalidArgument) {
		t.Fatalf("ListTodos returned %v, want invalid argument", err)
	}

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d ended repository spans, want 1", len(spans))
	}
	span := spans[0]
	if span.Name() != "TodoRepo.ListTodos" || !span.Parent().Equal(parent.SpanContext()) ||
		span.SpanKind() != trace.SpanKindInternal || span.Status().Code != codes.Error {
		t.Errorf("unexpected repository span: %q, %v, %v, parent %v", span.Name(), span.SpanKind(), span.Status(), span.Parent())
	}
}
