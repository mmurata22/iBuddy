package server

import (
	"database/sql"
	"net/http"

	"ibuddy/internal/auth"
	"ibuddy/internal/handlers"
	"ibuddy/internal/middleware"
	"ibuddy/internal/users"
)

// New builds the HTTP handler for the iBuddy API, wiring routes to their
// handlers. Dependencies are passed in explicitly rather than referenced as
// package-level globals.
func New(db *sql.DB, authService *auth.Service, tokens *auth.TokenIssuer, usersRepo *users.Repository) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /readyz", handlers.Readyz(db))

	mux.HandleFunc("POST /auth/signup", handlers.Signup(authService))
	mux.HandleFunc("POST /auth/login", handlers.Login(authService))
	mux.Handle("GET /auth/me", middleware.RequireAuth(tokens)(handlers.Me(usersRepo)))

	return mux
}
