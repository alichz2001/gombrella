package registrar

import (
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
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

// ProviderSet_TodoModuleDeps picks how todo reaches profile. Change the line and
// run `task wire`; nothing else needs to change.
//
//	profileregistrar.ProviderSet_ProfileNATS             over NATS
//	profileregistrar.ProviderSet_ProfileInProcess        in process (internal delegator)
var ProviderSet_TodoModuleDeps = wire.NewSet(
	profileregistrar.ProviderSet_ProfileNATS,
)
