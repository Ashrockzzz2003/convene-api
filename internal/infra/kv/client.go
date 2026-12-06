package kv

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Enabled            bool          `koanf:"enabled"`
	URL                string        `koanf:"url"`
	Username           string        `koanf:"username"`
	Password           string        `koanf:"password"`
	DB                 int           `koanf:"db"`
	DialTimeout        time.Duration `koanf:"dial_timeout"`
	ReadTimeout        time.Duration `koanf:"read_timeout"`
	WriteTimeout       time.Duration `koanf:"write_timeout"`
	PoolSize           int           `koanf:"pool_size"`
	MinIdleConnections int           `koanf:"min_idle_conns"`
}

type Client struct {
	Redis *redis.Client
}

func New(ctx context.Context, cfg Config, log *logger.Logger) (*Client, error) {
	if !cfg.Enabled {
		log.Info(ctx, "kv store not enabled")
		return nil, nil
	}

	opts := &redis.Options{
		Username:        cfg.Username,
		Password:        cfg.Password,
		DB:              cfg.DB,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConnections,
		ConnMaxIdleTime: 5 * time.Minute,
	}
	if cfg.URL != "" {
		parsed, err := redis.ParseURL(cfg.URL)
		if err != nil {
			opts.Addr = cfg.URL
		} else {
			opts = parsed
			opts.PoolSize = cfg.PoolSize
			opts.MinIdleConns = cfg.MinIdleConnections
			opts.ConnMaxIdleTime = 5 * time.Minute
			if cfg.DialTimeout > 0 {
				opts.DialTimeout = cfg.DialTimeout
			}
			if cfg.ReadTimeout > 0 {
				opts.ReadTimeout = cfg.ReadTimeout
			}
			if cfg.WriteTimeout > 0 {
				opts.WriteTimeout = cfg.WriteTimeout
			}
		}
	}

	rdb := redis.NewClient(opts)

	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		log.Error(ctx, "failed to start kv store", logger.Err(err))
		return nil, err
	}

	log.Info(ctx, "kv store activated")
	return &Client{
		Redis: rdb,
	}, nil
}

func (kv *Client) Shutdown() error {
	return nil
}
