package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsEndpoint(t *testing.T) {
	registry := prometheus.NewRegistry()
	counter := prometheus.NewCounter(prometheus.CounterOpts{Name: "test_scrape_total", Help: "Scrape test counter."})
	registry.MustRegister(counter)
	counter.Inc()

	srv := NewHTTPServer(&conf.Server{Http: &conf.Server_HTTP{}}, &service.TodoService{}, registry)
	res := httptest.NewRecorder()
	srv.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "\ntest_scrape_total 1\n") {
		t.Fatalf("GET /metrics = %d, %q; want registered counter", res.Code, res.Body.String())
	}
}
