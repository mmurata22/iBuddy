package server

import (
	"net/http"

	"ibuddy/internal/handlers"
)

// New builds the HTTP handler for the iBuddy API, wiring routes to their handlers.
func New() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)

	return mux
}
