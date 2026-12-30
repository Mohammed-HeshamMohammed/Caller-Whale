package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccessNamesTheWorkspacesSomebodyWorksIn(t *testing.T) {
	orgs, asked, owns := []string{"one"}, make(chan string, 10), true
	authz := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if org, found := strings.CutPrefix(r.URL.Path, "/v1/orgs/"); found {
			asked <- org
			if org == "broken" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Agency " + org})
			return
		}
		spaces := []map[string]any{}
		for _, org := range orgs {
			spaces = append(spaces, map[string]any{"org_id": org, "roles": []string{"manager"}, "business_owner": owns})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"user_id": strings.TrimPrefix(r.URL.Path, "/v1/people/"), "platform_role": "", "workspaces": spaces})
	}))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	token := w.confirmed("lead@example.com").access()
	names := func() []string {
		t.Helper()
		a := w.call("GET", "/v1/me/access", nil, token)
		if a.status != 200 {
			t.Fatalf("access: %d %v", a.status, a.body)
		}
		out := []string{}
		for _, space := range a.body["workspaces"].([]any) {
			name, _ := space.(map[string]any)["name"].(string)
			out = append(out, name)
		}
		return out
	}

	if got := names(); len(got) != 1 || got[0] != "" || len(asked) != 0 {
		t.Fatalf("their own workspace: %q, %d names asked for", got, len(asked))
	}
	owns = false
	if got := names(); len(got) != 1 || got[0] != "Agency one" {
		t.Fatalf("the workspace they were invited into: %q", got)
	}
	// A name that cannot be read is left out; the access still comes.
	orgs = []string{"one", "broken", "two"}
	if got := names(); strings.Join(got, ",") != "Agency one,,Agency two" {
		t.Fatalf("several workspaces: %q", got)
	}
}
