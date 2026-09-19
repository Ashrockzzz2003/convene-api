package amqpqueries

import (
	"context"

	mq "github.com/rabbitmq/amqp091-go"
)

func (q *Queries) PublishEmail(ctx context.Context, channel *mq.Channel, exchange, routingKey string, message Message) (bool, error) {
	confirmation, err := channel.PublishWithDeferredConfirmWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		mq.Publishing{
			ContentType:  "application/json",
			DeliveryMode: mq.Persistent,
			MessageId:    message.NotificationID,
			Body:         message.Body,
		},
	)
	if err != nil {
		return false, err
	}

	if _, err := confirmation.WaitContext(ctx); err != nil {
		return false, err
	}
	return confirmation.Acked(), nil
}
