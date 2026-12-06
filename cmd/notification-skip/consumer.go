package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	devutilmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
	mq "github.com/rabbitmq/amqp091-go"
)

const amqpDialTimeout = 5 * time.Second

func consumeNotifications(ctx context.Context, cfg amqp.Config, log *logger.Logger) error {
	if !cfg.Enabled {
		log.Info(ctx, "AMQP not enabled")
		return nil
	}
	if cfg.URL == "" {
		return fmt.Errorf("AMQP URL is required when enabled")
	}
	if cfg.Queue == "" {
		return fmt.Errorf("AMQP queue is required when enabled")
	}

	connection, err := mq.DialConfig(cfg.URL, mq.Config{Dial: mq.DefaultDial(amqpDialTimeout)})
	if err != nil {
		return fmt.Errorf("dial RabbitMQ: %w", err)
	}
	defer func() { _ = connection.Close() }()

	channel, err := connection.Channel()
	if err != nil {
		return fmt.Errorf("open RabbitMQ consumer channel: %w", err)
	}
	defer func() { _ = channel.Close() }()

	if _, err := channel.QueueInspect(cfg.Queue); err != nil {
		return fmt.Errorf("inspect RabbitMQ notification queue: %w", err)
	}
	if err := channel.Qos(1, 0, false); err != nil {
		return fmt.Errorf("configure RabbitMQ consumer prefetch: %w", err)
	}

	deliveries, err := channel.Consume(cfg.Queue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume RabbitMQ notification queue: %w", err)
	}
	log.Info(ctx, "notification skip consumer started", logger.String("queue", cfg.Queue))

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("RabbitMQ notification consumer stopped")
			}

			logNotification(ctx, log, delivery.Body)
			if err := delivery.Ack(false); err != nil {
				return fmt.Errorf("acknowledge notification: %w", err)
			}
		}
	}
}

func logNotification(ctx context.Context, log *logger.Logger, body []byte) {
	var notification devutilmodels.NotificationEnvelope
	if err := json.Unmarshal(body, &notification); err != nil {
		log.Warn(ctx, "skipping malformed notification", logger.Err(err))
		return
	}
	if err := validateNotification(notification); err != nil {
		log.Warn(ctx, "skipping malformed notification", logger.Err(err), logger.String("notification_id", notification.NotificationID))
		return
	}

	log.Info(ctx, "email notification skipped", logger.String("notification_id", notification.NotificationID), logger.String("recipient", notification.Email.Recipient), logger.String("subject", notification.Email.Subject), logger.String("body", notification.Email.Body))
}

func validateNotification(notification devutilmodels.NotificationEnvelope) error {
	if notification.Version != 1 {
		return fmt.Errorf("unsupported notification version")
	}
	if notification.NotificationID == "" {
		return fmt.Errorf("notification ID is required")
	}
	if notification.NotificationType != devutilmodels.NotificationTypeEmail {
		return fmt.Errorf("unsupported notification type")
	}
	if strings.TrimSpace(notification.Email.Recipient) == "" {
		return fmt.Errorf("email recipient is required")
	}
	if strings.TrimSpace(notification.Email.Subject) == "" {
		return fmt.Errorf("email subject is required")
	}
	if strings.TrimSpace(notification.Email.Body) == "" {
		return fmt.Errorf("email body is required")
	}
	return nil
}
