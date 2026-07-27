package main

import (
	"log"
	"net/http"
	"time"

	"ibuddy/internal/auth"
	"ibuddy/internal/cache"
	"ibuddy/internal/config"
	"ibuddy/internal/database"
	"ibuddy/internal/itineraries"
	"ibuddy/internal/matches"
	"ibuddy/internal/profiles"
	"ibuddy/internal/ratelimit"
	"ibuddy/internal/server"
	"ibuddy/internal/users"
)

const (
	loginRateLimitAttempts = 5
	loginRateLimitWindow   = 15 * time.Minute
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedisClient(cfg.RedisURL)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer func() { _ = redisClient.Close() }()

	redisCache := cache.NewRedisCache(redisClient)
	loginLimiter := ratelimit.NewRedisLimiter(redisClient, loginRateLimitAttempts, loginRateLimitWindow)

	usersRepo := users.NewRepository(db)
	tokens := auth.NewTokenIssuer(cfg.JWTSecret)
	authService := auth.NewService(usersRepo, tokens)

	matchesService := matches.NewService(matches.NewRepository(db), redisCache)
	profilesService := profiles.NewService(profiles.NewRepository(db), matchesService)
	itinerariesService := itineraries.NewService(itineraries.NewRepository(db))

	srv := server.New(server.Deps{
		DB:           db,
		AuthService:  authService,
		Tokens:       tokens,
		UsersRepo:    usersRepo,
		Profiles:     profilesService,
		Itineraries:  itinerariesService,
		Matches:      matchesService,
		LoginLimiter: loginLimiter,
	})

	log.Printf("iBuddy API listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv); err != nil {
		log.Fatal(err)
	}
}
