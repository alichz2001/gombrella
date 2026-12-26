package registrar

import (
	"log/slog"
	"slices"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/internal/eventbus/outbox"
	v1 "github.com/alichz2001/gombrella/services/todo/api/v1"
	"github.com/alichz2001/gombrella/services/todo/data"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

var ProviderSet_RegistrarTodoHTTP = wire.NewSet(RegisterTodoServiceHTTPServer)
var ProviderSet_RegistrarTodoGRPC = wire.NewSet(RegisterTodoServiceGRPCServer)
var ProviderSet_RegistrarTodoOutbox = wire.NewSet(RegisterTodoOutbox)

type TodoHTTP struct{}
type TodoGRPC struct{}
type TodoOutbox struct{}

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

const defaultPollInterval = time.Second

// RegisterTodoOutbox creates the todo outbox tables and adds the todo outbox
// forwarder to the events router. The tables are created even when the forwarder
// is disabled, because the todo repo still writes to them.
func RegisterTodoOutbox(r *eventbus.Router, d *data.Data, bus *eventbus.Bus, c *conf.Events, logger *slog.Logger) (TodoOutbox, error) {
	wlog := watermill.NewSlogLogger(logger)
	if err := outbox.InitSchema("todo", d.SQL(), wlog); err != nil {
		return TodoOutbox{}, err
	}
	if slices.Contains(c.GetDisabledForwarders(), "todo") {
		return TodoOutbox{}, nil
	}
	poll := defaultPollInterval
	if p := c.GetPostgres().GetPollInterval(); p != nil {
		poll = p.AsDuration()
	}
	sub, err := outbox.NewForwarderSubscriber("todo", d.SQL(), poll, wlog)
	if err != nil {
		return TodoOutbox{}, err
	}
	outbox.AddForwarder(r.Router, "todo", sub, bus.Publisher, logger)
	return TodoOutbox{}, nil
}
