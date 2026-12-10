package app

import (
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/app/appfx"
	"github.com/bitmagnet-io/bitmagnet/internal/logging/loggingfx"
	"github.com/bitmagnet-io/bitmagnet/internal/worker"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// startTimeout bounds the whole fx start phase, which includes applying
// database migrations. The crawler-only baseline is a single large migration
// and DDL is not transactional, so a start timeout mid-migration leaves the
// schema half-applied and the next boot fails with "table already exists".
const startTimeout = 10 * time.Minute

// New is the crawler-only minimal entry: it starts the process directly with
// all registered workers enabled (dht_crawler + http_server). No CLI parsing.
func New() *fx.App {
	return fx.New(
		fx.StartTimeout(startTimeout),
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
