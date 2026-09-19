package amqp

import (
	"context"
	"fmt"
	"sync"
	"time"

	amqpqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp/queries"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	mq "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeName             = "convene.notifications"
	NotificationSkipQueue    = "convene.notification-skip"
	EmailRequestedRoutingKey = "notification.email.requested"

	dialTimeout    = 5 * time.Second
	publishTimeout = 5 * time.Second
)

type Message = amqpqueries.Message

// Client owns the shared RabbitMQ connection and bounded API publisher pool.
type Client struct {
	connection *mq.Connection
	log        *logger.Logger
	messages   chan Message
	stop       chan struct{}
	drain      time.Duration

	admissionMu sync.RWMutex
	accepting   bool
	stopOnce    sync.Once
	publishers  sync.WaitGroup
}

func New(ctx context.Context, cfg Config, log *logger.Logger) (*Client, error) {
	if !cfg.Enabled {
		log.Info(ctx, "AMQP not enabled")
		return nil, nil
	}
	if err := cfg.ValidatePublisher(); err != nil {
		return nil, err
	}

	connection, err := mq.DialConfig(cfg.URL, mq.Config{
		Dial: mq.DefaultDial(dialTimeout),
	})
	if err != nil {
		return nil, fmt.Errorf("dial RabbitMQ: %w", err)
	}
	if err := declareTopology(connection); err != nil {
		_ = connection.Close()
		return nil, err
	}

	channels := make([]*mq.Channel, 0, cfg.PublisherWorkers)
	for range cfg.PublisherWorkers {
		channel, err := connection.Channel()
		if err != nil {
			closeChannels(channels)
			_ = connection.Close()
			return nil, fmt.Errorf("open RabbitMQ publisher channel: %w", err)
		}
		if err := channel.Confirm(false); err != nil {
			_ = channel.Close()
			closeChannels(channels)
			_ = connection.Close()
			return nil, fmt.Errorf("enable RabbitMQ publisher confirms: %w", err)
		}
		channels = append(channels, channel)
	}

	client := &Client{
		connection: connection,
		log:        log,
		messages:   make(chan Message, cfg.PublisherQueueCapacity),
		stop:       make(chan struct{}),
		drain:      time.Duration(cfg.ShutdownDrainTimeoutSeconds) * time.Second,
		accepting:  true,
	}
	for _, channel := range channels {
		client.publishers.Go(func() {
			client.publishLoop(channel)
		})
	}

	log.Info(ctx, "AMQP publisher activated", logger.Int("workers", cfg.PublisherWorkers))
	return client, nil
}

// TryPublish accepts a message without waiting for RabbitMQ. It returns false
// when the client is shutting down or the bounded publisher queue is full.
func (c *Client) TryPublish(message Message) bool {
	c.admissionMu.RLock()
	defer c.admissionMu.RUnlock()

	if !c.accepting {
		return false
	}
	select {
	case c.messages <- message:
		return true
	default:
		c.log.Warn(context.Background(), "AMQP publisher queue full", logger.String("notification_id", message.NotificationID))
		return false
	}
}

// Ping verifies that RabbitMQ is reachable and the notification queue exists.
func (c *Client) Ping(ctx context.Context) error {
	q := amqpqueries.New()
	return q.PingAMQP(ctx, c.connection, NotificationSkipQueue)
}

func (c *Client) publishLoop(channel *mq.Channel) {
	defer func() { _ = channel.Close() }()

	for {
		select {
		case <-c.stop:
			c.drainMessages(channel)
			return
		default:
		}

		select {
		case message := <-c.messages:
			c.publish(context.Background(), channel, message)
		case <-c.stop:
			c.drainMessages(channel)
			return
		}
	}
}

func (c *Client) drainMessages(channel *mq.Channel) {
	ctx, cancel := context.WithTimeout(context.Background(), c.drain)
	defer cancel()

	for {
		select {
		case message := <-c.messages:
			c.publish(ctx, channel, message)
		case <-ctx.Done():
			c.log.Warn(ctx, "AMQP shutdown drain timed out")
			return
		default:
			return
		}
	}
}

func (c *Client) publish(parent context.Context, channel *mq.Channel, message Message) {
	ctx, cancel := context.WithTimeout(parent, publishTimeout)
	defer cancel()

	q := amqpqueries.New()
	acked, err := q.PublishEmail(ctx, channel, ExchangeName, EmailRequestedRoutingKey, message)
	if err != nil {
		c.log.Error(ctx, "AMQP publish failed", logger.Err(err), logger.String("notification_id", message.NotificationID))
		return
	}
	if !acked {
		c.log.Error(ctx, "AMQP publisher rejected notification", logger.String("notification_id", message.NotificationID))
	}
}

// Shutdown stops message admission, drains accepted messages for the configured
// timeout, then closes the RabbitMQ connection.
func (c *Client) Shutdown() error {
	c.admissionMu.Lock()
	c.accepting = false
	c.stopOnce.Do(func() { close(c.stop) })
	c.admissionMu.Unlock()

	c.publishers.Wait()
	return c.connection.Close()
}

func closeChannels(channels []*mq.Channel) {
	for _, channel := range channels {
		_ = channel.Close()
	}
}

func declareTopology(connection *mq.Connection) error {
	channel, err := connection.Channel()
	if err != nil {
		return fmt.Errorf("open RabbitMQ topology channel: %w", err)
	}
	defer func() { _ = channel.Close() }()

	if err := channel.ExchangeDeclare(ExchangeName, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare RabbitMQ exchange: %w", err)
	}
	if _, err := channel.QueueDeclare(NotificationSkipQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare RabbitMQ queue: %w", err)
	}
	if err := channel.QueueBind(NotificationSkipQueue, EmailRequestedRoutingKey, ExchangeName, false, nil); err != nil {
		return fmt.Errorf("bind RabbitMQ queue: %w", err)
	}
	return nil
}
