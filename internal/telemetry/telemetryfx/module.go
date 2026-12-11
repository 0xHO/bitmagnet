package telemetryfx

import (
	"github.com/0xHO/dhtcrawler/internal/telemetry/httpserver"
	"github.com/0xHO/dhtcrawler/internal/telemetry/prometheus"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"telemetry",
		fx.Provide(
			httpserver.New,
			prometheus.New,
		),
	)
}
