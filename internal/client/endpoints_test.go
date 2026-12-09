package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEndpointContracts(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["email"] != "dev@example.com" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"invalid credentials"}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"token":"jwt-123","user":{"id":1,"email":"dev@example.com","role":"user"}}}`))
	})
	mux.HandleFunc("GET /api/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":1,"email":"dev@example.com","role":"user"}}`))
	})
	mux.HandleFunc("GET /api/v1/teams", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":5,"name":"Core","teamCode":"ABCD1234"}]}`))
	})
	mux.HandleFunc("GET /api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("team_id") != "5" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":9,"name":"API","teamId":5}]}`))
	})
	mux.HandleFunc("GET /api/v1/projects/9/keys", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"keys":[{"id":1,"name":"STRIPE_KEY","teamId":5,"projectId":9}],"page":1,"limit":1,"total":1,"hasMore":false}}`))
	})
	mux.HandleFunc("GET /api/v1/projects/9/keys/export", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("format") {
		case "json":
			_, _ = w.Write([]byte(`{"success":true,"data":{"projectId":9,"format":"json","keys":[{"id":1,"name":"STRIPE_KEY","value":"secret"}]}}`))
		case "env":
			_, _ = w.Write([]byte("STRIPE_KEY=secret\n"))
		case "sh":
			_, _ = w.Write([]byte("export STRIPE_KEY='secret'\n"))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	c := New(srv.URL, "")

	loginRes, err := c.Login(ctx, "dev@example.com", "pw")
	if err != nil || loginRes.Token != "jwt-123" {
		t.Fatalf("Login failed: %v (%+v)", err, loginRes)
	}
	c.SetToken(loginRes.Token)

	me, err := c.Me(ctx)
	if err != nil || me.ID != 1 {
		t.Fatalf("Me failed: %v", err)
	}

	teams, err := c.ListTeams(ctx)
	if err != nil || len(teams) != 1 || teams[0].ID != 5 {
		t.Fatalf("ListTeams failed: %v", err)
	}

	projects, err := c.ListProjects(ctx, 5)
	if err != nil || len(projects) != 1 || projects[0].ID != 9 {
		t.Fatalf("ListProjects failed: %v", err)
	}

	keysMeta, err := c.ListKeys(ctx, 9, 1, 1)
	if err != nil || keysMeta.Total != 1 || keysMeta.Keys[0].Name != "STRIPE_KEY" {
		t.Fatalf("ListKeys failed: %v", err)
	}

	exported, err := c.ExportKeysJSON(ctx, 9)
	if err != nil || len(exported) != 1 || exported[0].Value != "secret" {
		t.Fatalf("ExportKeysJSON failed: %v", err)
	}

	envOut, err := c.ExportKeysRaw(ctx, 9, "env")
	if err != nil || envOut != "STRIPE_KEY=secret\n" {
		t.Fatalf("ExportKeysRaw(env) failed: %v (%q)", err, envOut)
	}

	shOut, err := c.ExportKeysRaw(ctx, 9, "sh")
	if err != nil || shOut != "export STRIPE_KEY='secret'\n" {
		t.Fatalf("ExportKeysRaw(sh) failed: %v (%q)", err, shOut)
	}
}
