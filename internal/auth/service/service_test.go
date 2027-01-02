package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Sanj1mi/cXz-bank/internal/auth/model"
)

type fakeRepo struct {
	err       error
	called    bool
	saved     model.User
	tokenHash []byte
}

func (f *fakeRepo) CreatePending(_ context.Context, u model.User) error {
	f.called = true
	f.saved = u
	return f.err
}

func TestSignUp(t *testing.T) {
	const (
		email = "user@example.com"
		pass  = "correct-horse-battery"
	)
	errDB := errors.New("db down")

	tests := []struct {
		name     string
		email    string
		password string
		repoErr  error
		wantErr  error
		wantCall bool
	}{
		{"success", email, pass, nil, nil, true},
		{"invalid email", "not-an-email", pass, nil, ErrInvalidEmail, false},
		{"email with name", "Ivan <user@example.com>", pass, nil, ErrInvalidEmail, false},
		{"short password", email, "short", nil, ErrWeakPassword, false},
		{"taken email is hidden", email, pass, model.ErrEmailTaken, nil, true},
		{"db error", email, pass, errDB, errDB, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{err: tt.repoErr}

			err := New(repo, "http://localhost").SignUp(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.called != tt.wantCall {
				t.Errorf("repository called = %v, want %v", repo.called, tt.wantCall)
			}
		})
	}
}

func TestSignUpStoresHashNotPassword(t *testing.T) {
	const pass = "correct-horse-battery"
	repo := &fakeRepo{}

	if err := New(repo, "http://localhost").SignUp(context.Background(), "  user@example.com ", pass); err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	if repo.saved.Email != "user@example.com" {
		t.Errorf("email = %q, want trimmed", repo.saved.Email)
	}
	ok, err := verifyPassword(pass, repo.saved.PasswordHash)
	if err != nil || !ok {
		t.Errorf("stored value is not a hash of the password: ok=%v, err=%v", ok, err)
	}
}

func (f *fakeRepo) SaveEmailToken(_ context.Context, _ string, hash []byte) (string, error) {
	f.tokenHash = hash
	return "user@example.com", f.err
}

func (f *fakeRepo) ActivateByToken(_ context.Context, hash []byte) error {
	f.tokenHash = hash
	return f.err
}
