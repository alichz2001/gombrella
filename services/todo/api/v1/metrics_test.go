package v1_test

import (
	"context"
	"testing"

	"github.com/alichz2001/gombrella/services/todo/api"
	v1 "github.com/alichz2001/gombrella/services/todo/api/v1"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type metricsServer struct {
	v1.UnimplementedTodoServiceServer
}

func (metricsServer) GetTodo(_ context.Context, req *v1.GetTodoRequest) (*api.Todo, error) {
	return &api.Todo{Id: req.GetId()}, nil
}

func TestServerMetrics(t *testing.T) {
	const instance = "metrics-test"
	registry := prometheus.NewRegistry()
	for range 2 {
		http := v1.NewTodoServiceHTTPServerWithPrometheus(metricsServer{}, instance, registry)
		if got, err := http.GetTodo(context.Background(), &v1.GetTodoRequest{Id: "test"}); err != nil || got.GetId() != "test" {
			t.Fatalf("GetTodo = %v, %v; want the delegated response", got, err)
		}
	}
	grpc := v1.NewTodoServiceServerWithPrometheus(metricsServer{}, instance, registry)
	if err := grpc.SyncTodos(nil); status.Code(err) != codes.Unimplemented {
		t.Fatalf("SyncTodos error = %v; want Unimplemented", err)
	}

	type observation struct {
		interfaceName, method, result string
		count                         uint64
	}
	want := map[string]observation{
		"todo_service_http_server_duration_seconds": {"TodoServiceHTTPServer", "GetTodo", "ok", 2},
		"todo_service_server_duration_seconds":      {"TodoServiceServer", "SyncTodos", "error", 1},
	}
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		expected, ok := want[family.GetName()]
		if !ok {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := map[string]string{}
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["interface"] == expected.interfaceName && labels["instance_name"] == instance &&
				labels["method"] == expected.method && labels["result"] == expected.result &&
				metric.GetSummary().GetSampleCount() == expected.count {
				delete(want, family.GetName())
			}
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing metrics: %v", want)
	}
}
