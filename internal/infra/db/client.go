package db

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Enabled            bool   `koanf:"enabled"`
	URL                string `koanf:"url" validate:"required,url"`
	PoolMaxConns       int32  `koanf:"pool_max_conns" validate:"gt=0"`
	PoolMinConns       int32  `koanf:"pool_min_conns" validate:"gte=0"`
	PoolMaxIdleSeconds int    `koanf:"pool_max_idle_seconds" validate:"gte=0"`
	PoolMaxLifeSeconds int    `koanf:"pool_max_life_seconds" validate:"gt=0"`
	PingTimeoutSeconds int    `koanf:"ping_timeout_seconds" validate:"gt=0"`
}

type Client struct {
	Pg *pgxpool.Pool
}

func New(ctx context.Context, cfg Config, log *logger.Logger) (*Client, error) {
	if !cfg.Enabled {
		log.Info(ctx, "db not enabled")
		return nil, nil
	}

	dbConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		log.Error(ctx, "failed to parse db config", logger.Err(err))
		return nil, err
	}

	dbConfig.MaxConns = cfg.PoolMaxConns
	dbConfig.MinConns = cfg.PoolMinConns
	dbConfig.MaxConnIdleTime = time.Duration(cfg.PoolMaxIdleSeconds) * time.Second
	dbConfig.MaxConnLifetime = time.Duration(cfg.PoolMaxLifeSeconds) * time.Second

	dbPool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		log.Error(ctx, "failed to create db pool", logger.Err(err))
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.PingTimeoutSeconds)*time.Second)
	defer cancel()

	if err := dbPool.Ping(pingCtx); err != nil {
		dbPool.Close()
		log.Error(ctx, "failed to ping db pool", logger.Err(err))
		return nil, err
	}

	log.Info(ctx, "db activated")
	return &Client{
		Pg: dbPool,
	}, nil
}

func (db *Client) Shutdown() error {
	db.Pg.Close()

	return nil
}
