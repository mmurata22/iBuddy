// Package ratelimit implements a sliding-window rate limiter behind a small
// interface, so callers (and tests) aren't coupled to Redis directly.
package ratelimit

import "context"

// Limiter enforces a sliding-window limit per key.
type Limiter interface {
	// Allow reports whether an attempt under key is permitted right now. If
	// true, the attempt is recorded and counts toward the window.
	Allow(ctx context.Context, key string) (bool, error)
}
