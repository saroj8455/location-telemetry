// Package config loads runtime configuration from environment variables.
//
// Twelve-Factor principle: config lives in the environment, never in code.
// In Docker the values come from the root .env file (see docker-compose.yml).
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultOrigins are always allowed for CORS and WebSocket CheckOrigin:
//   - http://localhost:4200  Angular dev server / Docker nginx
//   - http://localhost       Capacitor Android (androidScheme "http", used for USB testing)
//   - https://localhost      Capacitor Android (default androidScheme "https")
//   - capacitor://localhost  Capacitor iOS
var DefaultOrigins = []string{
	"http://localhost:4200",
	"http://localhost",
	"https://localhost",
	"capacitor://localhost",
}

// Config holds every setting the backend needs.
type Config struct {
	AppName         string
	AppVersion      string
	Env             string        // development | production
	Port            string        // HTTP port the server listens on
	MongoURI        string        // MongoDB Atlas connection string (mongodb+srv://...)
	MongoDatabase   string        // database name inside the cluster
	AllowedOrigins  []string      // CORS + WebSocket origin allow-list (defaults + CORS_ALLOWED_ORIGINS)
	JWTSecret       string        // HMAC key for signing tokens; empty => random per process (dev only)
	JWTTTL          time.Duration // token lifetime
	LocationTTLDays int           // raw location history retention (MongoDB TTL index)
}

// Load reads the environment and applies safe defaults.
func Load() Config {
	return Config{
		AppName:         getEnv("APP_NAME", "Location Telemetry API"),
		AppVersion:      getEnv("APP_VERSION", "0.2.0"),
		Env:             getEnv("APP_ENV", "development"),
		Port:            getEnv("PORT", "8080"),
		MongoURI:        strings.TrimSpace(os.Getenv("MONGODB_URI")),
		MongoDatabase:   getEnv("MONGODB_DATABASE", "location_telemetry"),
		AllowedOrigins:  mergeOrigins(DefaultOrigins, splitCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))),
		JWTSecret:       strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTTTL:          time.Duration(getInt("JWT_TTL_HOURS", 72)) * time.Hour,
		LocationTTLDays: getInt("LOCATION_TTL_DAYS", 7),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if n, err := strconv.Atoi(getEnv(key, "")); err == nil && n > 0 {
		return n
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimRight(strings.TrimSpace(p), "/"); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func mergeOrigins(lists ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lists {
		for _, o := range l {
			if !seen[o] {
				seen[o] = true
				out = append(out, o)
			}
		}
	}
	return out
}
