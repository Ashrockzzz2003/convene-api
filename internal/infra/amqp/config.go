// Package amqp contains RabbitMQ infrastructure configuration and clients.
package amqp

import "fmt"

// Config holds the RabbitMQ settings shared by API publishers and consumers.
// Process-specific fields are populated only by the process that uses them.
type Config struct {
	Enabled                     bool   `koanf:"enabled"`
	URL                         string `koanf:"url"`
	PublisherWorkers            int    `koanf:"publisher_workers"`
	PublisherQueueCapacity      int    `koanf:"publisher_queue_capacity"`
	ShutdownDrainTimeoutSeconds int    `koanf:"shutdown_drain_timeout_seconds"`
	Queue                       string `koanf:"queue"`
}

func (c Config) ValidatePublisher() error {
	if !c.Enabled {
		return nil
	}
	if c.URL == "" {
		return fmt.Errorf("AMQP URL is required when enabled")
	}
	if c.PublisherWorkers <= 0 {
		return fmt.Errorf("AMQP publisher workers must be greater than zero")
	}
	if c.PublisherQueueCapacity <= 0 {
		return fmt.Errorf("AMQP publisher queue capacity must be greater than zero")
	}
	if c.ShutdownDrainTimeoutSeconds <= 0 {
		return fmt.Errorf("AMQP shutdown drain timeout must be greater than zero")
	}
	return nil
}
