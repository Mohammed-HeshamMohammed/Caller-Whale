package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheOwnerMakesTheAgencysOwnRoles(t *testing.T) {
	fake := &fakeWorkspaceAuthz{joined: map[string]bool{}, named: true}
	var saved map[string]any
	removed := ""
	authz := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, isRole := strings.CutPrefix(r.URL.Path, "/v1/orgs/"+flowOrg+"/roles/")
		switch {
		case r.Method == "GET" && r.URL.Path == "/v1/orgs/"+flowOrg+"/roles":
			_, _ = w.Write([]byte(`{"roles":[{"key":"caller","assignable":true},{"key":"exporter","name":"Exporter","capabilities":["call","export"],"scope":"team","source":"custom","assignable":true}]}`))
		case isRole && r.Method == "PUT" && key == "caller":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"caller is a standard role and cannot be changed.","code":"forbidden"}`))
		case isRole && r.Method == "PUT":
			_ = json.NewDecoder(r.Body).Decode(&saved)
			_, _ = w.Write([]byte(`{"role":{"key":"exporter"},"access_changed":true}`))
		case isRole && r.Method == "DELETE":
			removed = key
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			fake.serve(w, r)
		}
	}))
	defer authz.Close()
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.confirmed("owner@example.com").access()
	stranger := w.confirmed("stranger@example.com").access()
	fake.mu.Lock()
	fake.owner = w.idOf("owner@example.com")
	fake.mu.Unlock()
	path := "/v1/orgs/" + flowOrg + "/roles/"
	may := map[string]any{"capabilities": []string{"call", "export"}, "scope": "team"}

	if a := w.call("PUT", path+"exporter", may, stranger); a.status != 403 || saved != nil {
		t.Fatalf("someone outside the agency: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", path+"exporter", may, owner); a.status != 200 {
		t.Fatalf("the owner: %d %v", a.status, a.body)
	}
	if saved["actor_id"] != w.idOf("owner@example.com") || saved["scope"] != "team" || len(saved["capabilities"].([]any)) != 2 {
		t.Fatalf("what the authorization service was told: %v", saved)
	}
	if a := w.call("PUT", path+"caller", may, owner); a.status != 403 || !strings.Contains(a.str("error"), "standard role") {
		t.Fatalf("its refusal reaches the owner in its words: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", path+"Senior-Closer", may, owner); a.status != 400 {
		t.Fatalf("a name it cannot have: %d", a.status)
	}
	if a := w.call("PUT", path+"exporter", map[string]any{"capabilities": []string{}}, owner); a.status != 400 {
		t.Fatalf("a role that may do nothing: %d", a.status)
	}
	a := w.call("GET", "/v1/orgs/"+flowOrg+"/roles", nil, owner)
	if roles := a.body["catalog"].([]any); a.status != 200 || len(roles[1].(map[string]any)["capabilities"].([]any)) != 2 {
		t.Fatalf("the list says what each may do: %d %v", a.status, a.body)
	}

	// An invitation that gives the role keeps it until it is answered or cancelled.
	sent := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "sami@example.com", "role": "exporter"}, owner)
	if sent.status != http.StatusCreated {
		t.Fatalf("inviting with it: %d %v", sent.status, sent.body)
	}
	if a := w.call("DELETE", path+"exporter", nil, owner); a.status != 409 || removed != "" {
		t.Fatalf("a waiting invitation gives it: %d %v", a.status, a.body)
	}
	if a := w.call("DELETE", "/v1/invitations/"+sent.str("id"), nil, owner); a.status != 200 {
		t.Fatalf("cancelling it: %d %v", a.status, a.body)
	}
	if a := w.call("DELETE", path+"exporter", nil, stranger); a.status != 403 || removed != "" {
		t.Fatalf("someone outside removing it: %d", a.status)
	}
	if a := w.call("DELETE", path+"exporter", nil, owner); a.status != 200 || removed != "exporter" {
		t.Fatalf("removing it: %d %v", a.status, a.body)
	}
}
