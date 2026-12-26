package registrar

import (
	"github.com/alichz2001/gombrella/services/profile/biz"
	"github.com/alichz2001/gombrella/services/profile/data"
	"github.com/alichz2001/gombrella/services/profile/service"
	"github.com/google/wire"
)

var ProviderSet_ProfileModule = wire.NewSet(
	data.ProviderSet,
	biz.ProviderSet,
	service.ProviderSet,
	ProviderSet_RegistrarProfileHTTP,
	ProviderSet_RegistrarProfileGRPC,
	ProviderSet_RegistrarProfileEvents,
	ProviderSet_RegistrarProfileNATS,
)
