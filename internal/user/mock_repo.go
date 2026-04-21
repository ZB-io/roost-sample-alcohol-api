package user

import (
	"context"
)

// MockRepo is a hand-written test double for Repo. Per CLAUDE.md we do
// NOT use gomock/mockery — hand-writing keeps dependencies minimal and
// the surface stable.
type MockRepo struct {
	ByIDFunc    func(ctx context.Context, id string) (User, error)
	ByEmailFunc func(ctx context.Context, email string) (User, error)
	CreateFunc  func(ctx context.Context, u User) error

	ByIDCalls    []string
	ByEmailCalls []string
	CreateCalls  []User
}

// Reset clears recorded calls. Useful between sub-tests.
func (m *MockRepo) Reset() {
	m.ByIDCalls = nil
	m.ByEmailCalls = nil
	m.CreateCalls = nil
}

func (m *MockRepo) ByID(ctx context.Context, id string) (User, error) {
	m.ByIDCalls = append(m.ByIDCalls, id)
	if m.ByIDFunc != nil {
		return m.ByIDFunc(ctx, id)
	}
	return User{}, nil
}

func (m *MockRepo) ByEmail(ctx context.Context, email string) (User, error) {
	m.ByEmailCalls = append(m.ByEmailCalls, email)
	if m.ByEmailFunc != nil {
		return m.ByEmailFunc(ctx, email)
	}
	return User{}, nil
}

func (m *MockRepo) Create(ctx context.Context, u User) error {
	m.CreateCalls = append(m.CreateCalls, u)
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, u)
	}
	return nil
}
