package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/api"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
)

func Serve(appID, env string) {
	// File sink needs a writable CWD; Cloud Run (distroless nonroot) does not.
	// Prefer stdout/stderr so logs land in the platform log stream.
	logToFile := env == "dev"
	log, err := logger.New(appID, env, "info", logToFile)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	// A singal ctx which is cancelled on both SIGINT/SIGTERM and propagates
	// through every downstream call
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info(ctx, "init api dependencies")
	deps, err := initDependencies(ctx, log)
	if err != nil {
		log.Fatal(ctx, "init api dependencies failed", logger.Err(err))
		return
	}
	defer deps.Close()

	handler := api.BootstrapApi(deps.AppConfig.Routes, deps.AppConfig.CORS, deps.Infra, log)

	log.Info(ctx, "initializing HTTP server")
	httpSrv := NewServer(&Options{
		Config: &deps.AppConfig.HTTPServer,
		Logger: log,
	}, handler)

	serverErr := make(chan error, 1)
	go func() {
		log.Info(ctx, "starting HTTP server")
		if err := httpSrv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Fatal(ctx, "http server failed", logger.Err(err))
	case <-ctx.Done():
		log.Info(ctx, "shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(deps.AppConfig.HTTPServer.ShutdownTimeoutSeconds)*time.Second,
	)
	defer cancel()
	if err := httpSrv.Stop(shutdownCtx); err != nil {
		log.Error(shutdownCtx, "http server shutdown", logger.Err(err))
		return
	}
	log.Info(shutdownCtx, "server gracefully shutdown")
}

func main() {
	appID := pkg.GetAppID() // can panic
	env := pkg.GetEnv()     // can panic
	Serve(appID, env)
}
