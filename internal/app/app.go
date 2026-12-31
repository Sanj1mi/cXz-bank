// Package app - general build of app (DI)
package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Sanj1mi/cXz-bank/internal/config"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

// TODO: DB pool, rabbit, redis, TB
type App struct {
	fiber *fiber.App
	cfg   *config.Config
}

func New(cfg *config.Config) *App {
	fb := fiber.New(fiber.Config{
		Immutable:    true,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		BodyLimit:    64 * 1024,
	})
	fb.Use(recover.New())
	fb.Get("/healthz", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	return &App{fiber: fb, cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() { errCh <- a.fiber.Listen(a.cfg.HTTPAddr) }()

	select {
	case err := <-errCh:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
		slog.Info("shutting down")
		return a.fiber.ShutdownWithTimeout(10 * time.Second)
	}
}
