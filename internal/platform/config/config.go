// Package config loads runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Config holds all runtime settings shared by the server, worker and tools.
type Config struct {
	Env          string // development | staging | production
	HTTPAddr     string
	DatabaseURL  string
	SessionTTL   time.Duration
	CookieSecure bool
	LogFormat    string // json | text
	LogLevel     string // debug | info | warn | error
	UploadDir    string
	WebDir       string // built React assets (empty = do not serve SPA)
}

// IsProduction reports whether the app runs in production.
func (c Config) IsProduction() bool { return c.Env == "production" }

// Load reads configuration using getenv (os.Getenv in production, a map in tests).
func Load(getenv func(string) string) (Config, error) {
	get := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}

	cfg := Config{
		Env:         get("APP_ENV", "development"),
		HTTPAddr:    get("HTTP_ADDR", ":8080"),
		DatabaseURL: getenv("DATABASE_URL"),
		LogLevel:    get("LOG_LEVEL", "info"),
		UploadDir:   get("UPLOAD_DIR", "data/uploads"),
		WebDir:      get("WEB_DIR", "web"),
	}

	var errs []error

	switch cfg.Env {
	case "development", "staging", "production":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be development, staging or production, got %q", cfg.Env))
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	ttl, err := time.ParseDuration(get("SESSION_TTL", "168h"))
	switch {
	case err != nil:
		errs = append(errs, fmt.Errorf("SESSION_TTL: %w", err))
	case ttl < time.Minute:
		errs = append(errs, errors.New("SESSION_TTL must be at least 1m"))
	default:
		cfg.SessionTTL = ttl
	}

	// Cookies are Secure everywhere except local development, unless overridden.
	secureDefault := strconv.FormatBool(cfg.Env != "development")
	secure, err := strconv.ParseBool(get("COOKIE_SECURE", secureDefault))
	if err != nil {
		errs = append(errs, fmt.Errorf("COOKIE_SECURE: %w", err))
	}
	cfg.CookieSecure = secure
	if cfg.IsProduction() && !cfg.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
	}

	cfg.LogFormat = get("LOG_FORMAT", map[bool]string{true: "json", false: "text"}[cfg.Env != "development"])
	if cfg.LogFormat != "json" && cfg.LogFormat != "text" {
		errs = append(errs, fmt.Errorf("LOG_FORMAT must be json or text, got %q", cfg.LogFormat))
	}
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", cfg.LogLevel))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}
