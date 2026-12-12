package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
	minJWTSecret   = 32
)

type Config struct {
	Env         string
	Port        int
	DatabaseURL string
	WebDir      string
	// MediaBaseURL goes in front of image paths; empty keeps them relative.
	MediaBaseURL string
	JWTSecret    string
}

func (c Config) IsProduction() bool {
	return c.Env == EnvProduction
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

// Load reads the .env file (development only) and then the environment.
func Load() (Config, error) {
	if os.Getenv("APP_ENV") != EnvProduction {
		loadDotEnv()
	}
	return FromEnv()
}

// loadDotEnv looks in the current folder, then in the repository root.
// godotenv never overrides variables that are already set, and a missing file is fine.
func loadDotEnv() {
	for _, path := range []string{".env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			return
		}
	}
}

// FromEnv builds the config from environment variables only.
func FromEnv() (Config, error) {
	cfg := Config{
		Env:          getenv("APP_ENV", EnvDevelopment),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		WebDir:       getenv("WEB_DIR", "../frontend/dist"),
		MediaBaseURL: strings.TrimRight(os.Getenv("MEDIA_BASE_URL"), "/"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
	}

	if cfg.Env != EnvDevelopment && cfg.Env != EnvProduction {
		return Config{}, fmt.Errorf("APP_ENV must be %q or %q, got %q", EnvDevelopment, EnvProduction, cfg.Env)
	}

	port, err := strconv.Atoi(getenv("PORT", "8080"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("PORT must be a number between 1 and 65535")
	}
	cfg.Port = port

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required (see .env.example)")
	}

	if len(cfg.JWTSecret) < minJWTSecret {
		return Config{}, fmt.Errorf("JWT_SECRET is required and must be at least %d bytes", minJWTSecret)
	}

	if cfg.MediaBaseURL != "" && !isBaseURL(cfg.MediaBaseURL) {
		return Config{}, errors.New("MEDIA_BASE_URL must be an http or https URL with a host and no query or fragment")
	}

	return cfg, nil
}

func isBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && !strings.ContainsAny(raw, "?#")
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
