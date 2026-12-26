//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"log/slog"

	"github.com/alichz2001/gombrella/cmd/app/server"
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/internal/eventcatalog"
	"github.com/alichz2001/gombrella/internal/metrics"
	"github.com/alichz2001/gombrella/internal/tracing"
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	todoregistrar "github.com/alichz2001/gombrella/services/todo/pkg/registrar"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

var appProviders = wire.NewSet(
	server.ProviderSet,
	metrics.ProviderSet_Metrics,
	eventcatalog.ProviderSet_EventCatalog,
	tracing.ProviderSet_Tracing,
	eventbus.ProviderSet,
	profileregistrar.ProviderSet_ProfileModule,
	todoregistrar.ProviderSet_TodoModule,
	todoregistrar.ProviderSet_TodoModuleDeps,
	newApp,
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, *conf.Tracing, *conf.Events, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(appProviders))
}
