package registrar

import (
	profileclient "github.com/alichz2001/gombrella/services/profile/pkg/internal_client/api/v1"
	"github.com/alichz2001/gombrella/services/todo/biz"
	"github.com/alichz2001/gombrella/services/todo/data"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/google/wire"
)

var ProviderSet_TodoModule = wire.NewSet(
	data.ProviderSet,
	biz.ProviderSet,
	service.ProviderSet,
	ProviderSet_RegistrarTodoHTTP,
	ProviderSet_RegistrarTodoGRPC,
	ProviderSet_RegistrarTodoOutbox,
)

var ProviderSet_TodoModuleDeps = wire.NewSet(
	profileclient.ProviderSet_NewProfileServiceClient,
)
