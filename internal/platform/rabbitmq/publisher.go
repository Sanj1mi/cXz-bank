package rabbitmq

import (
	"context"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publisher sends persistent messages and waits for broker confirms.
type Publisher struct {
	ch *amqp.Channel
}

// NewPublisher opens a channel in confirm mode.
func NewPublisher(conn *amqp.Connection) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("open channel: %w", err)
	}
	if err := ch.Confirm(false); err != nil {
		return nil, fmt.Errorf("enable confirms: %w", err)
	}
	return &Publisher{ch: ch}, nil
}

// Publish returns only after the broker has confirmed the message.
func (p *Publisher) Publish(ctx context.Context, id, routingKey string, body []byte) error {
	confirm, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, EventsExchange, routingKey, false, false,
		amqp.Publishing{
			MessageId:    id,
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		})
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}
	ok, err := confirm.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait confirm: %w", err)
	}
	if !ok {
		return errors.New("broker rejected message")
	}
	return nil
}
