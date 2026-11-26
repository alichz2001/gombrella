package registrar

import (
	"github.com/alichz2001/gombrella/services/todo/biz"
	"github.com/alichz2001/gombrella/services/todo/data"
	"github.com/alichz2001/gombrella/services/todo/service"
	"github.com/google/wire"
)

var ProviderSet_TodoModule = wire.NewSet(
	data.ProviderSet,
	biz.ProviderSet,
	service.ProviderSet,
)
