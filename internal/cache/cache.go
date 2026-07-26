// Package cache defines a minimal byte-oriented cache abstraction so
// callers aren't coupled to Redis directly - tests can swap in the
// in-memory implementation instead of talking to a real Redis instance.
package cache

import (
	"context"
	"time"
)

type Cache interface {
	// Get returns the cached value and true, or false if the key is
	// missing or expired.
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
