package config

type RustFSConfig struct {
	Enabled        bool   `koanf:"enabled"`
	Endpoint       string `koanf:"endpoint" validate:"required,url"`
	AccessKey      string `koanf:"access_key" validate:"required"`
	SecretKey      string `koanf:"secret_key" validate:"required"`
	RequestTimeout string `koanf:"request_timeout" validate:"required"`
}

func (r *RustFSConfig) IsEnabled() bool {
	return r.Enabled
}

func (r *RustFSConfig) GetEndpoint() string {
	return r.Endpoint
}
