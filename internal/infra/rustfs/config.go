// Package rustfs configures the RustFS S3-compatible object-storage client.
package rustfs

import "fmt"

// Config identifies the RustFS S3 endpoint and the bucket owned by this API.
type Config struct {
	Enabled               bool   `koanf:"enabled"`
	Endpoint              string `koanf:"endpoint"`
	AccessKeyID           string `koanf:"access_key_id"`
	SecretAccessKey       string `koanf:"secret_access_key"`
	Region                string `koanf:"region"`
	Bucket                string `koanf:"bucket"`
	PresignExpirySeconds  int    `koanf:"presign_expiry_seconds"`
	RequestTimeoutSeconds int    `koanf:"request_timeout_seconds"`
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.Endpoint == "" {
		return fmt.Errorf("rustfs endpoint is required when enabled")
	}
	if c.AccessKeyID == "" {
		return fmt.Errorf("rustfs access key ID is required when enabled")
	}
	if c.SecretAccessKey == "" {
		return fmt.Errorf("rustfs secret access key is required when enabled")
	}
	if c.Region == "" {
		return fmt.Errorf("rustfs region is required when enabled")
	}
	if c.Bucket == "" {
		return fmt.Errorf("rustfs bucket is required when enabled")
	}
	if c.PresignExpirySeconds <= 0 {
		return fmt.Errorf("rustfs presign expiry must be greater than zero")
	}
	if c.RequestTimeoutSeconds <= 0 {
		return fmt.Errorf("rustfs request timeout must be greater than zero")
	}
	return nil
}
