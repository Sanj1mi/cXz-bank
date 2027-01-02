// Package notification delivers messages to users.
package notification

import (
	"github.com/Sanj1mi/cXz-bank/internal/platform/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

const queueUserRegistered = "notification.user-registered"

// Declare creates the queues this feature consumes.
func Declare(conn *amqp.Connection, userRegisteredKey string) error {
	return rabbitmq.DeclareQueue(conn, queueUserRegistered, userRegisteredKey)
}
