package metrics

import (
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
)

// ProviderSet is app providers.
var ProviderSet_Metrics = wire.NewSet(
	prometheus.NewRegistry,
	wire.Bind(new(prometheus.Registerer), new(*prometheus.Registry)),
)
