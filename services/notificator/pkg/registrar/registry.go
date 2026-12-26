package registrar

import (
	"github.com/google/wire"
)

// ProviderSet is the registrar provider set.
var ProviderSet = wire.NewSet(
	NewHealthAdminService,
	NewHealthClientService,
	NewNotificatorService,
)

// NotificatorHTTPRegistrar is the HTTP registrar marker.
type NotificatorHTTPRegistrar interface{}

// NotificatorGRPCRegistrar is the gRPC registrar marker.
type NotificatorGRPCRegistrar interface{}

// NotificatorAdminHTTPRegistrar is the admin HTTP registrar marker.
type NotificatorAdminHTTPRegistrar interface{}

// NotificatorAdminGRPCRegistrar is the admin gRPC registrar marker.
type NotificatorAdminGRPCRegistrar interface{}
