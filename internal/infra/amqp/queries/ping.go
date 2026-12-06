package amqpqueries

import (
	"context"
	"fmt"

	mq "github.com/rabbitmq/amqp091-go"
)

func (q *Queries) PingAMQP(ctx context.Context, connection *mq.Connection, queue string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	channel, err := connection.Channel()
	if err != nil {
		return fmt.Errorf("open RabbitMQ health channel: %w", err)
	}
	defer func() { _ = channel.Close() }()

	if _, err := channel.QueueInspect(queue); err != nil {
		return fmt.Errorf("inspect RabbitMQ notification queue: %w", err)
	}
	return nil
}
