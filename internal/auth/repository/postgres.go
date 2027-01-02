// Package repository - db level
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const insertUser = `
	INSERT INTO users (email, password_hash)
	VALUES ($1, $2)
	RETURNING id`

const insertOutbox = `
	INSERT INTO outbox (topic, payload)
	VALUES ($1, jsonb_build_object('user_id', $2::uuid))`

const topicUserRegistered = "user.registered"

type Postgres struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Postgres {
	return &Postgres{
		db: db,
	}
}

func (r *Postgres) CreatePending(ctx context.Context, u model.User) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var userID string
	err = tx.QueryRow(ctx, insertUser, u.Email, u.PasswordHash).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return model.ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}

	if _, err := tx.Exec(ctx, insertOutbox, topicUserRegistered, userID); err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
