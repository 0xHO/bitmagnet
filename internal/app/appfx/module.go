package appfx

import (
	"github.com/0xHO/dhtcrawler/internal/blocking/blockingfx"
	"github.com/0xHO/dhtcrawler/internal/config/configfx"
	"github.com/0xHO/dhtcrawler/internal/database/databasefx"
	"github.com/0xHO/dhtcrawler/internal/database/migrations"
	"github.com/0xHO/dhtcrawler/internal/dhtcrawler/dhtcrawlerfx"
	"github.com/0xHO/dhtcrawler/internal/health/healthfx"
	"github.com/0xHO/dhtcrawler/internal/httpserver/httpserverfx"
	"github.com/0xHO/dhtcrawler/internal/logging/loggingfx"
	"github.com/0xHO/dhtcrawler/internal/protocol/dht/dhtfx"
	"github.com/0xHO/dhtcrawler/internal/protocol/metainfo/metainfofx"
	"github.com/0xHO/dhtcrawler/internal/telemetry/telemetryfx"
	"github.com/0xHO/dhtcrawler/internal/validation/validationfx"
	"github.com/0xHO/dhtcrawler/internal/version/versionfx"
	"github.com/0xHO/dhtcrawler/internal/worker/workerfx"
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
