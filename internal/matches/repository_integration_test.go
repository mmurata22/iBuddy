//go:build integration

package matches

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ibuddy/internal/cache"
	"ibuddy/internal/profiles"
	"ibuddy/internal/testutil"
	"ibuddy/internal/users"
)

// Run with: go test -tags=integration ./internal/matches/...
// Requires Docker.

func seedUser(t *testing.T, db *sql.DB, email string, role users.Role, city string, languages, interests []string) int64 {
	t.Helper()
	ctx := context.Background()

	u, err := users.NewRepository(db).Create(ctx, email, "hash", role)
	require.NoError(t, err)

	require.NoError(t, profiles.NewRepository(db).Upsert(ctx, profiles.Profile{
		UserID:      u.ID,
		DisplayName: email,
		City:        city,
		Languages:   languages,
		Interests:   interests,
	}))

	return u.ID
}

func TestSuggestions_EndToEnd_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	ctx := context.Background()

	travelerID := seedUser(t, db, "traveler@example.com", users.RoleTraveler, "Austin", []string{"en"}, []string{"hiking"})
	closeMatchID := seedUser(t, db, "close-match@example.com", users.RoleLocal, "Austin", []string{"en"}, []string{"hiking"})
	seedUser(t, db, "partial-match@example.com", users.RoleLocal, "Austin", []string{"fr"}, []string{"food"})
	seedUser(t, db, "no-match@example.com", users.RoleLocal, "Denver", []string{"fr"}, []string{"food"})

	svc := NewService(NewRepository(db), cache.NewInMemory())

	got, err := svc.Suggestions(ctx, travelerID, 0)
	require.NoError(t, err)
	require.Len(t, got, 3)

	// closeMatch shares city + language + interest, so it should rank first,
	// with the exact score the real DB data + real SQL joins produce.
	assert.Equal(t, closeMatchID, got[0].UserID)
	assert.Equal(t, 5.0+3.0+2.0, got[0].Score) // same city + shared language + shared interest

	// A second call should be a cache hit: add a new local to the DB out
	// from under it and confirm the cached result doesn't pick it up.
	seedUser(t, db, "added-after-cache@example.com", users.RoleLocal, "Austin", []string{"en"}, []string{"hiking"})

	cached, err := svc.Suggestions(ctx, travelerID, 0)
	require.NoError(t, err)
	assert.Len(t, cached, 3, "expected the cached result, not a fresh recompute that would include the new local")

	// Invalidating should force a fresh computation that does see the new local.
	require.NoError(t, svc.InvalidateForUser(ctx, travelerID))

	fresh, err := svc.Suggestions(ctx, travelerID, 0)
	require.NoError(t, err)
	assert.Len(t, fresh, 4, "after invalidation, the newly added local should be included")
}

func TestGetProfileAttributes_NoProfile_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	ctx := context.Background()

	u, err := users.NewRepository(db).Create(ctx, "noprofile@example.com", "hash", users.RoleTraveler)
	require.NoError(t, err)

	attrs, err := NewRepository(db).GetProfileAttributes(ctx, u.ID)

	require.NoError(t, err, "a user with no profile yet should degrade gracefully, not error")
	assert.Empty(t, attrs.City)
	assert.Empty(t, attrs.LanguageIDs)
	assert.Empty(t, attrs.InterestIDs)
}

func TestListCandidateLocals_ExcludesRequesterAndTravelers_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	ctx := context.Background()

	localID := seedUser(t, db, "local@example.com", users.RoleLocal, "Austin", nil, nil)
	seedUser(t, db, "traveler@example.com", users.RoleTraveler, "Austin", nil, nil)

	candidates, err := NewRepository(db).ListCandidateLocals(ctx, localID)

	require.NoError(t, err)
	assert.Empty(t, candidates, "the only local is the requester itself, and travelers aren't candidates")
}
