package registrar

import (
	"github.com/alichz2001/gombrella/cmd/app/server"
	"github.com/google/wire"
	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
)

// ProviderSet is the notificator module provider set.
var ProviderSet = wire.NewSet(
	NewHealthAdminService,
	NewHealthClientService,
	NewNotificatorService,
	v1.NewHealthServiceServer,
	v1.NewHealthAdminServiceServer,
	v1.NewHealthClientServiceServer,
)

// ProviderSet_Deps is the notificator module dependencies provider set.
var ProviderSet_Deps = wire.NewSet(
	ProviderSet,
)
