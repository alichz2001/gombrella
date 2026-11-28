package registrar

import (
	"context"
	"errors"
	"testing"

	"github.com/alichz2001/gombrella/services/profile/api"
	profilev1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

var errGetProfile = errors.New("get profile failed")

type tracingProfileServer struct {
	profilev1.UnimplementedProfileServiceServer
	seen trace.SpanContext
}

func (s *tracingProfileServer) GetProfile(ctx context.Context, _ *profilev1.GetProfileRequest) (*api.Profile, error) {
	s.seen = trace.SpanContextFromContext(ctx)
	return nil, errGetProfile
}

func TestTracedProfileClient(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })
	tracer := tp.Tracer("test")
	ctx, parent := tracer.Start(context.Background(), "TodoServiceHTTPServer.ListTodos")
	defer parent.End()

	server := &tracingProfileServer{}
	if _, err := NewTracedProfileClient(server, tracer).GetProfile(ctx, &profilev1.GetProfileRequest{}); !errors.Is(err, errGetProfile) {
		t.Fatalf("GetProfile returned %v, want %v", err, errGetProfile)
	}
	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d ended spans, want 1", len(spans))
	}
	span := spans[0]
	if span.Name() != "ProfileServiceClient.GetProfile" || span.SpanKind() != trace.SpanKindInternal ||
		!span.Parent().Equal(parent.SpanContext()) || !span.SpanContext().Equal(server.seen) ||
		span.Status().Code != codes.Error || len(span.Events()) != 1 {
		t.Fatalf("unexpected Profile client span: %q, kind %v, parent %v, status %v", span.Name(), span.SpanKind(), span.Parent(), span.Status())
	}
}
