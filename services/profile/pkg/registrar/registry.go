package registrar

import (
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	"github.com/alichz2001/gombrella/services/profile/service"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

var ProviderSet_RegistrarProfileHTTP = wire.NewSet(RegisterProfileServiceHTTPServer)
var ProviderSet_RegistrarProfileGRPC = wire.NewSet(RegisterProfileServiceGRPCServer)

type ProfileHTTP struct{}
type ProfileGRPC struct{}

func RegisterProfileServiceHTTPServer(srv *http.Server, profile *service.ProfileService, registry *prometheus.Registry, tracer trace.Tracer) ProfileHTTP {
	measured := v1.NewProfileServiceHTTPServerWithMetrics(profile, "profile", registry)
	v1.RegisterProfileServiceHTTPServer(srv, v1.NewProfileServiceHTTPServerWithTracing(measured, tracer))
	return ProfileHTTP{}
}

func RegisterProfileServiceGRPCServer(srv *grpc.Server, profile *service.ProfileService, registry prometheus.Registerer, tracer trace.Tracer) ProfileGRPC {
	measured := v1.NewProfileServiceServerWithMetrics(profile, "profile", registry)
	v1.RegisterProfileServiceServer(srv, v1.NewProfileServiceServerWithTracing(measured, tracer))
	return ProfileGRPC{}
}
