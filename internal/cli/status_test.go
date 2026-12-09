package cli

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"keybase-cli/config"
)

func TestStatusAndUseCommands(t *testing.T) {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":4,"email":"bob@example.com","role":"user"}}`))
	})
	mux.HandleFunc("GET /api/v1/teams", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":1,"name":"Eng","teamCode":"12345678"}]}`))
	})
	mux.HandleFunc("GET /api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":11,"name":"Billing","teamId":1}]}`))
	})
	mux.HandleFunc("GET /api/v1/projects/11/keys", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"keys":[],"page":1,"limit":1,"total":3,"hasMore":false}}`))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	t.Run("status fails when not logged in", func(t *testing.T) {
		app, _, _, _ := newTestApp(t, "", "")
		if err := app.RunStatus(ctx, nil); !errors.Is(err, config.ErrNoConfig) {
			t.Fatalf("expected ErrNoConfig, got %v", err)
		}
	})

	t.Run("status never leaks raw token and prints scoped project info", func(t *testing.T) {
		app, _, stdout, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{
			Token:       "kb_proj_topsecret999",
			BaseURL:     srv.URL,
			ProjectID:   11,
			ProjectName: "Billing",
		})

		if err := app.RunStatus(ctx, nil); err != nil {
			t.Fatalf("RunStatus failed: %v", err)
		}
		out := stdout.String()
		if strings.Contains(out, "kb_proj_topsecret999") {
			t.Fatal("status must never print raw token")
		}
		if !strings.Contains(out, "3 secret(s)") || !strings.Contains(out, "Billing") {
			t.Fatalf("unexpected status output:\n%s", out)
		}
	})

	t.Run("use rejects scoped token switching", func(t *testing.T) {
		app, _, _, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{
			Token:     "kb_proj_topsecret999",
			BaseURL:   srv.URL,
			ProjectID: 11,
		})
		if err := app.RunUse(ctx, []string{"--project-id", "12"}); err == nil {
			t.Fatal("expected error switching project on scoped token")
		}
	})

	t.Run("use switches project interactively for JWT user and status reflects it", func(t *testing.T) {
		app, _, stdout, _ := newTestApp(t, "1\n", "")
		_ = app.Store.Save(&config.Config{
			Token:   "jwt-bob-token",
			BaseURL: srv.URL,
		})

		if err := app.RunUse(ctx, nil); err != nil {
			t.Fatalf("RunUse interactive failed: %v", err)
		}

		loaded, err := app.Store.Load()
		if err != nil || loaded.ProjectID != 11 || loaded.ProjectName != "Billing" {
			t.Fatalf("expected saved project 11 Billing, got %+v (%v)", loaded, err)
		}

		stdout.Reset()
		if err := app.RunStatus(ctx, nil); err != nil {
			t.Fatalf("RunStatus failed: %v", err)
		}
		if !strings.Contains(stdout.String(), "bob@example.com") || !strings.Contains(stdout.String(), "Billing") {
			t.Fatalf("unexpected JWT status output:\n%s", stdout.String())
		}
	})
}
