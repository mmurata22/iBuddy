package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenIssuer_IssueAndParse_RoundTrip(t *testing.T) {
	issuer := NewTokenIssuer("test-secret")

	token, err := issuer.IssueAccessToken(42, "traveler")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := issuer.ParseAccessToken(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), claims.UserID)
	assert.Equal(t, "traveler", claims.Role)
}

func TestTokenIssuer_ParseAccessToken_WrongSecret(t *testing.T) {
	issuer := NewTokenIssuer("secret-a")
	token, err := issuer.IssueAccessToken(1, "local")
	require.NoError(t, err)

	other := NewTokenIssuer("secret-b")
	_, err = other.ParseAccessToken(token)

	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestTokenIssuer_ParseAccessToken_Expired(t *testing.T) {
	issuer := NewTokenIssuer("test-secret")

	claims := Claims{
		UserID: 1,
		Role:   "traveler",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret"))
	require.NoError(t, err)

	_, err = issuer.ParseAccessToken(signed)

	assert.ErrorIs(t, err, ErrInvalidToken)
}

// A token signed with alg "none" must never be accepted, even though it
// technically "parses" - otherwise an attacker could forge a token by
// swapping the alg header and stripping the signature.
func TestTokenIssuer_ParseAccessToken_RejectsNoneAlg(t *testing.T) {
	issuer := NewTokenIssuer("test-secret")

	claims := Claims{UserID: 1, Role: "traveler"}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	_, err = issuer.ParseAccessToken(signed)

	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestTokenIssuer_ParseAccessToken_Garbage(t *testing.T) {
	issuer := NewTokenIssuer("test-secret")

	_, err := issuer.ParseAccessToken("not-a-jwt")

	assert.ErrorIs(t, err, ErrInvalidToken)
}
