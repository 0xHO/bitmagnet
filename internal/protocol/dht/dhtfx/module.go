package dhtfx

import (
	"github.com/0xHO/dhtcrawler/internal/config/configfx"
	"github.com/0xHO/dhtcrawler/internal/protocol"
	"github.com/0xHO/dhtcrawler/internal/protocol/dht/client"
	"github.com/0xHO/dhtcrawler/internal/protocol/dht/ktable"
	"github.com/0xHO/dhtcrawler/internal/protocol/dht/responder"
	"github.com/0xHO/dhtcrawler/internal/protocol/dht/server"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"dht",
		configfx.NewConfigModule[server.Config]("dht_server", server.NewDefaultConfig()),
		fx.Provide(
			fx.Annotated{
				Name:   "dht_node_id",
				Target: protocol.RandomNodeIDWithClientSuffix,
			},
			client.New,
			ktable.New,
			responder.New,
			server.New,
		),
	)
}
