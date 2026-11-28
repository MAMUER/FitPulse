package queue

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type queueDeclarer interface {
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error)
}

func DeclareQueueWithDLQ(ch queueDeclarer, queueName string) error {
	dlqName := queueName + ".dlq"

	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare DLQ: %w", err)
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": dlqName,
		"x-message-ttl":             86400000,
		"x-max-length":              10000,
	}

	if _, err := ch.QueueDeclare(queueName, true, false, false, false, args); err != nil {
		return fmt.Errorf("declare main queue: %w", err)
	}

	return nil
}
