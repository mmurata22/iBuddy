package handlers

import (
	"context"
	"net/http"

	"ibuddy/internal/middleware"
	"ibuddy/internal/users"
)

// userGetter is the slice of *users.Repository that Me needs.
type userGetter interface {
	GetByID(ctx context.Context, id int64) (*users.User, error)
}

// Me is an example protected route: it requires RequireAuth to have already
// populated claims on the request context.
func Me(repo userGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.ClaimsFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		u, err := repo.GetByID(r.Context(), claims.UserID)
		if err != nil {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}

		writeJSON(w, http.StatusOK, toUserResponse(u))
	}
}
