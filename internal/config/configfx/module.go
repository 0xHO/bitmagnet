package configfx

import (
	"os"
	"strings"

	"github.com/0xHO/dhtcrawler/internal/config"
	"github.com/0xHO/dhtcrawler/internal/config/configresolver"
	"github.com/adrg/xdg"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
)

func New() fx.Option {
	osEnv := ReadOsEnv()

	//nolint:prealloc
	var options []fx.Option

	var extraConfigFiles []string
	if osEnv[extraFilesKey] != "" {
		extraConfigFiles = strings.Split(osEnv[extraFilesKey], ",")
	}

	for i, file := range extraConfigFiles {
		options = append(options,
			fx.Provide(
				fx.Annotated{
					Group: "config_resolvers",
					Target: func(val *validator.Validate) (configresolver.Resolver, error) {
						return configresolver.NewFromYamlFile(
							file,
							false,
							val,
							configresolver.WithPriority(-i),
						)
					},
				},
			))
	}

	options = append(options,
		fx.Provide(config.New),
		fx.Provide(fx.Annotated{
			Group: "config_resolvers",
			Target: func() (configresolver.Resolver, error) {
				return configresolver.NewEnv(
					osEnv,
					configresolver.WithPriority(-len(extraConfigFiles)),
				), nil
			},
		}),
		fx.Provide(
			fx.Annotated{
				Group: "config_resolvers",
				Target: func(val *validator.Validate) (configresolver.Resolver, error) {
					return configresolver.NewFromYamlFile(
						"./config.yml",
						true,
						val,
						configresolver.WithPriority(10),
					)
				},
			},
		),
	)
	// The xdg config directory moves from bitmagnet/ to dhtcrawler/ with the
	// rename to DHTCrawler. Prefer the new location; fall back to the legacy
	// path when it holds a config file so pre-rename deployments keep working.
	configFilePath, configErr := xdg.ConfigFile("dhtcrawler/config.yml")
	if configErr == nil && !fileExists(configFilePath) {
		legacyPath, legacyErr := xdg.ConfigFile("bitmagnet/config.yml")
		if legacyErr == nil && fileExists(legacyPath) {
			configFilePath = legacyPath
		}
	}

	if configErr == nil {
		options = append(options,
			fx.Provide(
				fx.Annotated{
					Group: "config_resolvers",
					Target: func(val *validator.Validate) (configresolver.Resolver, error) {
						return configresolver.NewFromYamlFile(
							configFilePath,
							true,
							val,
							configresolver.WithPriority(20),
						)
					},
				},
			),
		)
	}

	return fx.Module(
		"config",
		fx.Options(options...),
	)
}

func ReadOsEnv() map[string]string {
	rawEnv := os.Environ()
	env := make(map[string]string, len(rawEnv))

	for _, rawEnvEntry := range rawEnv {
		parts := strings.SplitN(rawEnvEntry, "=", 2)
		env[parts[0]] = parts[1]
	}

	return env
}

// fileExists reports whether path points at an existing regular file. It
// separates "xdg just created the directory" from "the user really has a
// config file here", which is what the fallback above needs.
func fileExists(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}

	return true
}

const extraFilesKey = "EXTRA_CONFIG_FILES"
