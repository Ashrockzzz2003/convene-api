package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	httpserver "github.com/IAmRiteshKoushik/convene-platform/internal/http-server"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func Serve(appID string) {
	log, err := logger.New(appID)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	// A singal ctx which is cancelled on both SIGINT/SIGTERM and propagates
	// through every downstream call
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info(ctx, "initialize server dependencies")
	dep, err := initDependencies(ctx, log)
	if err != nil {
		log.Fatal(ctx, "initialize dependencies", err)
	}
	defer dep.Close()

	log.Info(ctx, "initializing HTTP server")
	httpSrv := httpserver.NewServer(&httpserver.Options{
		AppConfig: &dep.AppConfig,
		Logger:    log,
	})

	serverErr := make(chan error, 1)
	go func() {
		log.Info(ctx, "starting HTTP server")
		if err := httpSrv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Fatal(ctx, "http server failed", err)
	case <-ctx.Done():
		log.Info(ctx, "shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(dep.AppConfig.HTTPServer.ShutdownTimeoutSeconds)*time.Second,
	)
	defer cancel()
	if err := httpSrv.Stop(shutdownCtx); err != nil {
		log.Error(shutdownCtx, "http server shutdown", err)
		return
	}
	log.Info(shutdownCtx, "server gracefully shutdown")
}
