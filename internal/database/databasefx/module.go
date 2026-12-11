package databasefx

import (
	"github.com/0xHO/dhtcrawler/internal/config/configfx"
	"github.com/0xHO/dhtcrawler/internal/database"
	"github.com/0xHO/dhtcrawler/internal/database/cache"
	"github.com/0xHO/dhtcrawler/internal/database/dao"
	"github.com/0xHO/dhtcrawler/internal/database/healthcheck"
	"github.com/0xHO/dhtcrawler/internal/database/migrations"
	"github.com/0xHO/dhtcrawler/internal/database/mysql"
	"go.uber.org/fx"
)

func New() fx.Option {
	return fx.Module(
		"database",
		configfx.NewConfigModule[mysql.Config]("mysql", mysql.NewDefaultConfig()),
		configfx.NewConfigModule[cache.Config]("gorm_cache", cache.NewDefaultConfig()),
		fx.Provide(
			cache.NewInMemoryCacher,
			cache.NewPlugin,
			dao.New,
			database.New,
			healthcheck.New,
			migrations.New,
			mysql.New,
		),
		fx.Decorate(
			cache.NewDecorator,
		),
	)
}
