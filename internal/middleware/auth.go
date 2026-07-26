package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"ibuddy/internal/auth"
)

type contextKey string

const claimsContextKey contextKey = "claims"

// RequireAuth validates the bearer JWT on a request and, on success, stores
// its claims on the request context for downstream handlers to read via
// ClaimsFromContext.
func RequireAuth(tokens *auth.TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || tokenString == "" {
				writeUnauthorized(w)
				return
			}

			claims, err := tokens.ParseAccessToken(tokenString)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			next.ServeHTTP(w, r.WithContext(WithClaims(r.Context(), claims)))
		})
	}
}

func ClaimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*auth.Claims)
	return claims, ok
}

// WithClaims returns a context carrying claims, as RequireAuth would after
// successfully validating a token. Exported so handler tests can construct
// an authenticated request context without a real JWT round-trip.
func WithClaims(ctx context.Context, claims *auth.Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
}
