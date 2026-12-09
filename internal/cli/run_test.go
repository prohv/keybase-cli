package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"keybase-cli/config"
)

func TestRunHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	if os.Getenv("FORCE_EXIT_42") == "1" {
		os.Exit(42)
	}
	fmt.Printf("INJECTED=%s|LOCAL_VAR=%s\n", os.Getenv("API_SECRET"), os.Getenv("LOCAL_VAR"))
	os.Exit(0)
}

func TestRunInjectsSecretsInMemoryWithoutTouchingDisk(t *testing.T) {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects/3/keys/export", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"projectId":3,"format":"json","keys":[{"id":1,"name":"API_SECRET","value":"ram_only_secret_999"},{"id":2,"name":"LOCAL_VAR","value":"vault_override"}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	workDir := t.TempDir()
	origWD, _ := os.Getwd()
	if err := os.Chdir(workDir); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	t.Setenv("GO_WANT_HELPER_PROCESS", "1")
	t.Setenv("LOCAL_VAR", "local_wins_when_preserved")

	t.Run("injects secrets into child RAM and writes zero .env files", func(t *testing.T) {
		app, _, stdout, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "kb_proj_tok", BaseURL: srv.URL, ProjectID: 3})

		err := app.RunExec(ctx, []string{"--", os.Args[0], "-test.run=TestRunHelperProcess"})
		if err != nil {
			t.Fatalf("RunExec failed: %v", err)
		}

		out := stdout.String()
		if !strings.Contains(out, "INJECTED=ram_only_secret_999|LOCAL_VAR=vault_override") {
			t.Fatalf("unexpected child stdout: %q", out)
		}

		if _, err := os.Stat(filepath.Join(workDir, ".env")); !os.IsNotExist(err) {
			t.Fatalf("keybase run must never create .env on disk, stat err=%v", err)
		}
	})

	t.Run("--preserve-local keeps existing local env var", func(t *testing.T) {
		app, _, stdout, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "kb_proj_tok", BaseURL: srv.URL, ProjectID: 3})

		err := app.RunExec(ctx, []string{"--preserve-local", "--", os.Args[0], "-test.run=TestRunHelperProcess"})
		if err != nil {
			t.Fatalf("RunExec --preserve-local failed: %v", err)
		}

		if !strings.Contains(stdout.String(), "INJECTED=ram_only_secret_999|LOCAL_VAR=local_wins_when_preserved") {
			t.Fatalf("unexpected child stdout: %q", stdout.String())
		}
	})

	t.Run("propagates non-zero child exit code via ExitError", func(t *testing.T) {
		t.Setenv("FORCE_EXIT_42", "1")
		app, _, _, _ := newTestApp(t, "", "")
		_ = app.Store.Save(&config.Config{Token: "kb_proj_tok", BaseURL: srv.URL, ProjectID: 3})

		err := app.RunExec(ctx, []string{"--", os.Args[0], "-test.run=TestRunHelperProcess"})
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 42 {
			t.Fatalf("expected ExitError(42), got %v", err)
		}
	})
}
