//go:build integration

package users

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ibuddy/internal/testutil"
)

// Run with: go test -tags=integration ./internal/users/...
// Requires Docker.

func TestRepository_CreateAndGetByEmail_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, "integration@example.com", "hashed-password", RoleTraveler)
	require.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "integration@example.com", created.Email)
	assert.Equal(t, RoleTraveler, created.Role)
	assert.Equal(t, VerificationUnverified, created.VerificationStatus, "DB default should apply when not specified")
	assert.False(t, created.CreatedAt.IsZero())

	fetched, err := repo.GetByEmail(ctx, "integration@example.com")
	require.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, created.Email, fetched.Email)
}

func TestRepository_Create_DuplicateEmail_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)
	ctx := context.Background()

	_, err := repo.Create(ctx, "dupe@example.com", "hash1", RoleLocal)
	require.NoError(t, err)

	// This is exactly the case mocks can't validate: it depends on the real
	// unique-key constraint firing and the driver mapping it to MySQL error
	// 1062, which Repository.Create translates into ErrEmailTaken.
	_, err = repo.Create(ctx, "dupe@example.com", "hash2", RoleLocal)
	assert.ErrorIs(t, err, ErrEmailTaken)
}

func TestRepository_GetByEmail_NotFound_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)

	_, err := repo.GetByEmail(context.Background(), "doesnotexist@example.com")

	assert.ErrorIs(t, err, ErrNotFound)
}

func TestRepository_GetByID_Integration(t *testing.T) {
	db := testutil.NewMySQLContainer(t)
	repo := NewRepository(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, "byid@example.com", "hash", RoleLocal)
	require.NoError(t, err)

	fetched, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.Email, fetched.Email)

	_, err = repo.GetByID(ctx, 999999)
	assert.ErrorIs(t, err, ErrNotFound)
}
