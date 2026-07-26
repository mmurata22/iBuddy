package handlers

import (
	"net/http"

	"ibuddy/internal/middleware"
	"ibuddy/internal/users"
)

// Me is an example protected route: it requires RequireAuth to have already
// populated claims on the request context.
func Me(repo *users.Repository) http.HandlerFunc {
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
