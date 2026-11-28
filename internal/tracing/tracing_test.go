package tracing

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alichz2001/gombrella/internal/conf"
	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestTracerProviderExportsOnCleanup(t *testing.T) {
	requests := make(chan *collector.ExportTraceServiceRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/traces" {
			http.Error(w, "unexpected OTLP request", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(r.Body)
		request := new(collector.ExportTraceServiceRequest)
		if err != nil || proto.Unmarshal(body, request) != nil {
			http.Error(w, "invalid OTLP payload", http.StatusBadRequest)
			return
		}
		requests <- request
		w.Header().Set("Content-Type", "application/x-protobuf")
	}))
	defer server.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "http://unused.invalid/v1/traces")
	t.Setenv("OTEL_SERVICE_NAME", "ignored-service")

	provider, cleanup, err := NewTracerProvider(&conf.Tracing{
		Endpoint: server.URL, ServiceName: "test-service",
	}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	_, span := provider.Tracer("test").Start(context.Background(), "test-span")
	span.End()
	cleanup()

	select {
	case request := <-requests:
		for _, resource := range request.GetResourceSpans() {
			for _, attr := range resource.GetResource().GetAttributes() {
				if attr.GetKey() == "service.name" && attr.GetValue().GetStringValue() == "test-service" {
					for _, scope := range resource.GetScopeSpans() {
						for _, span := range scope.GetSpans() {
							if span.GetName() == "test-span" {
								return
							}
						}
					}
				}
			}
		}
		t.Fatalf("export did not contain the span and service name: %v", request)
	default:
		t.Fatal("cleanup did not flush the span")
	}
}

func TestTracerProviderDisabledWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://unused.invalid")
	provider, cleanup, err := NewTracerProvider(nil, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	_, span := provider.Tracer("test").Start(context.Background(), "disabled")
	defer span.End()
	if span.IsRecording() {
		t.Fatal("tracing should stay off without a configured endpoint")
	}
}
