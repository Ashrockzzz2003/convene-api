package main

import (
	"os"
	"sync"

	"github.com/IAmRiteshKoushik/convene-platform/internal/api"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/knadh/koanf/parsers/toml/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const apiConfigPath = "./config/api/config.toml"

type (
	HTTPServerConfig struct {
		ReadHeaderTimeoutSeconds int    `koanf:"read_header_timeout_seconds"`
		ReadTimeoutSeconds       int    `koanf:"read_timeout_seconds"`
		WriteTimeoutSeconds      int    `koanf:"write_timeout_seconds"`
		IdleTimeoutSeconds       int    `koanf:"idle_timeout_seconds"`
		ShutdownTimeoutSeconds   int    `koanf:"shutdown_timeout_seconds"`
		Port                     string `koanf:"port"`
	}

	AppConfig struct {
		AppID      string                `koanf:"app_id"`
		HTTPServer HTTPServerConfig      `koanf:"http"`
		CORS       middleware.CORSConfig `koanf:"cors"`
		Routes     *api.RouteConfig

		// Each infra component owns it's config
		DB     db.Config     `koanf:"database"`
		KV     kv.Config     `koanf:"kv"`
		AMQP   amqp.Config   `koanf:"amqp"`
		RustFS rustfs.Config `koanf:"rustfs"`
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

	err := k.Load(file.Provider(apiConfigPath), toml.Parser())
	if err != nil {
		return nil, err
	}

	var cfg AppConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}

	if url := os.Getenv("DATABASE_URL"); url != "" {
		cfg.DB.URL = url
	}

	// Use for DEBUGGING purposes
	// pkg.PrettyPrint(cfg)

	return &cfg, nil
}
