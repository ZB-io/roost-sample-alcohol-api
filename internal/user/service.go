package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/auth"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/compliance"
	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// Service orchestrates signup / age verification. It owns the
// compliance.AgeGate wiring — handlers must NOT call the gate directly,
// so that any future regulatory change is visible in one place.
type Service struct {
	repo Repo
	gate *compliance.AgeGate
}

// NewService constructs a Service.
func NewService(repo Repo, gate *compliance.AgeGate) *Service {
	return &Service{repo: repo, gate: gate}
}

// Signup creates a new user after applying the full compliance + hygiene
// checks. Returns the created user's ID.
func (s *Service) Signup(ctx context.Context, req SignupRequest) (string, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" {
		return "", fmt.Errorf("Signup: email missing: %w", errs.ErrConflict)
	}
	if req.State == "" {
		return "", fmt.Errorf("Signup: state missing: %w", errs.ErrConflict)
	}
	// Age gate applies the regulatory floor (21+).
	if err := s.gate.Check(req.DOB); err != nil {
		return "", fmt.Errorf("Signup: %w", err)
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return "", fmt.Errorf("Signup: %w", err)
	}
	id := newUserID()
	u := User{
		ID:           id,
		Email:        req.Email,
		PasswordHash: hash,
		DOB:          req.DOB,
		State:        req.State,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return "", fmt.Errorf("Signup: %w", err)
	}
	return id, nil
}

// VerifyAge re-checks the user against the current regulatory floor.
// Called at order time — per regulation, users near their 21st
// birthday must be rechecked per order.
func (s *Service) VerifyAge(ctx context.Context, userID string) error {
	u, err := s.repo.ByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("VerifyAge: %w", err)
	}
	return s.gate.Check(u.DOB)
}

// newUserID returns a random user id. Uses crypto/rand — we don't want
// guessable IDs on a regulated service.
func newUserID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "usr_" + hex.EncodeToString(b)
}
