package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"keybase-cli/config"
)

func newTestApp(t *testing.T, stdin string, password string) (*App, *config.MemoryStore, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	mem := config.NewMemoryStore()
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	app := &App{
		Store:  config.NewStore(cfgPath, mem),
		Stdin:  strings.NewReader(stdin),
		Stdout: stdout,
		Stderr: stderr,
		ReadSecret: func(_ string) (string, error) {
			return password, nil
		},
	}
	return app, mem, stdout, stderr
}

func TestLoginAndLogout(t *testing.T) {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["email"] != "alice@example.com" || req["password"] != "secret123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"invalid credentials"}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"token":"jwt-alice-123","user":{"id":1,"email":"alice@example.com","role":"user"}}}`))
	})
	mux.HandleFunc("GET /api/v1/projects/7/keys", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer kb_proj_valid123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"invalid token"}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"keys":[],"page":1,"limit":1,"total":0,"hasMore":false}}`))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	t.Run("scoped token requires --project-id", func(t *testing.T) {
		app, _, _, _ := newTestApp(t, "", "")
		err := app.RunLogin(ctx, []string{"--server", srv.URL, "--token", "kb_proj_valid123"})
		if err == nil {
			t.Fatal("expected error when --project-id is omitted for kb_proj_ token")
		}
	})

	t.Run("invalid scoped token is rejected and not persisted", func(t *testing.T) {
		app, mem, _, _ := newTestApp(t, "", "")
		err := app.RunLogin(ctx, []string{"--server", srv.URL, "--token", "kb_proj_bad", "--project-id", "7"})
		if err == nil {
			t.Fatal("expected error for invalid scoped token")
		}
		if _, gerr := mem.Get(config.KeyringService, config.KeyringAccount); !errors.Is(gerr, config.ErrSecretNotFound) {
			t.Fatal("failed login must not write token to keyring")
		}
	})

	t.Run("valid scoped token validates and persists to keyring", func(t *testing.T) {
		app, mem, stdout, _ := newTestApp(t, "", "")
		err := app.RunLogin(ctx, []string{"--server", srv.URL, "--token", "kb_proj_valid123", "--project-id", "7", "--project-name", "Prod"})
		if err != nil {
			t.Fatalf("RunLogin failed: %v", err)
		}
		tok, err := mem.Get(config.KeyringService, config.KeyringAccount)
		if err != nil || tok != "kb_proj_valid123" {
			t.Fatalf("expected token in keyring, got %q (%v)", tok, err)
		}
		if !strings.Contains(stdout.String(), "project 7") {
			t.Fatalf("unexpected stdout: %s", stdout.String())
		}
	})

	t.Run("credential login stores JWT and logout clears everything", func(t *testing.T) {
		app, mem, _, _ := newTestApp(t, "alice@example.com\n", "secret123")
		if err := app.RunLogin(ctx, []string{"--server", srv.URL}); err != nil {
			t.Fatalf("RunLogin failed: %v", err)
		}
		tok, err := mem.Get(config.KeyringService, config.KeyringAccount)
		if err != nil || tok != "jwt-alice-123" {
			t.Fatalf("expected JWT in keyring, got %q (%v)", tok, err)
		}

		if err := app.RunLogout(); err != nil {
			t.Fatalf("RunLogout failed: %v", err)
		}
		if _, err := app.Store.Load(); !errors.Is(err, config.ErrNoConfig) {
			t.Fatalf("expected ErrNoConfig after logout, got %v", err)
		}
		if _, err := mem.Get(config.KeyringService, config.KeyringAccount); !errors.Is(err, config.ErrSecretNotFound) {
			t.Fatalf("expected keyring cleared after logout, got %v", err)
		}
	})
}
