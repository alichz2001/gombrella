package server

import (
	"github.com/google/wire"
)

const traceScope = "github.com/alichz2001/gombrella/cmd/app/server"

// ProviderSet is app providers.
var ProviderSet = wire.NewSet(
	NewGRPCServer,
	NewHTTPServer,
)
