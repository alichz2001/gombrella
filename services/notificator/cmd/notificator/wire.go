//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/alichz2001/gombrella/cmd/app/server"
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/internal/eventcatalog"
	"github.com/alichz2001/gombrella/internal/metrics"
	"github.com/alichz2001/gombrella/internal/tracing"
	notificatorregistrar "github.com/alichz2001/gombrella/services/notificator/pkg/registrar"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/google/wire"
)

var appProviders = wire.NewSet(
	server.ProviderSet,
	metrics.ProviderSet_Metrics,
	eventcatalog.ProviderSet_EventCatalog,
	tracing.ProviderSet_Tracing,
	eventbus.ProviderSet,
	notificatorregistrar.ProviderSet,
	notificatorregistrar.ProviderSet_Deps,
	newApp,
)

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, er *eventbus.Router, _ server.HTTPServer, _ server.GRPCServer, _ server.EventsServer, _ server.NATSServer) *kratos.App {
	panic(wire.Build(appProviders))
}
