package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ibuddy/internal/auth"
)

func TestRequireAuth_ValidToken(t *testing.T) {
	issuer := auth.NewTokenIssuer("test-secret")
	token, err := issuer.IssueAccessToken(7, "traveler")
	require.NoError(t, err)

	var gotClaims *auth.Claims
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotClaims, _ = ClaimsFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	RequireAuth(issuer)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, gotClaims)
	assert.Equal(t, int64(7), gotClaims.UserID)
	assert.Equal(t, "traveler", gotClaims.Role)
}

func TestRequireAuth_MissingHeader(t *testing.T) {
	issuer := auth.NewTokenIssuer("test-secret")
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()

	RequireAuth(issuer)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.False(t, called)
}

func TestRequireAuth_MalformedToken(t *testing.T) {
	issuer := auth.NewTokenIssuer("test-secret")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer garbage")
	rec := httptest.NewRecorder()

	RequireAuth(issuer)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireAuth_WrongSecret(t *testing.T) {
	issuerA := auth.NewTokenIssuer("secret-a")
	issuerB := auth.NewTokenIssuer("secret-b")
	token, err := issuerA.IssueAccessToken(1, "local")
	require.NoError(t, err)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	RequireAuth(issuerB)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestWithClaims_ClaimsFromContext_RoundTrip(t *testing.T) {
	claims := &auth.Claims{UserID: 42, Role: "local"}

	ctx := WithClaims(context.Background(), claims)
	got, ok := ClaimsFromContext(ctx)

	assert.True(t, ok)
	assert.Equal(t, claims, got)
}

func TestClaimsFromContext_Missing(t *testing.T) {
	_, ok := ClaimsFromContext(context.Background())

	assert.False(t, ok)
}
