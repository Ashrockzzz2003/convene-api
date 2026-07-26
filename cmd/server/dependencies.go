package main

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type ApiDependencies struct {
	Config *AppConfig
	Logger *logger.Logger
	Infra  *infra.Infra
}

func (a ApiDependencies) Close() {
	_ = a.Infra.Shutdown()
}

func initDependencies(ctx context.Context, log *logger.Logger) (ApiDependencies, error) {
	var dep ApiDependencies

	cfg, err := GetAppConfig()
	if err != nil {
		return dep, fmt.Errorf("read app config: %w", err)
	}
	dep.Config = cfg

	log.Info(ctx, "initialize shared dependencies")

	appInfra, err := infra.New().
		WithDB(cfg.DB).
		WithKV(cfg.KV).
		Build()
	if err != nil {
		return dep, fmt.Errorf("initialize infra: %w", err)
	}

	dep.Logger = log
	dep.Infra = appInfra

	log.Info(ctx, "api dependencies initialized")

	return dep, nil
}
