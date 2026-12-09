package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"keybase-cli/config"
)

func TestRunFetch(t *testing.T) {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects/5/keys/export", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("format") {
		case "env":
			_, _ = w.Write([]byte("DB_URL=postgres://localhost/db\n"))
		case "sh":
			_, _ = w.Write([]byte("export DB_URL='postgres://localhost/db'\n"))
		case "json":
			_, _ = w.Write([]byte(`{"success":true,"data":{"projectId":5,"format":"json","keys":[{"id":1,"name":"DB_URL","value":"postgres://localhost/db"}]}}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	t.Run("rejects unsupported format", func(t *testing.T) {
		app, _, _, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "jwt", BaseURL: srv.URL, ProjectID: 5})
		if err := app.RunFetch(ctx, []string{"--format", "yaml"}); err == nil {
			t.Fatal("expected error for invalid format")
		}
	})

	t.Run("requires project id when none configured", func(t *testing.T) {
		app, _, _, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "jwt", BaseURL: srv.URL})
		if err := app.RunFetch(ctx, nil); err == nil {
			t.Fatal("expected error when no project id is available")
		}
	})

	t.Run("exports env, sh, and json formats", func(t *testing.T) {
		app, _, stdout, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "jwt", BaseURL: srv.URL})

		if err := app.RunFetch(ctx, []string{"--project-id", "5", "--format", "env"}); err != nil {
			t.Fatalf("fetch env failed: %v", err)
		}
		if stdout.String() != "DB_URL=postgres://localhost/db\n" {
			t.Fatalf("unexpected env output: %q", stdout.String())
		}

		stdout.Reset()
		if err := app.RunFetch(ctx, []string{"--project-id", "5", "--format", "sh"}); err != nil {
			t.Fatalf("fetch sh failed: %v", err)
		}
		if !strings.Contains(stdout.String(), "export DB_URL='postgres://localhost/db'") {
			t.Fatalf("unexpected sh output: %q", stdout.String())
		}

		stdout.Reset()
		if err := app.RunFetch(ctx, []string{"--project-id", "5", "--format", "json"}); err != nil {
			t.Fatalf("fetch json failed: %v", err)
		}
		var parsed map[string]string
		if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
			t.Fatalf("invalid json output: %v", err)
		}
		if parsed["DB_URL"] != "postgres://localhost/db" {
			t.Fatalf("unexpected json payload: %+v", parsed)
		}
	})
}
