package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemory_AllowsUpToLimitThenDenies(t *testing.T) {
	limiter := NewInMemory(3, time.Hour)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		allowed, err := limiter.Allow(ctx, "1.2.3.4")
		require.NoError(t, err)
		assert.Truef(t, allowed, "attempt %d: expected allowed", i+1)
	}

	allowed, err := limiter.Allow(ctx, "1.2.3.4")
	require.NoError(t, err)
	assert.False(t, allowed, "4th attempt should have been denied")
}

func TestInMemory_TracksKeysIndependently(t *testing.T) {
	limiter := NewInMemory(1, time.Hour)
	ctx := context.Background()

	allowed, err := limiter.Allow(ctx, "1.1.1.1")
	require.NoError(t, err)
	assert.True(t, allowed, "expected first IP's first attempt to be allowed")

	allowed, err = limiter.Allow(ctx, "1.1.1.1")
	require.NoError(t, err)
	assert.False(t, allowed, "expected first IP's second attempt to be denied")

	allowed, err = limiter.Allow(ctx, "2.2.2.2")
	require.NoError(t, err)
	assert.True(t, allowed, "expected second IP's first attempt to be allowed, independent of first IP")
}

func TestInMemory_WindowSlidesOpenOverTime(t *testing.T) {
	limiter := NewInMemory(1, 50*time.Millisecond)
	ctx := context.Background()

	allowed, err := limiter.Allow(ctx, "1.2.3.4")
	require.NoError(t, err)
	assert.True(t, allowed, "expected first attempt to be allowed")

	allowed, err = limiter.Allow(ctx, "1.2.3.4")
	require.NoError(t, err)
	assert.False(t, allowed, "expected second attempt inside the window to be denied")

	time.Sleep(60 * time.Millisecond)

	allowed, err = limiter.Allow(ctx, "1.2.3.4")
	require.NoError(t, err)
	assert.True(t, allowed, "expected attempt after window elapsed to be allowed again")
}
