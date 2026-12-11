package metainfofx

import (
	"github.com/0xHO/dhtcrawler/internal/config/configfx"
	"github.com/0xHO/dhtcrawler/internal/protocol/metainfo/banning"
	"github.com/0xHO/dhtcrawler/internal/protocol/metainfo/metainforequester"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"metainfo",
		configfx.NewConfigModule[metainforequester.Config](
			"metainfo_requester",
			metainforequester.NewDefaultConfig(),
		),
		fx.Provide(
			metainforequester.New,
			banning.New,
		),
	)
}
