package matches

import (
	"context"
	"testing"
	"time"

	"ibuddy/internal/cache"
)

// These tests exercise only the cache-invalidation logic, which touches no
// database - so a nil Repository and the in-memory Cache fake are enough.
// Suggestions() itself needs a real DB via Repository and isn't covered
// here.

func TestInvalidateForUser_RemovesOnlyThatUsersCache(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c)
	ctx := context.Background()

	keyUser1 := svc.suggestionsCacheKey(ctx, 1)
	keyUser2 := svc.suggestionsCacheKey(ctx, 2)
	seed(t, ctx, c, keyUser1)
	seed(t, ctx, c, keyUser2)

	if err := svc.InvalidateForUser(ctx, 1); err != nil {
		t.Fatalf("InvalidateForUser: %v", err)
	}

	if _, ok, _ := c.Get(ctx, keyUser1); ok {
		t.Error("expected user 1's cache entry to be gone")
	}
	if _, ok, _ := c.Get(ctx, keyUser2); !ok {
		t.Error("expected user 2's cache entry to be untouched")
	}
}

func TestInvalidateLocalCandidates_BustsEveryCachedSuggestionList(t *testing.T) {
	c := cache.NewInMemory()
	svc := NewService(nil, c)
	ctx := context.Background()

	keyBefore := svc.suggestionsCacheKey(ctx, 1)
	seed(t, ctx, c, keyBefore)

	if err := svc.InvalidateLocalCandidates(ctx); err != nil {
		t.Fatalf("InvalidateLocalCandidates: %v", err)
	}

	// The cache key incorporates the locals version, so after bumping it,
	// the same requester now maps to a different (unpopulated) key. The old
	// entry is orphaned rather than deleted, but never looked up again.
	keyAfter := svc.suggestionsCacheKey(ctx, 1)
	if keyAfter == keyBefore {
		t.Fatal("expected cache key to change after bumping locals version")
	}
	if _, ok, _ := c.Get(ctx, keyAfter); ok {
		t.Error("expected the new-version key to be an unpopulated miss")
	}
}

func seed(t *testing.T, ctx context.Context, c cache.Cache, key string) {
	t.Helper()
	if err := c.Set(ctx, key, []byte(`[]`), time.Minute); err != nil {
		t.Fatalf("seed cache key %q: %v", key, err)
	}
}
