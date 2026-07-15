package main

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/config"
	deps "github.com/IAmRiteshKoushik/convene-platform/internal/deps"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type AppDependencies struct {
	AppConfig config.AppConfig
	Deps      deps.GlobalDeps
}

// Close releases every owned resource. Safe to call on a partially populated
// AppDependencies (each field is checked individually)
func (s *AppDependencies) Close() {
	// TODO: Implement
}

func initDependencies(ctx context.Context, log *logger.Logger) (AppDependencies, error) {
	var dep AppDependencies

	appConfig, err := config.GetAppConfig(ctx)
	if err != nil {
		return dep, fmt.Errorf("read app config: %w", err)
	}
	dep.AppConfig = appConfig

	log.Info(ctx, "initializing shared dependencies (DB, Cache, etc, ...)")
	externalDeps, err := deps.New(ctx, log, nil)
	if err != nil {
		return dep, fmt.Errorf("external dependencies: %w", err)
	}
	dep.Deps = externalDeps

	return dep, nil
}
