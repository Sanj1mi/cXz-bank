// Package auth wires the authentication module.
package auth

import (
	"github.com/Sanj1mi/cXz-bank/internal/auth/handlers"
	"github.com/Sanj1mi/cXz-bank/internal/auth/repository"
	"github.com/Sanj1mi/cXz-bank/internal/auth/service"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Module is the assembled auth feature.
type Module struct {
	handler *handlers.Handler
}

func NewModule(db *pgxpool.Pool, publicURL string) *Module {
	repo := repository.New(db)
	svc := service.New(repo, publicURL)
	return &Module{handler: handlers.New(svc)}
}

func (m *Module) RegisterRoutes(r fiber.Router) {
	r.Post("/sign-up", m.handler.SignUp)
}
