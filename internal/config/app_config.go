package config

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

type (
	HTTPServerConfig struct {
		ReadHeaderTimeoutSeconds int    `koanf:"HTTP__READ_HEADER_TIMEOUT_SECONDS"`
		ReadTimeoutSeconds       int    `koanf:"HTTP__READ_TIMEOUT_SECONDS"`
		WriteTimeoutSeconds      int    `konaf:"HTTP__WRITE_TIMEOUT_SECONDS"`
		IdleTimeoutSeconds       int    `konaf:"HTTP__IDLE_TIMEOUT_SECONDS"`
		ShutdownTimeoutSeconds   int    `koanf:"HTTP__SHUTDOWN_TIMEOUT_SECONDS"`
		HealthzPath              string `konaf:"HTTP__HEALTHZ_PATH"`
		Port                     string `koanf:"HTTP__PORT"`
	}

	CORSConfig struct {
		AllowedOrigins []string `koanf:"CORS__ALLOWED_ORIGINS"`
		AllowedMethods []string `koanf:"CORS__ALLOWED_METHODS"`
		AllowedHeaders []string `koanf:"CORS__ALLOWED_HEADERS"`
		ExposeHeaders  []string `koanf:"CORS__EXPOSE_HEADERS"`
		MaxAgeSeconds  int      `koanf:"CORS__MAX_AGE_SECONDS"`
	}

	AppConfig struct {
		AppID      string `koanf:"APP_ID"`
		HTTPServer HTTPServerConfig
		CORS       CORSConfig
	}
)

func LoadAppConfig() (*AppConfig, error) {
	k := koanf.New(".")

	// Transformation into nested hierarchy when using .env
	// eg: DATABASE__URL -> database.url
	err := k.Load(env.Provider("", ".", func(s string) string {
		return strings.ReplaceAll(s, "__", ".")
	}), nil)
	if err != nil {
		return nil, err
	}

	var cfg AppConfig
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
