// Package amqp contains RabbitMQ infrastructure configuration and clients.
package amqp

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
