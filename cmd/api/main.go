package main

import (
	"log"
	"net/http"

	"ibuddy/internal/auth"
	"ibuddy/internal/config"
	"ibuddy/internal/database"
	"ibuddy/internal/itineraries"
	"ibuddy/internal/matches"
	"ibuddy/internal/profiles"
	"ibuddy/internal/server"
	"ibuddy/internal/users"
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

	usersRepo := users.NewRepository(db)
	tokens := auth.NewTokenIssuer(cfg.JWTSecret)
	authService := auth.NewService(usersRepo, tokens)

	profilesService := profiles.NewService(profiles.NewRepository(db))
	itinerariesService := itineraries.NewService(itineraries.NewRepository(db))
	matchesService := matches.NewService(matches.NewRepository(db))

	srv := server.New(server.Deps{
		DB:          db,
		AuthService: authService,
		Tokens:      tokens,
		UsersRepo:   usersRepo,
		Profiles:    profilesService,
		Itineraries: itinerariesService,
		Matches:     matchesService,
	})

	log.Printf("iBuddy API listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv); err != nil {
		log.Fatal(err)
	}
}
