// Package auth wires the authentication module.
package auth

import (
	"context"
	"errors"

	"github.com/Sanj1mi/cXz-bank/internal/auth/handlers"
	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
	"github.com/Sanj1mi/cXz-bank/internal/auth/repository"
	"github.com/Sanj1mi/cXz-bank/internal/auth/service"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Module is the assembled auth feature.
type Module struct {
	handler *handlers.Handler
	svc     *service.Service
}

func NewModule(db *pgxpool.Pool, publicURL string) *Module {
	repo := repository.New(db)
	svc := service.New(repo, publicURL)
	return &Module{handler: handlers.New(svc), svc: svc}
}

func (m *Module) RegisterRoutes(r fiber.Router) {
	r.Post("/sign-up", m.handler.SignUp)
	r.Post("/verify-email", m.handler.VerifyEmail)
}

func (m *Module) VerificationLink(ctx context.Context, userID string) (string, string, error) {
	email, link, err := m.svc.VerificationLink(ctx, userID)
	if errors.Is(err, model.ErrNotPending) {
		return "", "", nil
	}
	return email, link, err
}
