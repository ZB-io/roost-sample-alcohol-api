package auth

import (
	"sync"
	"time"
)

// SessionStore keeps track of active sessions for revocation. Reads
// dominate (every authenticated request checks revocation), so we use
// RWMutex.
//
// Intentionally not using sync.Map — we want explicit lock semantics
// in this sample code to exercise concurrent-read scenarios in tests.
type SessionStore struct {
	mu       sync.RWMutex
	active   map[string]sessionEntry
	revoked  map[string]time.Time
	nowFn    func() time.Time
}

type sessionEntry struct {
	userID    string
	issuedAt  time.Time
	expiresAt time.Time
}

// NewSessionStore constructs a session store. `nowFn` is injectable for
// deterministic tests; nil uses time.Now.
func NewSessionStore(nowFn func() time.Time) *SessionStore {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &SessionStore{
		active:  make(map[string]sessionEntry),
		revoked: make(map[string]time.Time),
		nowFn:   nowFn,
	}
}

// Track records a new session. Called on successful login.
func (s *SessionStore) Track(tokenID, userID string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.nowFn()
	s.active[tokenID] = sessionEntry{
		userID:    userID,
		issuedAt:  now,
		expiresAt: now.Add(ttl),
	}
}

// IsValid returns true if the token is active and not revoked.
func (s *SessionStore) IsValid(tokenID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, revoked := s.revoked[tokenID]; revoked {
		return false
	}
	entry, ok := s.active[tokenID]
	if !ok {
		return false
	}
	return s.nowFn().Before(entry.expiresAt)
}

// Revoke marks a token as logged-out. Idempotent.
func (s *SessionStore) Revoke(tokenID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked[tokenID] = s.nowFn()
	delete(s.active, tokenID)
}

// Sweep removes expired entries. Safe to call periodically from a
// dedicated goroutine in cmd/api.
func (s *SessionStore) Sweep() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.nowFn()
	removed := 0
	for id, entry := range s.active {
		if !now.Before(entry.expiresAt) {
			delete(s.active, id)
			removed++
		}
	}
	// Revoked entries older than 7 days are also dropped.
	horizon := now.Add(-7 * 24 * time.Hour)
	for id, t := range s.revoked {
		if t.Before(horizon) {
			delete(s.revoked, id)
			removed++
		}
	}
	return removed
}

// Len returns the current active session count.
func (s *SessionStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.active)
}
