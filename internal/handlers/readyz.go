package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// pinger is the slice of *sql.DB that Readyz needs - narrow enough to mock
// in tests without a real database connection.
type pinger interface {
	PingContext(ctx context.Context) error
}

// Readyz reports whether the API can reach its database, as distinct from
// Healthz's plain liveness check.
func Readyz(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")

		if err := db.PingContext(ctx); err != nil {
			log.Printf("readyz: db ping failed: %v", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "error"})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}
