package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCoreClientRequestHandling(t *testing.T) {
	t.Run("injects Authorization and client headers and unwraps JSON envelope", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("Authorization"); got != "Bearer my-token" {
				t.Fatalf("expected Bearer my-token, got %q", got)
			}
			if got := r.Header.Get("X-Keybase-Client-Id"); got != "keybase-cli" {
				t.Fatalf("expected X-Keybase-Client-Id header, got %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":{"ok":true}}`))
		}))
		defer srv.Close()

		c := New(srv.URL+"/", "my-token")
		data, err := doJSON[map[string]bool](context.Background(), c, http.MethodGet, "/api/v1/ping", nil)
		if err != nil {
			t.Fatalf("doJSON failed: %v", err)
		}
		if !data["ok"] {
			t.Fatalf("expected ok=true, got %+v", data)
		}
	})

	t.Run("maps error envelopes to typed APIError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"success":false,"error":"project-scoped token denied"}`))
		}))
		defer srv.Close()

		c := New(srv.URL, "bad-tok")
		_, err := doJSON[map[string]any](context.Background(), c, http.MethodGet, "/api/v1/teams", nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %T (%v)", err, err)
		}
		if apiErr.StatusCode != http.StatusForbidden || apiErr.Message != "project-scoped token denied" {
			t.Fatalf("unexpected APIError: %+v", apiErr)
		}
	})

	t.Run("returns error on invalid JSON and respects timeout", func(t *testing.T) {
		badJSON := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`not-json`))
		}))
		defer badJSON.Close()

		c := New(badJSON.URL, "")
		if _, err := doJSON[map[string]any](context.Background(), c, http.MethodGet, "/api/v1/ping", nil); err == nil {
			t.Fatal("expected error for malformed JSON")
		}

		slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(150 * time.Millisecond)
			_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
		}))
		defer slow.Close()

		c2 := New(slow.URL, "")
		c2.SetHTTPClient(&http.Client{Timeout: 25 * time.Millisecond})
		if _, err := c2.doText(context.Background(), http.MethodGet, "/api/v1/slow"); err == nil {
			t.Fatal("expected timeout error")
		}
	})
}
