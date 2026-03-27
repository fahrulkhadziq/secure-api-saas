package config

import (
	"fmt"
	"os"
)

// Config holds env configuration for the API.
type Config struct {
	DatabaseURL     string
	RedisURL        string
	JWTSecret       string
	RedisDB         int
	AccessDuration  int // minutes
	RefreshDuration int // minutes
}

func LoadConfig() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "host=localhost user=saas password=saas dbname=saas port=5432 sslmode=disable"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return &Config{
		DatabaseURL:     databaseURL,
		RedisURL:        redisURL,
		JWTSecret:       jwtSecret,
		RedisDB:         0,
		AccessDuration:  60,
		RefreshDuration: 1440, // 24h
	}, nil
}
