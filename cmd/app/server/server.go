package server

import (
	"github.com/google/wire"
	"go.opentelemetry.io/otel/trace"
)

const traceScope = "github.com/alichz2001/gombrella/cmd/app/server"

func NewTracer(provider trace.TracerProvider) trace.Tracer {
	return provider.Tracer(traceScope)
}

// ProviderSet is app providers.
var ProviderSet = wire.NewSet(
	NewGRPCServer,
	NewHTTPServer,
	HTTPServerFinalInjector,
	GRPCServerFinalInjector,
	EventsServerFinalInjector,
	NATSServerFinalInjector,
	NewNATSConn,
	NewNATSPool,
	NewNATSDecoder,
	NewTracer,
)
