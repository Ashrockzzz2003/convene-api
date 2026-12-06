package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/IAmRiteshKoushik/convene-platform/internal/api"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/mailer"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/partnerauth"
	"github.com/knadh/koanf/parsers/toml/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const defaultAPIConfigPath = "./config/api/config.toml"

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
		Partner    partnerauth.Config `koanf:"partner"`
		// ACM Compute registration DB. Env-only; never put the URL in toml.
		AcmComputeDatabaseURL string
		// SMTP app password. Env-only.
		SMTP mailer.Config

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

func resolveAPIConfigPath() string {
	if p := os.Getenv("CONFIG_PATH"); p != "" {
		return p
	}
	if strings.EqualFold(os.Getenv("ENVIRONMENT"), "prod") {
		return "./config/api/config.prod.toml"
	}
	return defaultAPIConfigPath
}

func loadAppConfig() (*AppConfig, error) {
	k := koanf.New(".")

	path := resolveAPIConfigPath()
	err := k.Load(file.Provider(path), toml.Parser())
	if err != nil {
		return nil, fmt.Errorf("load config %s: %w", path, err)
	}

	var cfg AppConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}

	applyEnvOverrides(&cfg)

	return &cfg, nil
}

func applyEnvOverrides(cfg *AppConfig) {
	if v := os.Getenv("PORT"); v != "" {
		cfg.HTTPServer.Port = v
	}
	if v := os.Getenv("APP_ID"); v != "" {
		cfg.AppID = v
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.DB.URL = v
	}
	if v := os.Getenv("DB_POOL_MAX_CONNS"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 {
			cfg.DB.PoolMaxConns = int32(n)
		}
	}
	if v := os.Getenv("DB_POOL_MIN_CONNS"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n >= 0 {
			cfg.DB.PoolMinConns = int32(n)
		}
	}

	if v := firstEnv("RUSTFS_ENDPOINT", "AWS_ENDPOINT_URL_S3", "AWS_ENDPOINT_URL"); v != "" {
		cfg.RustFS.Endpoint = v
	}
	if v := firstEnv("RUSTFS_ACCESS_KEY_ID", "AWS_ACCESS_KEY_ID"); v != "" {
		cfg.RustFS.AccessKeyID = v
	}
	if v := firstEnv("RUSTFS_SECRET_ACCESS_KEY", "AWS_SECRET_ACCESS_KEY"); v != "" {
		cfg.RustFS.SecretAccessKey = v
	}
	if v := firstEnv("RUSTFS_REGION", "AWS_REGION"); v != "" {
		cfg.RustFS.Region = v
	}
	if v := firstEnv("RUSTFS_BUCKET", "S3_BUCKET"); v != "" {
		cfg.RustFS.Bucket = v
	}
	if v := os.Getenv("RUSTFS_PRESIGN_EXPIRY_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.RustFS.PresignExpirySeconds = n
		}
	}

	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.CORS.AllowedOrigins = splitCSV(v)
	}

	// Partner (ACM registration backend) API keys live only in env in prod.
	if v := os.Getenv("ACCOMMODATION_PARTNER_API_KEYS"); v != "" {
		cfg.Partner.AccommodationAPIKeys = splitCSV(v)
	}
	if v := os.Getenv("ACCOMMODATION_HOLD_TTL_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Partner.AccommodationHoldTTLMinutes = n
		}
	}
	if v := os.Getenv("ACM_COMPUTE_DATABASE_URL"); v != "" {
		cfg.AcmComputeDatabaseURL = v
	}

	cfg.SMTP.Host = firstNonEmpty(os.Getenv("SMTP_HOST"), "smtp.gmail.com")
	cfg.SMTP.Port = firstNonEmpty(os.Getenv("SMTP_PORT"), "587")
	cfg.SMTP.Username = strings.TrimSpace(os.Getenv("SMTP_USERNAME"))
	cfg.SMTP.Password = strings.ReplaceAll(strings.TrimSpace(os.Getenv("SMTP_PASSWORD")), " ", "")
	cfg.SMTP.From = firstNonEmpty(os.Getenv("SMTP_FROM"), cfg.SMTP.Username)
	if !cfg.SMTP.Ready() {
		cfg.SMTP = mailer.Config{}
	}
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
