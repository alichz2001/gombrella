package server

import (
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
)

// ProviderSet is app providers.
var ProviderSet = wire.NewSet(
	NewGRPCServer,
	NewHTTPServer,
	prometheus.NewRegistry,
	wire.Bind(new(prometheus.Registerer), new(*prometheus.Registry)),
)
