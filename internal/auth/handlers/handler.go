package handlers

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Sanj1mi/cXz-bank/internal/auth/service"
	"github.com/gofiber/fiber/v3"
)

type signUpService interface {
	SignUp(ctx context.Context, email, password string) error
}

type Handler struct{ svc signUpService }

func New(svc signUpService) *Handler { return &Handler{svc: svc} }

func (h *Handler) SignUp(c fiber.Ctx) error {
	var req signUpRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := h.svc.SignUp(c.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidEmail), errors.Is(err, service.ErrWeakPassword):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case err != nil:
		slog.ErrorContext(c.Context(), "sign-up failed", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.SendStatus(fiber.StatusAccepted)
}
