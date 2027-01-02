// Command worker runs the background processes.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Sanj1mi/cXz-bank/internal/auth"
	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
	"github.com/Sanj1mi/cXz-bank/internal/config"
	"github.com/Sanj1mi/cXz-bank/internal/logger"
	"github.com/Sanj1mi/cXz-bank/internal/notification"
	"github.com/Sanj1mi/cXz-bank/internal/platform/outbox"
	"github.com/Sanj1mi/cXz-bank/internal/platform/postgres"
	"github.com/Sanj1mi/cXz-bank/internal/platform/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
	"golang.org/x/sync/errgroup"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger.Init(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer db.Close()

	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer func() { _ = conn.Close() }()
	closed := conn.NotifyClose(make(chan *amqp.Error, 1))

	// Queues must exist before the relay publishes, or events are dropped.
	if err := rabbitmq.DeclareBase(conn); err != nil {
		return err
	}
	if err := notification.Declare(conn, model.TopicUserRegistered); err != nil {
		return err
	}

	pub, err := rabbitmq.NewPublisher(conn)
	if err != nil {
		return err
	}

	authModule := auth.NewModule(db, cfg.PublicURL)
	sender := notification.NewSender(cfg.SMTPAddr)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return outbox.NewRelay(db, pub).Run(gctx)
	})
	g.Go(func() error {
		return notification.Consume(gctx, conn, authModule, sender)
	})
	g.Go(func() error {
		select {
		case amqpErr := <-closed:
			return fmt.Errorf("rabbitmq connection closed: %v", amqpErr)
		case <-gctx.Done():
			return nil
		}
	})

	slog.Info("worker started")
	return g.Wait()
}
