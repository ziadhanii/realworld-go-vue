package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	MongoURI       string
	MongoDB        string
	Port           string
	JWTSecret      string
	JWTExpiryHours int
	JWTIssuer      string
	JWTAudience    string
}

// Load reads environment variables (optionally from .env) and validates required values.
func Load() (*Config, error) {
	_ = godotenv.Load()

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI environment variable is not set")
	}

	expiryHours := 24
	if raw := os.Getenv("JWT_EXPIRY_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			expiryHours = parsed
		}
	}

	return &Config{
		MongoURI:       mongoURI,
		MongoDB:        getEnv("MONGO_DB", "social"),
		Port:           getEnv("PORT", "3000"),
		JWTSecret:      getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiryHours: expiryHours,
		JWTIssuer:      getEnv("JWT_ISSUER", "realworld-social-api"),
		JWTAudience:    getEnv("JWT_AUDIENCE", "realworld-social-client"),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
