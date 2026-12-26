package eventbus

import "github.com/google/wire"

var ProviderSet = wire.NewSet(NewBus, NewRouter, NewHub)
