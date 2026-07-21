package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DEEPGRAM_LANGUAGE")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected default port 9090, got %s", cfg.Port)
	}
	if cfg.DeepgramLang != "de" {
		t.Errorf("expected default lang de, got %s", cfg.DeepgramLang)
	}
}

func TestLoadReadsEnv(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DEEPGRAM_LANGUAGE", "en")
	t.Setenv("WEBHOOK_URL", "https://hooks.example.com")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.Port)
	}
	if cfg.DeepgramLang != "en" {
		t.Errorf("expected lang en, got %s", cfg.DeepgramLang)
	}
	if cfg.WebhookURL != "https://hooks.example.com" {
		t.Errorf("expected webhook URL, got %s", cfg.WebhookURL)
	}
}
