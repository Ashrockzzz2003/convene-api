package main

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/partnerauth"
)

type ApiDependencies struct {
	AppConfig *AppConfig
	Logger    *logger.Logger
	Infra     *infra.Infra
}

func (a ApiDependencies) Close() {
	_ = a.Infra.Shutdown()
}

func initDependencies(ctx context.Context, log *logger.Logger) (ApiDependencies, error) {
	var dep ApiDependencies

	cfg, err := GetAppConfig()
	if err != nil {
		return dep, fmt.Errorf("app config fetch failed: %w", err)
	}
	dep.AppConfig = cfg

	aclCatalog, err := acl.Load("./config/acl/roles.yaml", "./config/acl/routes.yaml")
	if err != nil {
		return dep, fmt.Errorf("acl config load failed: %w", err)
	}
	acl.SetGlobal(aclCatalog)

	approvalCatalog, err := approval.Load("./config/approval/policies.yaml")
	if err != nil {
		return dep, fmt.Errorf("approval config load failed: %w", err)
	}
	approval.SetGlobal(approvalCatalog)

	partnerVerifier := partnerauth.NewVerifier(cfg.Partner)
	partnerauth.SetGlobal(partnerVerifier)
	if !partnerVerifier.Configured() {
		log.Warn(ctx, "no partner api keys configured; partner routes will respond 503")
	}

	log.Info(ctx, "initialize shared dependencies")

	appInfra, err := infra.New(log).
		WithDB(cfg.DB).
		WithKV(cfg.KV).
		WithAMQP(cfg.AMQP).
		WithRustFS(cfg.RustFS).
		Build()
	if err != nil {
		return dep, fmt.Errorf("infra init failed: %w", err)
	}

	dep.Logger = log
	dep.Infra = appInfra

	log.Info(ctx, "api dependencies initialized")

	return dep, nil
}
