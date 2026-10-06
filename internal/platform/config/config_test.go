package config

import (
	"testing"
	"time"
)

func TestLoadUsesLocalDefaults(t *testing.T) {
	t.Setenv("APP_NAME", "nebula-api-test")
	t.Setenv("JWT_SECRET", "test-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.App.Host != "0.0.0.0" || cfg.App.Port != 8080 {
		t.Fatalf("unexpected server defaults: %s:%d", cfg.App.Host, cfg.App.Port)
	}
	if cfg.Alerts.Interval != 30*time.Second {
		t.Fatalf("alert interval = %s", cfg.Alerts.Interval)
	}
	if cfg.Alerts.TelegramAPIURL != "https://api.telegram.org" {
		t.Fatalf("Telegram API URL = %q", cfg.Alerts.TelegramAPIURL)
	}
}

func TestLoadRequiresApplicationSecrets(t *testing.T) {
	t.Setenv("APP_NAME", "")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing required environment variables accepted")
	}
}
