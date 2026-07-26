package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"

	"ibuddy/internal/auth"
	"ibuddy/internal/users"
)

// authService is the slice of *auth.Service that the signup/login handlers
// need.
type authService interface {
	Signup(ctx context.Context, in auth.SignupInput) (*auth.Result, error)
	Login(ctx context.Context, email, password string) (*auth.Result, error)
}

type signupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	AccessToken string       `json:"access_token"`
	ExpiresIn   int          `json:"expires_in"`
	User        userResponse `json:"user"`
}

type userResponse struct {
	ID                 int64  `json:"id"`
	Email              string `json:"email"`
	Role               string `json:"role"`
	VerificationStatus string `json:"verification_status"`
}

func Signup(svc authService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req signupRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if _, err := mail.ParseAddress(req.Email); err != nil {
			writeError(w, http.StatusBadRequest, "invalid email address")
			return
		}
		if len(req.Password) < 8 {
			writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
			return
		}

		role := users.Role(req.Role)
		if role != users.RoleTraveler && role != users.RoleLocal {
			writeError(w, http.StatusBadRequest, "role must be 'traveler' or 'local'")
			return
		}

		result, err := svc.Signup(r.Context(), auth.SignupInput{
			Email:    req.Email,
			Password: req.Password,
			Role:     role,
		})
		if err != nil {
			if errors.Is(err, users.ErrEmailTaken) {
				writeError(w, http.StatusConflict, "email already registered")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not create account")
			return
		}

		writeJSON(w, http.StatusCreated, toAuthResponse(result))
	}
}

func Login(svc authService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		result, err := svc.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			if errors.Is(err, auth.ErrInvalidCredentials) {
				writeError(w, http.StatusUnauthorized, "invalid email or password")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not log in")
			return
		}

		writeJSON(w, http.StatusOK, toAuthResponse(result))
	}
}

func toAuthResponse(result *auth.Result) authResponse {
	return authResponse{
		AccessToken: result.AccessToken,
		ExpiresIn:   int(auth.AccessTokenTTL.Seconds()),
		User:        toUserResponse(result.User),
	}
}

func toUserResponse(u *users.User) userResponse {
	return userResponse{
		ID:                 u.ID,
		Email:              u.Email,
		Role:               string(u.Role),
		VerificationStatus: string(u.VerificationStatus),
	}
}
