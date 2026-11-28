package telegram_api_wrapper

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestBotClient(t *testing.T) {
	const token = "123:test-token"
	ctx := context.Background()
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { _ = provider.Shutdown(ctx) })
	registry := prometheus.NewRegistry()
	client, err := newClient(ctx, token, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.telegram.org" || req.URL.Scheme != "https" || req.Header.Get("traceparent") == "" {
			t.Fatal("unexpected Telegram endpoint or missing trace context")
		}
		status, body := http.StatusOK, `{"ok":true,"result":[]}`
		switch req.URL.Path {
		case "/bot" + token + "/getMe":
			body = `{"ok":true,"result":{"id":123,"is_bot":true,"first_name":"Test","unknown":true}}`
		case "/bot" + token + "/sendMessage":
			var payload map[string]any
			if req.Method != http.MethodPost || json.NewDecoder(req.Body).Decode(&payload) != nil ||
				payload["chat_id"] != float64(42) || payload["text"] != "hello" {
				t.Fatalf("unexpected sendMessage request: %v", payload)
			}
			body = `{"ok":true,"result":{"message_id":1}}`
		case "/bot" + token + "/getUpdates":
			status, body = http.StatusTooManyRequests, `{"ok":false,"error_code":429,"parameters":{"retry_after":3}}`
		default:
			t.Fatal("unexpected Bot API path")
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	}), WithMetricsOption(registry), WithTracerOption(provider.Tracer("test")))
	if err != nil {
		t.Fatal(err)
	}
	me, err := client.GetMe(ctx, &emptypb.Empty{})
	if err != nil || me.GetResult().GetId() != 123 {
		t.Fatalf("GetMe: %v, %v", me, err)
	}
	msg, err := client.SendMessage(ctx, &SendMessageRequest{ChatId: structpb.NewNumberValue(42), Text: "hello"})
	if err != nil || msg.GetResult().GetMessageId() != 1 {
		t.Fatalf("SendMessage: %v, %v", msg, err)
	}
	_, err = client.GetUpdates(ctx, &GetUpdatesRequest{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Response.GetParameters().GetRetryAfter() != 3 {
		t.Fatalf("GetUpdates: expected Telegram rate limit error, got %v", err)
	}
	spans := recorder.Ended()
	if len(spans) != 3 || spans[2].Name() != "TelegramBotServiceHTTPClient.GetUpdates" {
		t.Fatalf("unexpected spans: %v", spans)
	}
	families, err := registry.Gather()
	if err != nil || len(families) != 1 || len(families[0].GetMetric()) != 3 {
		t.Fatalf("expected three observations, got %v, %v", families, err)
	}
}

func TestTokenNotInTransportError(t *testing.T) {
	const token = "123:test-token"
	ctx := context.Background()
	client, err := newClient(ctx, token, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New(req.URL.String())
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetMe(ctx, &emptypb.Empty{}); err == nil || strings.Contains(err.Error(), token) {
		t.Fatal("expected a transport error without the bot token")
	}
}
