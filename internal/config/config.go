// Package config loads application configuration from the environment.
package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds the runtime configuration for the server and tools.
type Config struct {
	DatabaseURL   string
	DBSchema      string
	HTTPAddr      string
	AppTZ         string
	SessionSecret string
	CookieSecure  bool
}

// Load reads configuration from the environment, applying defaults.
//
// For developer convenience it first loads a .env file if present; a missing
// .env is not an error. DATABASE_URL and SESSION_SECRET are allowed to be
// empty here — whether they are required is decided by the code that uses
// them (e.g. serving or migrating).
func Load() (Config, error) {
	// Best-effort: populate the environment from .env in development.
	_ = godotenv.Load()

	cfg := Config{
		DatabaseURL:   getenvDefault("DATABASE_URL", ""),
		DBSchema:      getenvDefault("DB_SCHEMA", "chorely"),
		HTTPAddr:      getenvDefault("HTTP_ADDR", "127.0.0.1:8080"),
		AppTZ:         getenvDefault("APP_TZ", "UTC"),
		SessionSecret: getenvDefault("SESSION_SECRET", ""),
		CookieSecure:  parseBool(getenvDefault("COOKIE_SECURE", "true")),
	}

	return cfg, nil
}

// getenvDefault returns the environment value for key, or def if it is unset
// or empty.
func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// parseBool interprets common truthy strings (true/1/yes, case-insensitive) as
// true; everything else is false.
func parseBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes":
		return true
	default:
		return false
	}
}
