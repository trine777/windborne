package app

import (
	"sync"
	"time"
)

// Lockout is the SECURITY_DESIGN S6 in-memory login_lockouts table:
// per-identifier consecutive failures, threshold -> lock for the
// configured duration. Never persisted; expiry is lazy (TTL).
type Lockout struct {
	mu        sync.Mutex
	threshold int
	duration  time.Duration
	entries   map[string]*lockoutEntry
	now       func() time.Time
}

type lockoutEntry struct {
	failures    int
	lockedUntil time.Time
}

func NewLockout(threshold int, duration time.Duration, now func() time.Time) *Lockout {
	if threshold <= 0 {
		threshold = 5
	}
	if duration <= 0 {
		duration = 15 * time.Minute
	}
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Lockout{
		threshold: threshold,
		duration:  duration,
		entries:   map[string]*lockoutEntry{},
		now:       now,
	}
}

// Locked reports whether the identifier is currently locked out.
func (l *Lockout) Locked(identifier string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[identifier]
	if !ok {
		return false
	}
	if e.lockedUntil.IsZero() {
		return false
	}
	if l.now().Before(e.lockedUntil) {
		return true
	}
	// TTL expired: reset the entry.
	delete(l.entries, identifier)
	return false
}

// Fail records one failed attempt; returns true when this attempt
// triggers a new lockout.
func (l *Lockout) Fail(identifier string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweepLocked()
	e, ok := l.entries[identifier]
	if !ok {
		e = &lockoutEntry{}
		l.entries[identifier] = e
	}
	if !e.lockedUntil.IsZero() && l.now().Before(e.lockedUntil) {
		return false
	}
	e.failures++
	if e.failures >= l.threshold {
		e.lockedUntil = l.now().Add(l.duration)
		e.failures = 0
		return true
	}
	return false
}

// Reset clears the failure streak after a successful login.
func (l *Lockout) Reset(identifier string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, identifier)
}

// sweepLocked drops stale entries so the table stays bounded.
func (l *Lockout) sweepLocked() {
	if len(l.entries) < 4096 {
		return
	}
	now := l.now()
	for id, e := range l.entries {
		if !e.lockedUntil.IsZero() && now.After(e.lockedUntil) {
			delete(l.entries, id)
		}
	}
}
