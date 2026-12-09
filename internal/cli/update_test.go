package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"keybase-cli/config"
)

func TestRunUpdate(t *testing.T) {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects/8/keys/export", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"projectId":8,"format":"json","keys":[{"id":1,"name":"STRIPE_KEY","value":"sk_new"},{"id":2,"name":"NEW_VAR","value":"val"}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	app, _, stdout, _ := newTestApp(t, "", "")
	_ = app.Store.Save(&config.Config{Token: "kb_proj_tok", BaseURL: srv.URL, ProjectID: 8})

	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte("# Keep comment\nLOCAL_FLAG=true\nSTRIPE_KEY=sk_old\n"), 0600); err != nil {
		t.Fatalf("seed .env failed: %v", err)
	}

	if err := app.RunUpdate(ctx, []string{"--file", envPath}); err != nil {
		t.Fatalf("RunUpdate failed: %v", err)
	}

	raw, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("read updated .env failed: %v", err)
	}
	want := "# Keep comment\nLOCAL_FLAG=true\nSTRIPE_KEY=sk_new\nNEW_VAR=val\n"
	if string(raw) != want {
		t.Fatalf("updated .env mismatch:\ngot:\n%s\nwant:\n%s", string(raw), want)
	}
	if !strings.Contains(stdout.String(), "1 added, 1 updated, 1 local preserved") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}
