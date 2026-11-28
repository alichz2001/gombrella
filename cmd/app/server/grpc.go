package server

import (
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/services/todo/api/v1"
	"github.com/alichz2001/gombrella/services/todo/service"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel"
)

// NewGRPCServer new a gRPC app.
func NewGRPCServer(c *conf.Server, todo *service.TodoService, registerer prometheus.Registerer) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	measured := v1.NewTodoServiceServerWithPrometheus(todo, "todo", registerer)
	v1.RegisterTodoServiceServer(srv, v1.NewTodoServiceServerWithTracing(measured, otel.Tracer(traceScope)))
	return srv
}
