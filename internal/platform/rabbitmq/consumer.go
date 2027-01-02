package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Handler processes one message. An error sends it to the dead-letter queue.
type Handler func(ctx context.Context, id string, body []byte) error

// Consume processes messages from queue until ctx is cancelled.
func Consume(ctx context.Context, conn *amqp.Connection, queue string, handle Handler) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.Qos(10, 0, false); err != nil {
		return fmt.Errorf("set qos: %w", err)
	}
	msgs, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	for m := range msgs {
		var ackErr error
		if err := handle(ctx, m.MessageId, m.Body); err != nil {
			slog.ErrorContext(ctx, "handle message", "id", m.MessageId, "error", err)
			ackErr = m.Nack(false, false) // в dead-letter очередь
		} else {
			ackErr = m.Ack(false)
		}
		if ackErr != nil {
			return fmt.Errorf("acknowledge: %w", ackErr)
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return errors.New("delivery channel closed")
}
