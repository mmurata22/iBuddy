package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"ibuddy/internal/middleware"
	"ibuddy/internal/profiles"
	"ibuddy/internal/users"
)

// profileUpdater is the slice of *profiles.Service that this handler needs.
type profileUpdater interface {
	UpdateMyProfile(ctx context.Context, in profiles.UpdateInput) (*profiles.Profile, error)
}

type updateProfileRequest struct {
	DisplayName string   `json:"display_name"`
	Bio         string   `json:"bio"`
	City        string   `json:"city"`
	Languages   []string `json:"languages"`
	Interests   []string `json:"interests"`
}

type profileResponse struct {
	UserID      int64    `json:"user_id"`
	DisplayName string   `json:"display_name"`
	Bio         string   `json:"bio"`
	City        string   `json:"city"`
	Languages   []string `json:"languages"`
	Interests   []string `json:"interests"`
}

func UpdateMyProfile(svc profileUpdater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.ClaimsFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		var req updateProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		p, err := svc.UpdateMyProfile(r.Context(), profiles.UpdateInput{
			UserID:      claims.UserID,
			Role:        users.Role(claims.Role),
			DisplayName: req.DisplayName,
			Bio:         req.Bio,
			City:        req.City,
			Languages:   req.Languages,
			Interests:   req.Interests,
		})
		if err != nil {
			if errors.Is(err, profiles.ErrInvalidDisplayName) {
				writeError(w, http.StatusBadRequest, "display_name is required")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not update profile")
			return
		}

		writeJSON(w, http.StatusOK, toProfileResponse(p))
	}
}

func toProfileResponse(p *profiles.Profile) profileResponse {
	return profileResponse{
		UserID:      p.UserID,
		DisplayName: p.DisplayName,
		Bio:         p.Bio,
		City:        p.City,
		Languages:   p.Languages,
		Interests:   p.Interests,
	}
}
