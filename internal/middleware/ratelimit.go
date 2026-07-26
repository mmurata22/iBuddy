package middleware

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"ibuddy/internal/ratelimit"
)

// RateLimit rejects a request with 429 once the caller's client IP has hit
// limiter's threshold, instead of calling next. If the limiter itself
// errors (e.g. Redis is unreachable), it fails open - a rate limiter outage
// shouldn't take down login for everyone.
func RateLimit(limiter ratelimit.Limiter, retryAfterSeconds int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := limiter.Allow(r.Context(), "ratelimit:login:"+clientIP(r))
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]string{"error": "too many login attempts, try again later"})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// clientIP trusts only the nearest hop's X-Forwarded-For entry (the last
// one in the list), since nginx (the only thing that talks to this service
// directly - see nginx/nginx.conf) appends the real client IP rather than
// overwriting the header. Trusting the first entry instead would let a
// client spoof its own IP and bypass the limiter entirely.
func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		parts := strings.Split(fwd, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
