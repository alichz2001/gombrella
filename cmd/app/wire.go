//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"log/slog"

	"github.com/alichz2001/gombrella/cmd/app/server"
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/metrics"
	"github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	registrar2 "github.com/alichz2001/gombrella/services/todo/pkg/registrar"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

var appProviders = wire.NewSet(
	server.ProviderSet,
	metrics.ProviderSet_Metrics,
	registrar.ProviderSet_ProfileModule,
	registrar2.ProviderSet_TodoModule,
	registrar2.ProviderSet_TodoModuleDeps,
	newApp,
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(appProviders))
}
