package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/metrics"
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	profileservice "github.com/alichz2001/gombrella/services/profile/service"
	todoregistrar "github.com/alichz2001/gombrella/services/todo/pkg/registrar"
	todoservice "github.com/alichz2001/gombrella/services/todo/service"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestMetricsEndpoint(t *testing.T) {
	registry := prometheus.NewRegistry()
	counter := prometheus.NewCounter(prometheus.CounterOpts{Name: "test_scrape_total", Help: "Scrape test counter."})
	registry.MustRegister(counter)
	counter.Inc()

	srv := NewHTTPServer(&conf.Server{Http: &conf.Server_HTTP{}})
	metrics.RegisterMetricsHandler(srv, registry)
	res := httptest.NewRecorder()
	srv.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "\ntest_scrape_total 1\n") {
		t.Fatalf("GET /metrics = %d, %q; want registered counter", res.Code, res.Body.String())
	}
}

func TestModuleRegistrations(t *testing.T) {
	cfg := &conf.Server{Http: &conf.Server_HTTP{}, Grpc: &conf.Server_GRPC{}}
	registry := prometheus.NewRegistry()
	tracer := NewTracer(noop.NewTracerProvider())
	profile := &profileservice.ProfileService{}
	todo := &todoservice.TodoService{}

	hs := NewHTTPServer(cfg)
	profileregistrar.RegisterProfileServiceHTTPServer(hs, profile, registry, tracer)
	res := httptest.NewRecorder()
	hs.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/profiles/not-a-uuid", nil))
	if res.Code != http.StatusBadRequest {
		t.Errorf("GET profile with invalid ID returned %d, want %d", res.Code, http.StatusBadRequest)
	}

	gs := NewGRPCServer(cfg)
	todoregistrar.RegisterTodoServiceGRPCServer(gs, todo, registry, tracer)
	profileregistrar.RegisterProfileServiceGRPCServer(gs, profile, registry, tracer)
	services := gs.GetServiceInfo()
	for _, name := range []string{"todo.v1.TodoService", "profile.v1.ProfileService"} {
		if _, ok := services[name]; !ok {
			t.Errorf("gRPC service %s is not registered", name)
		}
	}
}
