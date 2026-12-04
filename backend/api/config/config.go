package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	MongoURI string
	MongoDB  string
	Port     string
}

// Load reads environment variables (optionally from .env) and validates required values.
func Load() (*Config, error) {
	_ = godotenv.Load()

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI environment variable is not set")
	}

	return &Config{
		MongoURI: mongoURI,
		MongoDB:  getEnv("MONGO_DB", "social"),
		Port:     getEnv("PORT", "3000"),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
