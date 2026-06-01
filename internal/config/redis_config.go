package config

type RedisConfig struct {
	Enabled      bool   `koanf:"enabled"`
	URL          string `koanf:"url" validate:"required,url"`
	PoolMaxConns int    `koanf:"pool_max_conns" validate:"required,gt=0"`
	PoolMinIdle  int    `koanf:"pool_min_idle" validate:"gte=0"`
}
