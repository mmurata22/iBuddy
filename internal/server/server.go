package server

import (
	"database/sql"
	"net/http"

	"ibuddy/internal/handlers"
)

// New builds the HTTP handler for the iBuddy API, wiring routes to their
// handlers. Dependencies (like db) are passed in explicitly rather than
// referenced as package-level globals.
func New(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /readyz", handlers.Readyz(db))

	return mux
}
