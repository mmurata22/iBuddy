//go:build integration

package profiles

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ibuddy/internal/testutil"
	"ibuddy/internal/users"
)

// Run with: go test -tags=integration ./internal/profiles/...
// Requires Docker.

func createTestUser(t *testing.T, db *sql.DB, email string) int64 {
	t.Helper()
	u, err := users.NewRepository(db).Create(context.Background(), email, "hash", users.RoleTraveler)
	require.NoError(t, err)
	return u.ID
}

func TestRepository_Upsert_CreatesThenUpdates_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)
	ctx := context.Background()
	userID := createTestUser(t, db, "profile1@example.com")

	// First Upsert: no existing profile row - this is the INSERT branch of
	// "INSERT ... ON DUPLICATE KEY UPDATE".
	require.NoError(t, repo.Upsert(ctx, Profile{
		UserID:      userID,
		DisplayName: "Alex",
		Bio:         "Original bio",
		City:        "Austin",
		Languages:   []string{"en", "es"},
		Interests:   []string{"hiking", "food"},
	}))

	got, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, "Alex", got.DisplayName)
	assert.Equal(t, "Austin", got.City)
	assert.ElementsMatch(t, []string{"en", "es"}, got.Languages)
	assert.ElementsMatch(t, []string{"hiking", "food"}, got.Interests)

	// Second Upsert: existing profile row - this exercises the UPDATE
	// branch, plus the delete-and-reinsert of the join tables.
	require.NoError(t, repo.Upsert(ctx, Profile{
		UserID:      userID,
		DisplayName: "Alex Updated",
		Bio:         "New bio",
		City:        "Denver",
		Languages:   []string{"en"},
		Interests:   []string{"skiing"},
	}))

	got, err = repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, "Alex Updated", got.DisplayName)
	assert.Equal(t, "Denver", got.City)
	assert.Equal(t, []string{"en"}, got.Languages)
	assert.Equal(t, []string{"skiing"}, got.Interests)
}

func TestRepository_Upsert_FindOrCreatesSharedLookupRows_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)
	ctx := context.Background()

	user1 := createTestUser(t, db, "profile2@example.com")
	user2 := createTestUser(t, db, "profile3@example.com")

	require.NoError(t, repo.Upsert(ctx, Profile{
		UserID: user1, DisplayName: "User One", Languages: []string{"en"}, Interests: []string{"hiking"},
	}))
	require.NoError(t, repo.Upsert(ctx, Profile{
		UserID: user2, DisplayName: "User Two", Languages: []string{"en"}, Interests: []string{"hiking"},
	}))

	// Both profiles referencing the same language code/interest name should
	// resolve to the same lookup-table rows, not create duplicates - verify
	// there's exactly one "en" language row and one "hiking" interest row.
	var languageCount, interestCount int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM languages WHERE code = ?`, "en").Scan(&languageCount))
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM interests WHERE name = ?`, "hiking").Scan(&interestCount))

	assert.Equal(t, 1, languageCount)
	assert.Equal(t, 1, interestCount)
}

func TestRepository_GetByUserID_NotFound_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)

	_, err := repo.GetByUserID(context.Background(), 999999)

	assert.ErrorIs(t, err, ErrNotFound)
}
