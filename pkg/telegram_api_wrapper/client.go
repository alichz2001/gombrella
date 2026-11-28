package telegram_api_wrapper

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const endpoint = "https://api.telegram.org"

var tokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)

type ClientOption func(TelegramBotServiceHTTPClient) TelegramBotServiceHTTPClient

func WithTracerOption(tracer trace.Tracer) ClientOption {
	return func(client TelegramBotServiceHTTPClient) TelegramBotServiceHTTPClient {
		return NewTelegramBotServiceHTTPClientWithTracing(client, tracer)
	}
}

func WithMetricsOption(registry prometheus.Registerer) ClientOption {
	return func(client TelegramBotServiceHTTPClient) TelegramBotServiceHTTPClient {
		return NewTelegramBotServiceHTTPClientWithMetrics(client, "telegram", registry)
	}
}

// NewClient connects to the official Telegram Bot API. Keep the token secret.
func NewClient(ctx context.Context, token string, opts ...ClientOption) (TelegramBotServiceHTTPClient, error) {
	return newClient(ctx, token, http.DefaultTransport, opts...)
}

func newClient(ctx context.Context, token string, base http.RoundTripper, opts ...ClientOption) (TelegramBotServiceHTTPClient, error) {
	if !tokenPattern.MatchString(token) {
		return nil, errors.New("invalid Telegram bot token format")
	}
	client, err := khttp.NewClient(ctx, khttp.WithEndpoint(endpoint), khttp.WithTimeout(65*time.Second),
		khttp.WithTransport(botTransport{token, base}),
		khttp.WithRequestEncoder(func(_ context.Context, _ string, in any) ([]byte, error) {
			return protojson.MarshalOptions{UseProtoNames: true}.Marshal(in.(proto.Message))
		}),
		khttp.WithErrorDecoder(func(_ context.Context, res *http.Response) error {
			if res.StatusCode >= 200 && res.StatusCode < 300 {
				return nil
			}
			defer res.Body.Close()
			return decodeAPIError(res)
		}),
		khttp.WithResponseDecoder(decodeResponse),
		khttp.WithMiddleware(func(next middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req any) (any, error) {
				if tr, ok := transport.FromClientContext(ctx); ok {
					propagation.TraceContext{}.Inject(ctx, tr.RequestHeader())
				}
				return next(ctx, req)
			}
		}),
	)
	if err != nil {
		return nil, err
	}
	wrapped := NewTelegramBotServiceHTTPClient(client)
	for _, opt := range opts {
		wrapped = opt(wrapped)
	}
	return wrapped, nil
}

type botTransport struct {
	token string
	base  http.RoundTripper
}

func (t botTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Add the token only to the wire request, not the URL Kratos sees.
	clone := req.Clone(req.Context())
	clone.URL.Path = "/bot" + t.token + req.URL.Path
	res, err := t.base.RoundTrip(clone)
	if err != nil {
		if ctxErr := req.Context().Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, errors.New("Telegram HTTP transport failed")
	}
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		res.Body.Close()
		return nil, errors.New("Telegram HTTP redirects are not allowed")
	}
	return res, nil
}

// APIError preserves Telegram's response parameters, including retry_after.
// The description is not included in Error() so upstream text stays out of traces.
type APIError struct {
	StatusCode int
	Response   *ErrorResponse
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Telegram Bot API error (HTTP %d, code %d)", e.StatusCode, e.Response.GetErrorCode())
}

var decodeJSON = protojson.UnmarshalOptions{DiscardUnknown: true}

func decodeAPIError(res *http.Response) error {
	reply := new(ErrorResponse)
	data, err := io.ReadAll(res.Body)
	if err == nil {
		_ = decodeJSON.Unmarshal(data, reply)
	}
	return &APIError{res.StatusCode, reply}
}

func decodeResponse(_ context.Context, res *http.Response, out any) error {
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	reply := out.(interface {
		proto.Message
		GetOk() bool
	})
	if err := decodeJSON.Unmarshal(data, reply); err != nil {
		return errors.New("invalid Telegram Bot API response")
	}
	if !reply.GetOk() {
		failure := new(ErrorResponse)
		_ = decodeJSON.Unmarshal(data, failure)
		return &APIError{res.StatusCode, failure}
	}
	return nil
}
