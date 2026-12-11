package httpserverfx

import (
	"github.com/0xHO/dhtcrawler/internal/config/configfx"
	"github.com/0xHO/dhtcrawler/internal/httpserver"
	"github.com/0xHO/dhtcrawler/internal/httpserver/cors"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"http_server",
		configfx.NewConfigModule[httpserver.Config]("http_server", httpserver.NewDefaultConfig()),
		fx.Provide(
			httpserver.New,
			cors.New,
		),
	)
}
