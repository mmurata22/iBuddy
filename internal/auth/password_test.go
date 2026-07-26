package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword_VerifyPassword_RoundTrip(t *testing.T) {
	hash, err := HashPassword("correcthorse")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "correcthorse", hash)

	assert.NoError(t, VerifyPassword(hash, "correcthorse"))
	assert.Error(t, VerifyPassword(hash, "wrongpassword"))
}

func TestHashPassword_SaltsIndependently(t *testing.T) {
	hash1, err := HashPassword("correcthorse")
	require.NoError(t, err)
	hash2, err := HashPassword("correcthorse")
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2, "bcrypt should salt each hash independently")
	assert.NoError(t, VerifyPassword(hash1, "correcthorse"))
	assert.NoError(t, VerifyPassword(hash2, "correcthorse"))
}
