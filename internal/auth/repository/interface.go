package repository

import (
	"context"

	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
)

// TODO
type userRepository interface {
	CreatePending(ctx context.Context, u model.User) error
	GetByEmail(ctx context.Context, email string) (model.User, error)
}
