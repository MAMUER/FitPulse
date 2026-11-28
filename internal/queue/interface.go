package queue

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher interface {
	Publish(ctx context.Context, event interface{}) error
	Ping() error
	Close() error
}

type Consumer interface {
	Messages() <-chan amqp.Delivery
	Ack(tag uint64, multiple bool) error
	Nack(tag uint64, multiple, requeue bool) error
	Close() error
	Channel() *amqp.Channel
}
