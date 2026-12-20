package ratelimiter

import (
	"context"
	"time"
)

type entry struct {
	count     int
	expiresAt time.Time
}

// Limiter enforces a fixed-window request quota per key.
type Limiter struct {
	limit  int
	window time.Duration
	items  map[string]*entry
}

// NewLimiter creates a Limiter and starts a periodic cleanup loop.
func NewLimiter(ctx context.Context, limit int, window time.Duration) *Limiter {
	l := &Limiter{
		limit:  limit,
		window: window,
		items:  make(map[string]*entry),
	}

	// BUG 1: ignores ctx cancellation and Close() -> goroutine leak.
	// BUG 2: accesses l.items without synchronization -> data race.
	go func() {
		ticker := time.NewTicker(window)
		for range ticker.C {
			now := time.Now()
			for k, v := range l.items {
				if now.After(v.expiresAt) {
					delete(l.items, k)
				}
			}
		}
	}()

	return l
}

// Allow reports whether a request for key is allowed within the current window.
func (l *Limiter) Allow(key string) bool {
	now := time.Now()
	e, ok := l.items[key]
	if !ok || now.After(e.expiresAt) {
		l.items[key] = &entry{
			count:     1,
			expiresAt: now.Add(l.window),
		}
		return true
	}
	if e.count >= l.limit {
		return false
	}
	e.count++
	return true
}

// Close stops background cleanup and releases resources. Safe to call multiple times.
func (l *Limiter) Close() {
	// BUG: does nothing.
}
