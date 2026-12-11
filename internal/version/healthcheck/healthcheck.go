package healthcheck

import (
	"github.com/0xHO/dhtcrawler/internal/health"
	"github.com/0xHO/dhtcrawler/internal/version"
	"go.uber.org/fx"
)

type Result struct {
	fx.Out
	HealthOption health.CheckerOption `group:"health_check_options"`
}

func New() Result {
	return Result{
		HealthOption: health.WithInfo(map[string]any{
			"name":    "dhtcrawler",
			"version": version.GitTag,
		}),
	}
}
