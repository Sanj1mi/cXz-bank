// Package rabbitmq holds the generic RabbitMQ mechanics.
package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	// EventsExchange receives every domain event.
	EventsExchange = "cxz.events"

	deadExchange = "cxz.dlx"
	deadQueue    = "cxz.dead"
)

// DeclareBase creates the shared exchanges and the dead-letter queue.
func DeclareBase(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.ExchangeDeclare(EventsExchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare events exchange: %w", err)
	}
	if err := ch.ExchangeDeclare(deadExchange, "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead exchange: %w", err)
	}
	if _, err := ch.QueueDeclare(deadQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead queue: %w", err)
	}
	if err := ch.QueueBind(deadQueue, "", deadExchange, false, nil); err != nil {
		return fmt.Errorf("bind dead queue: %w", err)
	}
	return nil
}

// DeclareQueue creates a durable queue and subscribes it to routingKey.
func DeclareQueue(conn *amqp.Connection, queue, routingKey string) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	args := amqp.Table{"x-dead-letter-exchange": deadExchange}
	if _, err := ch.QueueDeclare(queue, true, false, false, false, args); err != nil {
		return fmt.Errorf("declare queue %s: %w", queue, err)
	}
	if err := ch.QueueBind(queue, routingKey, EventsExchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", queue, err)
	}
	return nil
}
