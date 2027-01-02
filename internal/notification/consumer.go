package notification

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Sanj1mi/cXz-bank/internal/platform/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

// LinkProvider returns an empty email if no letter is needed.
type LinkProvider interface {
	VerificationLink(ctx context.Context, userID string) (email, link string, err error)
}

// Consume sends a verification letter for every registered user.
func Consume(ctx context.Context, conn *amqp.Connection, links LinkProvider, sender *Sender) error {
	return rabbitmq.Consume(ctx, conn, queueUserRegistered,
		func(ctx context.Context, _ string, body []byte) error {
			var event struct {
				UserID string `json:"user_id"`
			}
			if err := json.Unmarshal(body, &event); err != nil {
				return fmt.Errorf("decode event: %w", err)
			}
			email, link, err := links.VerificationLink(ctx, event.UserID)
			if err != nil {
				return fmt.Errorf("verification link: %w", err)
			}
			if email == "" {
				return nil // already verified
			}
			return sender.SendVerification(email, link)
		})
}
