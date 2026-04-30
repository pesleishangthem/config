package config

import (
	"context"
	"fmt"

	"github.com/jinzhu/configor"
	"go.uber.org/fx"
)

// ConfigParams allows the config path to be provided via DI or manually.
type ConfigParams struct {
	fx.In
	// We use a named string to allow users to provide the path through FX Supply
	Paths []string `name:"config_paths" optional:"true"`
}

// Module generates an fx.Option that provides the configuration struct of type T.
// usage: configfx.Module[MyConfig]("config.yml")
func Module[T any](defaultPaths ...string) fx.Option {
	return fx.Module("configor",
		fx.Provide(
			func(params ConfigParams, lc fx.Lifecycle) (*T, error) {
				var cfg T

				// Prioritize paths from DI, fallback to defaultPaths
				activePaths := defaultPaths
				if len(params.Paths) > 0 {
					activePaths = params.Paths
				}

				// Initialize configor
				// Using New() allows setting advanced options like AutoReload
				loader := configor.New(&configor.Config{
					ENVPrefix: "APP", // Prefix for env vars (e.g., APP_DB_PORT)
					Verbose:   false,
				})

				if err := loader.Load(&cfg, activePaths...); err != nil {
					return nil, fmt.Errorf("failed to load config: %w", err)
				}

				lc.Append(fx.Hook{
					OnStart: func(ctx context.Context) error {
						fmt.Printf("[configfx] Configuration loaded from: %v\n", activePaths)
						return nil
					},
				})

				return &cfg, nil
			},
		),
	)
}
