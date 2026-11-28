package server

import (
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/services/todo/api/v1"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.einride.tech/aip/fieldbehavior"
	"go.opentelemetry.io/otel"
	"google.golang.org/protobuf/proto"
)

// NewHTTPServer new an HTTP app.
func NewHTTPServer(c *conf.Server, todo *service.TodoService, registry *prometheus.Registry) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			validate.Validator(func(req any) error {
				if msg, ok := req.(proto.Message); ok {
					if err := fieldbehavior.ValidateRequiredFields(msg); err != nil {
						return err
					}
				}
				return nil
			}),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := http.NewServer(opts...)
	measured := v1.NewTodoServiceHTTPServerWithPrometheus(todo, "todo", registry)
	v1.RegisterTodoServiceHTTPServer(srv, v1.NewTodoServiceHTTPServerWithTracing(measured, otel.Tracer(traceScope)))
	srv.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	return srv
}
