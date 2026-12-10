package app

import (
	"github.com/bitmagnet-io/bitmagnet/internal/app/appfx"
	"github.com/bitmagnet-io/bitmagnet/internal/logging/loggingfx"
	"github.com/bitmagnet-io/bitmagnet/internal/worker"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// New is the crawler-only minimal entry: it starts the process directly with
// all registered workers enabled (dht_crawler + http_server). No CLI parsing.
func New() *fx.App {
	return fx.New(
		appfx.New(),
		loggingfx.WithLogger(),
		fx.Invoke(func(
			lc fx.Lifecycle,
			registry worker.Registry,
			logger *zap.SugaredLogger,
		) {
			registry.EnableAll()
			logger.Debug("app invoked, all workers enabled")
			lc.Append(fx.Hook{
				OnStart: registry.Start,
				OnStop:  registry.Stop,
			})
		}),
	)
}
