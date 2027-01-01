// Package model - decribe model's for repo n' http layers
package model

import (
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

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Status       UserStatus
	KYCStatus    KYCStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
