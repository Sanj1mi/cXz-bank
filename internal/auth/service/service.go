package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrWeakPassword = errors.New("password must be 12 to 128 characters")
)

type userRepository interface {
	CreatePending(ctx context.Context, u model.User) error
	SaveEmailToken(ctx context.Context, userID string, hash []byte) (string, error)
	ActivateByToken(ctx context.Context, hash []byte) error
}

type Service struct {
	users     userRepository
	publicURL string
}

func New(users userRepository, publicURL string) *Service {
	return &Service{
		users:     users,
		publicURL: publicURL,
	}
}

func (s *Service) SignUp(ctx context.Context, email, pass string) error {
	email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return ErrInvalidEmail
	}
	if n := utf8.RuneCountInString(pass); n < 12 || n > 128 {
		return ErrWeakPassword
	}

	hashed, err := hashPassword(pass)
	if err != nil {
		return fmt.Errorf("during hash pass %w", err)
	}

	err = s.users.CreatePending(ctx, model.User{Email: email, PasswordHash: hashed})
	if errors.Is(err, model.ErrEmailTaken) {
		slog.InfoContext(ctx, "sign-up with taken email")
		return nil
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	return s.users.ActivateByToken(ctx, hash[:])
}
