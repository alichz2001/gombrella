package registrar

import (
	v1 "github.com/alichz2001/gombrella/services/todo/api/v1"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

var ProviderSet_RegistrarTodoHTTP = wire.NewSet(RegisterTodoServiceHTTPServer)
var ProviderSet_RegistrarTodoGRPC = wire.NewSet(RegisterTodoServiceGRPCServer)

type TodoHTTP struct{}
type TodoGRPC struct{}

func RegisterTodoServiceHTTPServer(srv *http.Server, todo *service.TodoService, registry *prometheus.Registry, tracer trace.Tracer) TodoHTTP {
	measured := v1.NewTodoServiceHTTPServerWithMetrics(todo, "todo", registry)
	v1.RegisterTodoServiceHTTPServer(srv, v1.NewTodoServiceHTTPServerWithTracing(measured, tracer))
	return TodoHTTP{}
}

func RegisterTodoServiceGRPCServer(srv *grpc.Server, todo *service.TodoService, registry prometheus.Registerer, tracer trace.Tracer) TodoGRPC {
	measured := v1.NewTodoServiceServerWithMetrics(todo, "todo", registry)
	v1.RegisterTodoServiceServer(srv, v1.NewTodoServiceServerWithTracing(measured, tracer))
	return TodoGRPC{}
}
