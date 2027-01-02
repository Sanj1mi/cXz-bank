package service

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := hashPassword("correct-horse-battery")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password", "correct-horse-battery", true},
		{"wrong password", "wrong-horse-battery", false},
		{"empty password", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := verifyPassword(tt.password, hash)
			if err != nil {
				t.Fatalf("verifyPassword: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPasswordUsesSalt(t *testing.T) {
	hash, err := hashPassword("correct-horse-battery")
	t.Log(hash)
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	hash2, err := hashPassword("correct-horse-battery")
	if err != nil {
		t.Fatalf("hashPassword2: %v", err)
	}

	if hash == hash2 {
		t.Error("same password produced identical hashes: salt is not random")
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	tests := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"no separators", "abc"},
		{"too few parts", "$argon2id$v=19$bad"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := verifyPassword("something-123213", tt.hash)
			if err == nil {
				t.Error("expected error, got nil")
			}
			if got {
				t.Error("malformed hash must not match")
			}
		})
	}
}
