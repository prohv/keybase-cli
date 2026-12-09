package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreSeparatesTokenFromConfigJSON(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, ".keybase", "config.json")
	mem := NewMemoryStore()
	store := NewStore(cfgPath, mem)

	t.Run("Load returns ErrNoConfig before login", func(t *testing.T) {
		_, err := store.Load()
		if !errors.Is(err, ErrNoConfig) {
			t.Fatalf("expected ErrNoConfig, got %v", err)
		}
	})

	secretToken := "kb_proj_super_secret_token_value"
	cfg := &Config{
		Token:       secretToken,
		BaseURL:     "https://api.keybase.example.com",
		ProjectID:   12,
		ProjectName: "Payments",
	}

	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	t.Run("config.json never contains the token in plaintext", func(t *testing.T) {
		raw, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatalf("failed reading config.json: %v", err)
		}
		text := string(raw)
		if strings.Contains(text, secretToken) || strings.Contains(text, `"token"`) {
			t.Fatalf("config.json must never store auth token, got:\n%s", text)
		}
		if !strings.Contains(text, `"project_id": 12`) || !strings.Contains(text, `"Payments"`) {
			t.Fatalf("expected metadata in config.json, got:\n%s", text)
		}
	})

	t.Run("Load restores token from SecretStore and metadata from disk", func(t *testing.T) {
		loaded, err := store.Load()
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if loaded.Token != secretToken {
			t.Fatalf("expected token %q, got %q", secretToken, loaded.Token)
		}
		if loaded.BaseURL != cfg.BaseURL || loaded.ProjectID != 12 || loaded.ProjectName != "Payments" {
			t.Fatalf("loaded metadata mismatch: %+v", loaded)
		}
	})

	t.Run("Delete removes both config.json and keyring secret", func(t *testing.T) {
		if err := store.Delete(); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
			t.Fatalf("expected config.json to be deleted, stat err=%v", err)
		}
		if _, err := mem.Get(KeyringService, KeyringAccount); !errors.Is(err, ErrSecretNotFound) {
			t.Fatalf("expected ErrSecretNotFound after Delete, got %v", err)
		}
		// Deleting again is idempotent
		if err := store.Delete(); err != nil {
			t.Fatalf("idempotent Delete failed: %v", err)
		}
	})
}
