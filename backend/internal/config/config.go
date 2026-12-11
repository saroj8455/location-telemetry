// Package config loads runtime configuration from environment variables.
//
// Twelve-Factor principle: config lives in the environment, never in code.
// In Docker the values come from the root .env file (see docker-compose.yml).
package config

import (
	"os"
	"strings"
)

// Config holds every setting the backend needs.
type Config struct {
	AppName        string
	AppVersion     string
	Env            string   // development | production
	Port           string   // HTTP port the server listens on
	MongoURI       string   // MongoDB Atlas connection string (mongodb+srv://...)
	MongoDatabase  string   // database name inside the cluster
	AllowedOrigins []string // CORS allow-list
}

// Load reads the environment and applies safe defaults.
func Load() Config {
	return Config{
		AppName:        getEnv("APP_NAME", "Location Telemetry API"),
		AppVersion:     getEnv("APP_VERSION", "0.1.0"),
		Env:            getEnv("APP_ENV", "development"),
		Port:           getEnv("PORT", "8080"),
		MongoURI:       strings.TrimSpace(os.Getenv("MONGODB_URI")),
		MongoDatabase:  getEnv("MONGODB_DATABASE", "location_telemetry"),
		AllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200")),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
