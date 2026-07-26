package matches

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ibuddy/internal/cache"
)

// These tests exercise only cache-side logic - either invalidation, or a
// cache HIT path in Suggestions() - none of which touch the database. A
// nil Repository doubles as an assertion that repo is never dereferenced:
// if it were, these tests would panic instead of failing cleanly.
// Suggestions()'s cache-MISS path (the actual DB query + scoring) is
// covered by the integration test in repository_integration_test.go.

func TestInvalidateForUser_RemovesOnlyThatUsersCache(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c)
	ctx := context.Background()

	keyUser1 := svc.suggestionsCacheKey(ctx, 1)
	keyUser2 := svc.suggestionsCacheKey(ctx, 2)
	seed(t, ctx, c, keyUser1)
	seed(t, ctx, c, keyUser2)

	require.NoError(t, svc.InvalidateForUser(ctx, 1))

	_, ok, err := c.Get(ctx, keyUser1)
	require.NoError(t, err)
	assert.False(t, ok, "expected user 1's cache entry to be gone")

	_, ok, err = c.Get(ctx, keyUser2)
	require.NoError(t, err)
	assert.True(t, ok, "expected user 2's cache entry to be untouched")
}

func TestInvalidateLocalCandidates_BustsEveryCachedSuggestionList(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c)
	ctx := context.Background()

	keyBefore := svc.suggestionsCacheKey(ctx, 1)
	seed(t, ctx, c, keyBefore)

	require.NoError(t, svc.InvalidateLocalCandidates(ctx))

	// The cache key incorporates the locals version, so after bumping it,
	// the same requester now maps to a different (unpopulated) key. The old
	// entry is orphaned rather than deleted, but never looked up again.
	keyAfter := svc.suggestionsCacheKey(ctx, 1)
	assert.NotEqual(t, keyBefore, keyAfter, "expected cache key to change after bumping locals version")

	_, ok, err := c.Get(ctx, keyAfter)
	require.NoError(t, err)
	assert.False(t, ok, "expected the new-version key to be an unpopulated miss")
}

func TestSuggestions_CacheHit_NeverTouchesRepository(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c) // nil repo: touching it would panic, which is the failure signal we want
	ctx := context.Background()

	seeded := []Suggestion{
		{UserID: 1, DisplayName: "A", City: "Austin", Score: 10},
		{UserID: 2, DisplayName: "B", City: "Austin", Score: 5},
		{UserID: 3, DisplayName: "C", City: "Austin", Score: 1},
	}
	raw, err := json.Marshal(seeded)
	require.NoError(t, err)
	require.NoError(t, c.Set(ctx, svc.suggestionsCacheKey(ctx, 42), raw, time.Minute))

	got, err := svc.Suggestions(ctx, 42, 0)

	require.NoError(t, err)
	assert.Equal(t, seeded, got)
}

func TestSuggestions_CacheHit_RespectsTopN(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c)
	ctx := context.Background()

	seeded := []Suggestion{
		{UserID: 1, Score: 10},
		{UserID: 2, Score: 5},
		{UserID: 3, Score: 1},
	}
	raw, err := json.Marshal(seeded)
	require.NoError(t, err)
	require.NoError(t, c.Set(ctx, svc.suggestionsCacheKey(ctx, 42), raw, time.Minute))

	got, err := svc.Suggestions(ctx, 42, 2)

	require.NoError(t, err)
	assert.Equal(t, seeded[:2], got)
}

func seed(t *testing.T, ctx context.Context, c cache.Cache, key string) {
	t.Helper()
	require.NoError(t, c.Set(ctx, key, []byte(`[]`), time.Minute))
}
