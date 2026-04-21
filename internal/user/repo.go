package user

import (
	"context"
	"fmt"
	"sync"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// Repo is the persistence seam. Production uses PostgresRepo; tests
// use MockRepo (internal/user/mock_repo.go).
type Repo interface {
	ByID(ctx context.Context, id string) (User, error)
	ByEmail(ctx context.Context, email string) (User, error)
	Create(ctx context.Context, u User) error
}

// inMemoryRepo is the default in-process implementation. It's used both
// as a dev-friendly fallback and as the baseline concurrency model
// (sync.RWMutex over a map) the tests rely on.
type inMemoryRepo struct {
	mu    sync.RWMutex
	byID  map[string]User
	byEml map[string]string // email → id
}

// NewInMemoryRepo constructs an empty in-memory repository.
func NewInMemoryRepo() Repo {
	return &inMemoryRepo{
		byID:  make(map[string]User),
		byEml: make(map[string]string),
	}
}

// ByID implements Repo.ByID.
func (r *inMemoryRepo) ByID(_ context.Context, id string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byID[id]
	if !ok {
		return User{}, fmt.Errorf("ByID(%q): %w", id, errs.ErrNotFound)
	}
	return u, nil
}

// ByEmail implements Repo.ByEmail.
func (r *inMemoryRepo) ByEmail(_ context.Context, email string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byEml[email]
	if !ok {
		return User{}, fmt.Errorf("ByEmail(%q): %w", email, errs.ErrNotFound)
	}
	u := r.byID[id]
	return u, nil
}

// Create implements Repo.Create. Returns ErrConflict when the email
// is already taken.
func (r *inMemoryRepo) Create(_ context.Context, u User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEml[u.Email]; exists {
		return fmt.Errorf("Create(%q): %w", u.Email, errs.ErrConflict)
	}
	r.byID[u.ID] = u
	r.byEml[u.Email] = u.ID
	return nil
}
