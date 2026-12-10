package appfx

import (
	"github.com/bitmagnet-io/bitmagnet/internal/blocking/blockingfx"
	"github.com/bitmagnet-io/bitmagnet/internal/config/configfx"
	"github.com/bitmagnet-io/bitmagnet/internal/database/databasefx"
	"github.com/bitmagnet-io/bitmagnet/internal/database/migrations"
	"github.com/bitmagnet-io/bitmagnet/internal/dhtcrawler/dhtcrawlerfx"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht/dhtfx"
	"github.com/bitmagnet-io/bitmagnet/internal/health/healthfx"
	"github.com/bitmagnet-io/bitmagnet/internal/httpserver/httpserverfx"
	"github.com/bitmagnet-io/bitmagnet/internal/logging/loggingfx"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/metainfo/metainfofx"
	"github.com/bitmagnet-io/bitmagnet/internal/telemetry/telemetryfx"
	"github.com/bitmagnet-io/bitmagnet/internal/validation/validationfx"
	"github.com/bitmagnet-io/bitmagnet/internal/version/versionfx"
	"github.com/bitmagnet-io/bitmagnet/internal/worker/workerfx"
	"go.uber.org/fx"
)

// New is the crawler-only app module tree: DHT crawler + queue-less persist,
// http server limited to health, Prometheus, and pprof.
func New() fx.Option {
	return fx.Module(
		"app",
		blockingfx.New(),
		configfx.New(),
		dhtcrawlerfx.New(),
		dhtfx.New(),
		databasefx.New(),
		healthfx.New(),
		httpserverfx.New(),
		loggingfx.New(),
		metainfofx.New(),
		telemetryfx.New(),
		validationfx.New(),
		versionfx.New(),
		workerfx.New(),
		fx.Decorate(migrations.NewDecorator),
	)
}
