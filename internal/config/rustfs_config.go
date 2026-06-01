package config

type RustFSConfig struct {
	Enabled        bool   `koanf:"enabled"`
	Endpoint       string `koanf:"endpoint" validate:"required,url"`
	AccessKey      string `koanf:"access_key" validate:"required"`
	SecretKey      string `koanf:"secret_key" validate:"required"`
	RequestTimeout string `koanf:"request_timeout" validate:"required"`
}
