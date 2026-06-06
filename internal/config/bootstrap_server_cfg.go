package config

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

type ServerConfig struct {
	Db        DbConfig      `koanf:"database" validate:"required"`
	Cache     CacheConfig   `koanf:"redis" validate:"required"`
	FileStore StorageConfig `koanf:"rustfs" validate:"required"`
}

func LoadServerConfig() (*ServerConfig, error) {
	k := koanf.New(".")

	// Transformation into nested hierarchy when using .env
	// eg: DATABASE__URL -> database.url
	err := k.Load(env.Provider("", ".", func(s string) string {
		return strings.ReplaceAll(strings.ToLower(s), "__", ".")
	}), nil)
	if err != nil {
		return nil, err
	}

	var cfg ServerConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}

	// Validation
	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
