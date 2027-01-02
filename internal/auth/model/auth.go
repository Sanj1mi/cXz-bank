// Package model - decribe model's for repo n' http layers
package model

import (
	"errors"
	"time"
	"uuid"
)

type (
	UserStatus string
	KYCStatus  string
)

const (
	UserStatusPending UserStatus = "pending_email"
	UserStatusActive  UserStatus = "active"
	UserStatusBlocked UserStatus = "blocked"

	KYCNotStarted KYCStatus = "not_started"
	KYCPending    KYCStatus = "pending"
	KYCApproved   KYCStatus = "approved"
	KYCRejected   KYCStatus = "rejected"
)

var (
	ErrEmailTaken   = errors.New("email already taken")
	ErrUserNotFound = errors.New("user not found")
	ErrNotPending   = errors.New("user is not pending verifictaion")
	ErrInvalidToken = errors.New("email token is invalid")
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Status       UserStatus
	KYCStatus    KYCStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
