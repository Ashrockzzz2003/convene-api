package config

import "time"

type RedisConfig struct {
	Enabled      bool   `koanf:"enabled"`
	URL          string `koanf:"url" validate:"required,url"`
	PoolMaxConns int    `koanf:"pool_max_conns" validate:"required,gt=0"`
	PoolMinIdle  int    `koanf:"pool_min_idle" validate:"gte=0"`
}

func (r *RedisConfig) IsEnabled() bool {
	return r.Enabled
}

func (r *RedisConfig) GetDSN() string {
	return r.URL
}

func (r *RedisConfig) GetTimeout() time.Duration {
	return 5 * time.Second
}
