package v1_test

import (
	"context"
	"errors"
	"testing"

	"github.com/alichz2001/gombrella/services/todo/api"
	v1 "github.com/alichz2001/gombrella/services/todo/api/v1"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

var errStream = errors.New("stream failed")

type tracingServer struct {
	v1.UnimplementedTodoServiceServer
	seen []trace.SpanContext
}

func (s *tracingServer) GetTodo(ctx context.Context, _ *v1.GetTodoRequest) (*api.Todo, error) {
	s.seen = append(s.seen, trace.SpanContextFromContext(ctx))
	return &api.Todo{}, nil
}

func (s *tracingServer) SyncTodos(stream v1.TodoService_SyncTodosServer) error {
	s.seen = append(s.seen, trace.SpanContextFromContext(stream.Context()))
	return errStream
}

type tracingStream struct {
	grpc.BidiStreamingServer[v1.SyncTodoRequest, v1.TodoEvent]
	ctx context.Context
}

func (s tracingStream) Context() context.Context { return s.ctx }

func TestServerTracing(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })
	tracer := tp.Tracer("test")
	ctx, parent := tracer.Start(context.Background(), "parent")
	defer parent.End()

	base := &tracingServer{}
	http := v1.NewTodoServiceHTTPServerWithTracing(base, tracer)
	if _, err := http.GetTodo(ctx, &v1.GetTodoRequest{}); err != nil {
		t.Fatal(err)
	}
	grpc := v1.NewTodoServiceServerWithTracing(base, tracer)
	if err := grpc.SyncTodos(tracingStream{ctx: ctx}); !errors.Is(err, errStream) {
		t.Fatalf("SyncTodos returned %v, want %v", err, errStream)
	}

	spans := recorder.Ended()
	if len(spans) != 2 || len(base.seen) != 2 {
		t.Fatalf("got %d ended spans and %d handler contexts, want two of each", len(spans), len(base.seen))
	}
	for i, want := range []string{"TodoServiceHTTPServer.GetTodo", "TodoServiceServer.SyncTodos"} {
		span := spans[i]
		if span.Name() != want || !span.Parent().Equal(parent.SpanContext()) || !span.SpanContext().Equal(base.seen[i]) {
			t.Errorf("span %q did not preserve the parent and reach the handler (want %q)", span.Name(), want)
		}
	}
	if spans[1].Status().Code != codes.Error || len(spans[1].Events()) != 1 {
		t.Error("stream span did not record the returned error")
	}
}
