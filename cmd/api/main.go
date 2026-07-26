package main

import (
	"log"
	"net/http"

	"ibuddy/internal/auth"
	"ibuddy/internal/config"
	"ibuddy/internal/database"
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

	srv := server.New(db, authService, tokens, usersRepo)

	log.Printf("iBuddy API listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, srv); err != nil {
		log.Fatal(err)
	}
}
