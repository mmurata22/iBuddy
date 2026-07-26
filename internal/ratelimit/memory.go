package ratelimit

import (
	"context"
	"sync"
	"time"
)

// InMemory is a Limiter implementation backed by per-key timestamp slices -
// a drop-in replacement for RedisLimiter in tests.
type InMemory struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
}

func NewInMemory(limit int, window time.Duration) *InMemory {
	return &InMemory{limit: limit, window: window, hits: make(map[string][]time.Time)}
}

func (l *InMemory) Allow(ctx context.Context, key string) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)

	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}

	if len(kept) >= l.limit {
		l.hits[key] = kept
		return false, nil
	}

	l.hits[key] = append(kept, now)
	return true, nil
}
