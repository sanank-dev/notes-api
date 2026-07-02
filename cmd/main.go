package main

import (
	"context"
	"log"

	"github.com/sanank-dev/notes-api/internal/auth"
	"github.com/sanank-dev/notes-api/internal/config"
	"github.com/sanank-dev/notes-api/internal/database"
	"github.com/sanank-dev/notes-api/internal/notes"
	"github.com/sanank-dev/notes-api/internal/router"
	"github.com/sanank-dev/notes-api/internal/user"
)

func main() {

	cfg := config.Load()

	pool, err := database.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database: %v", err)
	}
	defer pool.Close()

	jwtManager := auth.NewJwtManager([]byte(cfg.JWTSecret), cfg.TokenDuration)

	userHandler := user.NewHandler(user.NewRepository(pool), jwtManager)
	noteHandler := notes.NewHandler(notes.NewRepository(pool))

	r := router.New(jwtManager, userHandler, noteHandler)

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
