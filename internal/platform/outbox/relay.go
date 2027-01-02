// Package outbox moves events from the outbox table to the broker.
package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	interval     = time.Second
	batchTimeout = 10 * time.Second

	selectPending = `
		SELECT id::text, topic, payload
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at
		LIMIT 10
		FOR UPDATE SKIP LOCKED`

	markPublished = `UPDATE outbox SET published_at = now() WHERE id = $1`
)

type publisher interface {
	Publish(ctx context.Context, id, routingKey string, body []byte) error
}

type event struct {
	ID      string
	Topic   string
	Payload []byte
}

// Relay publishes pending events at least once.
type Relay struct {
	db  *pgxpool.Pool
	pub publisher
}

// NewRelay returns a relay reading from db and writing to pub.
func NewRelay(db *pgxpool.Pool, pub publisher) *Relay {
	return &Relay{db: db, pub: pub}
}

// Run polls the outbox until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		err := r.publishBatch(ctx)
		switch {
		case err == nil || ctx.Err() != nil:
		case errors.Is(err, amqp.ErrClosed):
			return err // the channel is gone: let the process restart
		default:
			slog.ErrorContext(ctx, "publish outbox batch", "error", err)
		}
	}
}

func (r *Relay) publishBatch(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, batchTimeout)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, selectPending)
	if err != nil {
		return fmt.Errorf("select events: %w", err)
	}
	events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[event])
	if err != nil {
		return fmt.Errorf("read events: %w", err)
	}

	var publishErr error
	for _, e := range events {
		if publishErr = r.pub.Publish(ctx, e.ID, e.Topic, e.Payload); publishErr != nil {
			break // keep the marks of the events already sent
		}
		if _, err := tx.Exec(ctx, markPublished, e.ID); err != nil {
			return fmt.Errorf("mark published: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return publishErr
}
