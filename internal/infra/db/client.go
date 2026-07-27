package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Enabled      bool   `koanf:"enabled"`
	URL          string `koanf:"url" validate:"required,url"`
	PoolMaxConns int    `koanf:"pool_max_conns" validate:"required,gt=0"`
	PoolMinConns int    `koanf:"pool_min_conns" validate:"gte=0"`
	PoolMaxIdle  string `koanf:"pool_max_idle_time" validate:"required"`
	PoolTimeout  string `koanf:"pool_timeout" validate:"required"`
	PoolMaxLife  string `koanf:"pool_max_life_time" validate:"required"`
}

func (c *Config) IsEnabled() bool {
	return c.Enabled
}

func (c *Config) GetDSN() string {
	return c.URL
}

type Client struct {
	DB *pgxpool.Pool
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	dbConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OLTP configuration %w", err)
	}
	dbConfig.MaxConns = int32(cfg.PoolMaxConns)

	dbPool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize OLTP connection pool: %w", err)
	}

	return &Client{
		DB: dbPool,
	}, nil
}

func (db *Client) Startup() error {
	return nil
}

func (db *Client) Shutdown() error {
	db.DB.Close()

	return nil
}
