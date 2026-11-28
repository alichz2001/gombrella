package server

import (
	"github.com/google/wire"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

const traceScope = "github.com/alichz2001/gombrella/cmd/app/server"

func NewTracer() trace.Tracer {
	return otel.Tracer(traceScope)
}

// ProviderSet is app providers.
var ProviderSet = wire.NewSet(
	NewGRPCServer,
	NewHTTPServer,
	HTTPServerFinalInjector,
	GRPCServerFinalInjector,
	NewTracer,
)
