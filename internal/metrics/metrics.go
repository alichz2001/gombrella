package metrics

import (
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// ProviderSet is app providers.
var ProviderSet_Metrics = wire.NewSet(
	prometheus.NewRegistry,
	wire.Bind(new(prometheus.Registerer), new(*prometheus.Registry)),
	RegisterMetricsHandler,
)

type MetricsHTTP struct{}

func RegisterMetricsHandler(srv *http.Server, registry *prometheus.Registry) MetricsHTTP {
	srv.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	return MetricsHTTP{}
}
