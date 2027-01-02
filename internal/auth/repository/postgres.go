// Package repository - db level
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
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

const selectUserByEmail = `
	SELECT id, email, password_hash, status, kyc_status, created_at, updated_at
	FROM users
	WHERE email = $1`
const topicUserRegistered = "user.registered"

const insertEmailToken = `
	WITH u AS (
		SELECT id, email FROM users
		WHERE id = $2 AND status = 'pending_email'
	), t AS (
		INSERT INTO email_tokens (token_hash, user_id, expires_at)
		SELECT $1, id, now() + interval '30 minutes' FROM u
	)
	SELECT email FROM u`

const useEmailToken = `
	WITH t AS (
		UPDATE email_tokens SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING user_id)
	UPDATE users SET status = 'active', updated_at = now()
	FROM t WHERE users.id = t.user_id AND users.status = 'pending_email'`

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

// GetByEmail returns model.ErrUserNotFound if there is no such user
func (r *Postgres) GetByEmail(ctx context.Context, email string) (model.User, error) {
	var u model.User
	err := r.db.QueryRow(ctx, selectUserByEmail, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.KYCStatus,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select user by email: %w", err)
	}
	return u, nil
}

func (r *Postgres) SaveEmailToken(ctx context.Context, userID string, hash []byte) (string, error) {
	var email string
	err := r.db.QueryRow(ctx, insertEmailToken, hash, userID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", model.ErrNotPending
	}
	if err != nil {
		return "", fmt.Errorf("insert email token: %w", err)
	}
	return email, nil
}

func (r *Postgres) ActivateByToken(ctx context.Context, hash []byte) error {
	tag, err := r.db.Exec(ctx, useEmailToken, hash)
	if err != nil {
		return fmt.Errorf("activate user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.ErrInvalidToken
	}
	return nil
}
