package middleware

type CORSConfig struct {
	AllowedOrigins []string `koanf:"allowed_origins"`
	AllowedMethods []string `koanf:"allowed_methods"`
	AllowedHeaders []string `koanf:"allowed_headers"`
	ExposeHeaders  []string `koanf:"expose_headers"`
	MaxAgeSeconds  int      `koanf:"max_age_seconds"`
}
