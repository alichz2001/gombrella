package tracing

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/google/wire"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.39.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

var ProviderSet_Tracing = wire.NewSet(NewTracerProvider)

// NewTracerProvider enables OTLP/HTTP export when an endpoint is configured.
func NewTracerProvider(cfg *conf.Tracing, logger *slog.Logger) (trace.TracerProvider, func(), error) {
	if cfg.GetEndpoint() == "" {
		return noop.NewTracerProvider(), func() {}, nil
	}

	endpoint, err := url.Parse(cfg.GetEndpoint())
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") ||
		endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, nil, fmt.Errorf("tracing.endpoint must be an absolute HTTP(S) URL without credentials, a query, or a fragment")
	}
	if endpoint.Path == "" || endpoint.Path == "/" {
		endpoint.Path = "/v1/traces"
	}
	serviceName := cfg.GetServiceName()
	if serviceName == "" {
		serviceName = "gombrella"
	}
	res := resource.NewSchemaless(semconv.ServiceName(serviceName))
	exporter, err := otlptracehttp.New(context.Background(), otlptracehttp.WithEndpointURL(endpoint.String()), otlptracehttp.WithHeaders(nil))
	if err != nil {
		return nil, nil, fmt.Errorf("start OTLP trace exporter: %w", err)
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithBatcher(exporter))
	return provider, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := provider.Shutdown(ctx); err != nil {
			logger.Warn("failed to shut down OpenTelemetry tracing", "err", err)
		}
	}, nil
}
