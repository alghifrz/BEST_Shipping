package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "development" || cfg.HTTPAddr != ":8080" || cfg.SessionTTL != 168*time.Hour {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.CookieSecure {
		t.Fatal("cookie must not be secure by default in development")
	}
	if cfg.LogFormat != "text" {
		t.Fatalf("development should log text, got %s", cfg.LogFormat)
	}
}

func TestLoadProductionDefaultsSecure(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x", "APP_ENV": "production"}))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CookieSecure || cfg.LogFormat != "json" {
		t.Fatalf("production defaults wrong: %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"missing database":      {},
		"bad env":               {"DATABASE_URL": "x", "APP_ENV": "prod"},
		"bad ttl":               {"DATABASE_URL": "x", "SESSION_TTL": "soon"},
		"short ttl":             {"DATABASE_URL": "x", "SESSION_TTL": "10s"},
		"insecure prod cookie":  {"DATABASE_URL": "x", "APP_ENV": "production", "COOKIE_SECURE": "false"},
		"bad log format":        {"DATABASE_URL": "x", "LOG_FORMAT": "xml"},
		"bad log level":         {"DATABASE_URL": "x", "LOG_LEVEL": "trace"},
		"bad cookie bool":       {"DATABASE_URL": "x", "COOKIE_SECURE": "maybe"},
	}
	for name, m := range cases {
		if _, err := Load(env(m)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	_, err := Load(env(map[string]string{"APP_ENV": "nope", "SESSION_TTL": "x"}))
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"APP_ENV", "DATABASE_URL", "SESSION_TTL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %s: %v", want, err)
		}
	}
}
