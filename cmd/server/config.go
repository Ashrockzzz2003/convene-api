package main

import (
	"strings"
	"sync"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

type (
	HTTPServerConfig struct {
		ReadHeaderTimeoutSeconds int    `koanf:"read_header_timeout_seconds"`
		ReadTimeoutSeconds       int    `koanf:"read_timeout_seconds"`
		WriteTimeoutSeconds      int    `koanf:"write_timeout_seconds"`
		IdleTimeoutSeconds       int    `koanf:"idle_timeout_seconds"`
		ShutdownTimeoutSeconds   int    `koanf:"shutdown_timeout_seconds"`
		HealthzPath              string `koanf:"healthz_path"`
		Port                     string `koanf:"port"`
	}

	CORSConfig struct {
		AllowedOrigins []string `koanf:"allowed_origins"`
		AllowedMethods []string `koanf:"allowed_methods"`
		AllowedHeaders []string `koanf:"allowed_headers"`
		ExposeHeaders  []string `koanf:"expose_headers"`
		MaxAgeSeconds  int      `koanf:"max_age_seconds"`
	}

	AppConfig struct {
		AppID      string           `koanf:"app_id"`
		HTTPServer HTTPServerConfig `koanf:"http"`
		CORS       CORSConfig       `koanf:"cors"`

		// Each infra component owns it's config
		DB db.Config `koanf:"database"`
		KV kv.Config `koanf:"kv"`
	}
)

var loadConfigOnce = sync.OnceValues(func() (*AppConfig, error) {
	return loadAppConfig()
})

// GetAppConfig returns the singleton application configuration. The
// configuration is loaded once on the first call and reused thereafter.
func GetAppConfig() (*AppConfig, error) {
	return loadConfigOnce()
}

func loadAppConfig() (*AppConfig, error) {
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

	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		DecoderConfig: &mapstructure.DecoderConfig{
			TagName: "koanf",
			DecodeHook: mapstructure.ComposeDecodeHookFunc(
				mapstructure.StringToSliceHookFunc(","),
			),
		},
	}); err != nil {
		return nil, err
	}

	return &cfg, nil
}
