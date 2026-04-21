// Package rate provides a sliding-window per-key rate limiter used on
// login / OTP endpoints. Production wraps Redis; this sample uses an
// in-process ring buffer so the pattern is analyzable without
// infrastructure.
package rate

import (
	"fmt"
	"sync"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// Limiter is a sliding-window counter per key.
type Limiter struct {
	mu        sync.Mutex
	window    time.Duration
	maxEvents int
	events    map[string][]time.Time
	nowFn     func() time.Time
}

// NewLimiter returns a Limiter permitting `maxEvents` per `window` per
// key. nowFn is injectable for tests; nil → time.Now.
func NewLimiter(window time.Duration, maxEvents int, nowFn func() time.Time) *Limiter {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Limiter{
		window:    window,
		maxEvents: maxEvents,
		events:    make(map[string][]time.Time),
		nowFn:     nowFn,
	}
}

// Check records an event for `key` and returns nil if the rate limit
// isn't exceeded, ErrRateLimited otherwise.
func (l *Limiter) Check(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.nowFn()
	cutoff := now.Add(-l.window)

	// Drop events older than the window.
	buf := l.events[key]
	kept := buf[:0]
	for _, t := range buf {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.events[key] = kept

	if len(kept) >= l.maxEvents {
		return fmt.Errorf("Check(%q): %w (%d events in last %s)", key, errs.ErrRateLimited, len(kept), l.window)
	}
	l.events[key] = append(kept, now)
	return nil
}
