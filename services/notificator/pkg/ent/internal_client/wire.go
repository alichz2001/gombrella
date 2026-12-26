//go:build ignore

package ent

import (
	"github.com/alichz2001/gombrella/services/notificator/data"
	"github.com/alichz2001/gombrella/services/notificator/data/ent"
	"go.opentelemetry.io/otel/trace"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	data.NewData,
	data.NewNotificatorRepo,
)
