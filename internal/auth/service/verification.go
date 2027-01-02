package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// VerificationLink creates a one-time token and returns the user's email
// together with the link to send there.
func (s *Service) VerificationLink(ctx context.Context, userID string) (email, link string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))

	email, err = s.users.SaveEmailToken(ctx, userID, hash[:])
	if err != nil {
		return "", "", fmt.Errorf("save email token: %w", err)
	}
	return email, s.publicURL + "/verify-email?token=" + token, nil
}
