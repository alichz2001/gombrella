package registrar

import (
	"github.com/alichz2001/gombrella/pkg/service_nats_deligator/natsrpc"
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	adminv1 "github.com/alichz2001/gombrella/services/profile/api/v1/admin"
	profileclient "github.com/alichz2001/gombrella/services/profile/pkg/internal_client/api/v1"
	natsrpcv1 "github.com/alichz2001/gombrella/services/profile/pkg/nats_rpc/v1"
	adminnats "github.com/alichz2001/gombrella/services/profile/pkg/nats_rpc/v1/admin"
	"github.com/alichz2001/gombrella/services/profile/service"
	"github.com/google/wire"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

// ProviderSet_RegistrarProfileNATS serves both profile services over NATS.
var ProviderSet_RegistrarProfileNATS = wire.NewSet(
	NewProfileNATSServer,
	NewProfileAdminNATSServer,
	RegisterProfileNATSServers,
)

// A consuming module picks one of these two sets to call the profile service.
var (
	// ProviderSet_ProfileNATS calls it over NATS.
	ProviderSet_ProfileNATS = wire.NewSet(NewProfileNATSClient)
	// ProviderSet_ProfileInProcess calls it directly, through the internal delegator.
	ProviderSet_ProfileInProcess = wire.NewSet(profileclient.ProviderSet_NewProfileServiceClient)
)

// ProfileNATS marks that both profile services are listening on NATS. Wire
// builds only what something needs, so the app asks for this.
type ProfileNATS struct{}

func RegisterProfileNATSServers(_ *natsrpcv1.ProfileServiceNATSServer, _ *adminnats.ProfileAdminServiceNATSServer) ProfileNATS {
	return ProfileNATS{}
}

// NewProfileNATSServer serves the profile service over NATS, with metrics and tracing.
func NewProfileNATSServer(nc *nats.Conn, profile *service.ProfileService, registry prometheus.Registerer, tracer trace.Tracer, pool natsrpc.Pool, decode natsrpc.Decoder) (*natsrpcv1.ProfileServiceNATSServer, func(), error) {
	measured := v1.NewProfileServiceServerWithMetrics(profile, "profile_nats", registry)
	return natsrpcv1.NewProfileServiceNATSServer(nc, v1.NewProfileServiceServerWithTracing(measured, tracer), pool, decode)
}

// NewProfileAdminNATSServer serves the profile admin service over NATS, with
// metrics and tracing. It has no authentication: restrict its subjects in NATS.
func NewProfileAdminNATSServer(nc *nats.Conn, admin *service.ProfileAdminService, registry prometheus.Registerer, tracer trace.Tracer, pool natsrpc.Pool, decode natsrpc.Decoder) (*adminnats.ProfileAdminServiceNATSServer, func(), error) {
	measured := adminv1.NewProfileAdminServiceServerWithMetrics(admin, "profile_admin_nats", registry)
	return adminnats.NewProfileAdminServiceNATSServer(nc, adminv1.NewProfileAdminServiceServerWithTracing(measured, tracer), pool, decode)
}

// NewProfileNATSClient calls the profile service over NATS, with tracing.
func NewProfileNATSClient(nc *nats.Conn, tracer trace.Tracer, decode natsrpc.Decoder) v1.ProfileServiceClient {
	return v1.NewProfileServiceClientWithTracing(natsrpcv1.NewProfileServiceNATSClient(nc, decode), tracer)
}
