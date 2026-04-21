package auth

import (
	"fmt"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
	"golang.org/x/crypto/bcrypt"
)

// bcrypt cost. 14 is the production floor; unit tests may monkeypatch
// downward but CI enforces 14.
const Cost = 14

// MaxPasswordBytes is the hard boundary at which bcrypt silently
// truncates the input. We reject beyond this bound explicitly so a
// caller can't accidentally rely on truncation behavior.
const MaxPasswordBytes = 72

// HashPassword returns a bcrypt hash of the given password.
//
// Passwords longer than 72 bytes are REJECTED with ErrPasswordTooLong —
// bcrypt would otherwise silently truncate them, which is a known
// cryptographic footgun. The signup handler is expected to reject long
// inputs upstream; this function enforces the invariant defensively.
func HashPassword(password string) (string, error) {
	if len(password) > MaxPasswordBytes {
		return "", fmt.Errorf("HashPassword: %w (got %d)", errs.ErrPasswordTooLong, len(password))
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), Cost)
	if err != nil {
		return "", fmt.Errorf("HashPassword: bcrypt failed: %w", err)
	}
	return string(h), nil
}

// VerifyPassword returns nil when password matches the hash, or an
// error otherwise. Callers should NOT distinguish "wrong password"
// from "user not found" in response messages (timing side-channel).
func VerifyPassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return fmt.Errorf("VerifyPassword: %w", err)
	}
	return nil
}
