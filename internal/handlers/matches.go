package handlers

import (
	"context"
	"net/http"
	"strconv"

	"ibuddy/internal/matches"
	"ibuddy/internal/middleware"
)

type suggestionResponse struct {
	UserID      int64   `json:"user_id"`
	DisplayName string  `json:"display_name"`
	City        string  `json:"city"`
	Score       float64 `json:"score"`
}

const defaultSuggestionLimit = 10

// suggestionService is the slice of *matches.Service that this handler
// needs - notably, it never sees the Redis cache directly, since that's an
// implementation detail behind Suggestions.
type suggestionService interface {
	Suggestions(ctx context.Context, requesterID int64, topN int) ([]matches.Suggestion, error)
}

func MatchSuggestions(svc suggestionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.ClaimsFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		topN := defaultSuggestionLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				topN = n
			}
		}

		suggestions, err := svc.Suggestions(r.Context(), claims.UserID, topN)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not compute suggestions")
			return
		}

		resp := make([]suggestionResponse, len(suggestions))
		for i, s := range suggestions {
			resp[i] = suggestionResponse{UserID: s.UserID, DisplayName: s.DisplayName, City: s.City, Score: s.Score}
		}

		writeJSON(w, http.StatusOK, resp)
	}
}
