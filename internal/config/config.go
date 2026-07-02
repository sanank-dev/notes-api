package config

import (
	"os"
	"time"
)

type Config struct {
	DatabaseURL   string
	JWTSecret     string
	TokenDuration time.Duration
	Port          string
}



func Load() Config {
	return Config{
		DatabaseURL:   getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notes?sslmode=disable"),
			JWTSecret:     getenv("JWT_SECRET", "dev-secret-change-me"), // MUST be set from env in production
			TokenDuration: 24 * time.Hour,
			Port:          getenv("PORT", "8080"),
	}
}

func getenv(key, fallback string)  string{
	if v := os.Getenv(key); v != ""{
		return v
	}
	return fallback
}