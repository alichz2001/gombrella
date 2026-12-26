package server

import (
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventcatalog"
	"github.com/alichz2001/gombrella/internal/metrics"
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	todoregistrar "github.com/alichz2001/gombrella/services/todo/pkg/registrar"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/http"
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/protobuf/proto"
)

// HTTPServer marks that the HTTP routes have been registered.
type HTTPServer struct{}

// NewHTTPServer new an HTTP app.
func NewHTTPServer(c *conf.Server) *http.Server {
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
	return srv
}

func HTTPServerFinalInjector(
	_ metrics.MetricsHTTP,
	_ eventcatalog.EventCatalogHTTP,
	_ todoregistrar.TodoHTTP,
	_ profileregistrar.ProfileHTTP,
) HTTPServer {
	return HTTPServer{}
}
