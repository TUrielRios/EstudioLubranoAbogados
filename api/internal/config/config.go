// Package config loads and validates application configuration from environment
// variables. It fails fast at startup rather than surfacing missing config as
// runtime errors deep in a handler.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env                 string
	APIPort             string
	DatabaseURL         string
	RedisAddr           string
	JWTSecret           string
	JWTAccessTTLMinutes int
	JWTRefreshTTLDays   int

	// AI (OpenAI) — optional. Empty OpenAIAPIKey means internal/ai runs
	// unconfigured and returns a clear error instead of crashing at startup;
	// fill these in once a real OpenAI account/key exists.
	OpenAIAPIKey string
	OpenAIModel  string

	// Meta (WhatsApp Cloud API + Instagram Messaging) — optional, same
	// reasoning as above. GraphAPIVersion has a hardcoded default since it's
	// not a secret.
	MetaAppSecret       string
	MetaVerifyToken     string
	MetaAccessToken     string
	MetaPhoneNumberID   string
	MetaGraphAPIVersion string

	// Google Calendar — optional. Requires a one-time OAuth consent flow to
	// obtain the refresh token (see README); until then internal/calendar
	// falls back to a Noop provider that fails with a clear message.
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRefreshToken string
	GoogleCalendarID   string
	GoogleTimezone     string
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:         getEnv("ENV", "development"),
		APIPort:     getEnv("API_PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		OpenAIAPIKey: os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:  getEnv("OPENAI_MODEL", "gpt-5-nano"),

		MetaAppSecret:       os.Getenv("META_APP_SECRET"),
		MetaVerifyToken:     os.Getenv("META_VERIFY_TOKEN"),
		MetaAccessToken:     os.Getenv("META_ACCESS_TOKEN"),
		MetaPhoneNumberID:   os.Getenv("META_PHONE_NUMBER_ID"),
		MetaGraphAPIVersion: getEnv("META_GRAPH_API_VERSION", "v21.0"),

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRefreshToken: os.Getenv("GOOGLE_REFRESH_TOKEN"),
		GoogleCalendarID:   getEnv("GOOGLE_CALENDAR_ID", "primary"),
		GoogleTimezone:     getEnv("GOOGLE_TIMEZONE", "America/Argentina/Buenos_Aires"),
	}

	accessTTL, err := strconv.Atoi(getEnv("JWT_ACCESS_TTL_MINUTES", "15"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TTL_MINUTES: %w", err)
	}
	cfg.JWTAccessTTLMinutes = accessTTL

	refreshTTL, err := strconv.Atoi(getEnv("JWT_REFRESH_TTL_DAYS", "7"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TTL_DAYS: %w", err)
	}
	cfg.JWTRefreshTTLDays = refreshTTL

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
