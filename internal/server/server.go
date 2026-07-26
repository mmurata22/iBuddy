package server

import (
	"database/sql"
	"net/http"

	"ibuddy/internal/auth"
	"ibuddy/internal/handlers"
	"ibuddy/internal/itineraries"
	"ibuddy/internal/matches"
	"ibuddy/internal/middleware"
	"ibuddy/internal/profiles"
	"ibuddy/internal/ratelimit"
	"ibuddy/internal/users"
)

// loginRateLimitRetryAfterSeconds mirrors the 15-minute window main.go
// configures the login limiter with.
const loginRateLimitRetryAfterSeconds = 15 * 60

// Deps groups the API's dependencies. Each is constructed once in main and
// passed in here explicitly - there are no package-level globals.
type Deps struct {
	DB           *sql.DB
	AuthService  *auth.Service
	Tokens       *auth.TokenIssuer
	UsersRepo    *users.Repository
	Profiles     *profiles.Service
	Itineraries  *itineraries.Service
	Matches      *matches.Service
	LoginLimiter ratelimit.Limiter
}

// New builds the HTTP handler for the iBuddy API, wiring routes to their
// handlers.
func New(deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /readyz", handlers.Readyz(deps.DB))

	mux.HandleFunc("POST /auth/signup", handlers.Signup(deps.AuthService))
	mux.Handle("POST /auth/login",
		middleware.RateLimit(deps.LoginLimiter, loginRateLimitRetryAfterSeconds)(handlers.Login(deps.AuthService)))
	mux.Handle("GET /auth/me", middleware.RequireAuth(deps.Tokens)(handlers.Me(deps.UsersRepo)))

	mux.Handle("PUT /me/profile", middleware.RequireAuth(deps.Tokens)(handlers.UpdateMyProfile(deps.Profiles)))

	mux.Handle("POST /itineraries", middleware.RequireAuth(deps.Tokens)(handlers.CreateItinerary(deps.Itineraries)))
	mux.HandleFunc("GET /itineraries/{id}", handlers.GetItinerary(deps.Itineraries))
	mux.HandleFunc("GET /itineraries", handlers.ListItineraries(deps.Itineraries))

	mux.Handle("GET /matches/suggestions", middleware.RequireAuth(deps.Tokens)(handlers.MatchSuggestions(deps.Matches)))

	return mux
}
