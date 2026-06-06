package config

type PostgresConfig struct {
	Enabled      bool   `koanf:"enabled"`
	URL          string `koanf:"url" validate:"required,url"`
	PoolMaxConns int    `koanf:"pool_max_conns" validate:"required,gt=0"`
	PoolMinConns int    `koanf:"pool_min_conns" validate:"gte=0"`
	PoolMaxIdle  string `koanf:"pool_max_idle_time" validate:"required"`
	PoolTimeout  string `koanf:"pool_timeout" validate:"required"`
	PoolMaxLife  string `koanf:"pool_max_life_time" validate:"required"`
}

func (p *PostgresConfig) IsEnabled() bool {
	return p.Enabled
}

func (p *PostgresConfig) GetDSN() string {
	return p.URL
}
