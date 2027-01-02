// Package app - general build of app (DI)
package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Sanj1mi/cXz-bank/internal/auth"
	"github.com/Sanj1mi/cXz-bank/internal/config"
	"github.com/Sanj1mi/cXz-bank/internal/platform/postgres"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TODO: DB pool, rabbit, redis, TB
type App struct {
	fiber *fiber.App
	cfg   *config.Config
	db    *pgxpool.Pool
}

// New - build app with all DI and connections
func New(ctx context.Context, cfg *config.Config) (*App, error) {
	// db
	db, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres %w", err)
	}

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

	fb.Get("/readyz", func(c fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(pingCtx); err != nil {
			slog.Error("db not ready to data stream", "error", err)
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		return c.SendStatus(fiber.StatusOK)
	})

	auth.NewModule(db, cfg.PublicURL).RegisterRoutes(fb.Group("/api/v1/auth"))

	return &App{
		fiber: fb,
		cfg:   cfg,
		db:    db,
	}, nil
}

// Run - just exec until ctx cancel
func (a *App) Run(ctx context.Context) error {
	defer a.db.Close()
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
