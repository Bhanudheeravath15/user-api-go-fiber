package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	ServerPort  string
	DatabaseURL string
	AppEnv      string
	PageSize    int
}

// Load reads configuration from environment variables (and .env in development).
func Load() *Config {
	// .env is only useful in development; in production env vars come from
	// the orchestrator (Docker / Kubernetes).
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	pageSize, _ := strconv.Atoi(getEnv("PAGE_SIZE", "10"))

	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		AppEnv:      getEnv("APP_ENV", "development"),
		PageSize:    pageSize,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
