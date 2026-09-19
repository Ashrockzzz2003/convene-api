package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
)

func main() {
	appID := pkg.GetAppID()
	env := pkg.GetEnv()

	log, err := logger.New(appID, env, "info", true)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := GetAppConfig()
	if err != nil {
		log.Fatal(ctx, "load notification skip config", logger.Err(err))
		return
	}
	if err := consumeNotifications(ctx, cfg.AMQP, log); err != nil {
		log.Fatal(ctx, "notification skip consumer failed", logger.Err(err))
	}
}
