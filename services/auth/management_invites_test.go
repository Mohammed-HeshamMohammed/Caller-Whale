package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

const mgmtOrg = "88888888-8888-4888-8888-888888888888"
const mgmtTeam = "99999999-9999-4999-8999-999999999999"

// mgmtAuthz is authz for management invitations: platform roles, the founder's agency Blue Door Homes, the people placed in it,
// and the agencies opened for people.
type mgmtAuthz struct {
	mu       sync.Mutex
	platform map[string]string              // user: platform role
	owns     map[string]string              // user: the agency they own
	members  map[string]map[string][]string // org: user: roles
	teams    map[string][]string            // user: the teams they were placed in
	refuse   map[string]bool                // actors whose staff changes are refused (they lost the role that allowed them)
}

func (f *mgmtAuthz) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	path := r.URL.Path
	switch {
	case r.Method == "GET" && strings.HasPrefix(path, "/v1/people/"):
		user := strings.TrimPrefix(path, "/v1/people/")
		spaces := []map[string]any{}
		if org := f.owns[user]; org != "" {
			spaces = append(spaces, map[string]any{"org_id": org, "roles": []string{"owner"}, "business_owner": true})
		}
		for org, people := range f.members {
			if roles, ok := people[user]; ok {
				spaces = append(spaces, map[string]any{"org_id": org, "roles": roles})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"user_id": user, "platform_role": f.platform[user], "workspaces": spaces})
	case r.Method == "GET" && path == "/v1/orgs":
		agencies := []map[string]any{}
		for user, org := range f.owns {
			agencies = append(agencies, map[string]any{"org_id": org, "owner_id": user, "name": "", "members": 1})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"agencies": agencies, "everywhere": []string{}})
	case r.Method == "GET" && strings.HasPrefix(path, "/v1/orgs/") && strings.HasSuffix(path, "/members"):
		org := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/orgs/"), "/members")
		members := []map[string]any{}
		for user, owned := range f.owns {
			if owned == org {
				members = append(members, map[string]any{"user_id": user, "roles": []string{"owner"}})
			}
		}
		for user, roles := range f.members[org] {
			members = append(members, map[string]any{"user_id": user, "roles": roles})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"members": members, "teams": []any{}})
	case r.Method == "GET" && path == "/v1/staff":
		staff := []map[string]any{}
		for user, role := range f.platform {
			if role != "" {
				staff = append(staff, map[string]any{"user_id": user, "role": role})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"staff": staff})
	case r.Method == "PUT" && strings.HasPrefix(path, "/v1/staff/"):
		if actor, _ := body["actor_id"].(string); f.refuse[actor] {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "not allowed"})
			return
		}
		f.platform[strings.TrimPrefix(path, "/v1/staff/")], _ = body["role"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case r.Method == "GET" && path == "/v1/orgs/"+mgmtOrg+"/roles":
		_ = json.NewEncoder(w).Encode(map[string]any{"roles": []map[string]any{{"key": "manager"}, {"key": "caller"}, {"key": "closer"}, {"key": "client"}}})
	case r.Method == "POST" && path == "/v1/orgs/"+mgmtOrg+"/relations/check":
		// Only the agency's owner may invite into it.
		allowed := f.owns[body["actor_id"].(string)] == mgmtOrg
		_ = json.NewEncoder(w).Encode(map[string]any{"allowed": allowed, "code": "forbidden", "reason": "Only the owner invites here."})
	case r.Method == "GET" && path == "/v1/orgs/"+mgmtOrg:
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Blue Door Homes"})
	case r.Method == "PUT" && strings.HasPrefix(path, "/v1/orgs/"+mgmtOrg+"/members/"):
		if f.owns[body["actor_id"].(string)] != mgmtOrg {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "Only the owner places people here."})
			return
		}
		user := strings.TrimPrefix(path, "/v1/orgs/"+mgmtOrg+"/members/")
		roles := []string{}
		for _, role := range body["roles"].([]any) {
			roles = append(roles, role.(string))
		}
		f.members[mgmtOrg][user] = roles
		if teams, ok := body["team_ids"].([]any); ok {
			for _, team := range teams {
				f.teams[user] = append(f.teams[user], team.(string))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case r.Method == "PUT" && strings.HasSuffix(path, "/owner"):
		org := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/orgs/"), "/owner")
		f.owns[body["user_id"].(string)] = org
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case r.Method == "PUT" && strings.HasSuffix(path, "/standing"):
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "not found"})
	}
}

// One link invites someone into the management: as a tester, a caller in the owner's agency and with an agency of their own. The
// link opens sign-up with the address locked, works only for that address, and gives everything together when accepted.
func TestOneLinkInvitesSomeoneIntoTheManagement(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	admin := w.stepped("admin@example.com").access()
	other, founder := w.confirmed("other@example.com").access(), w.confirmed("founder@example.com").access()
	w.s.cfg.publicSignup = false // from here, new accounts only inside an invitation
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.platform[w.idOf("admin@example.com")] = "system_admin"
	fake.owns[w.idOf("owner@example.com")] = mgmtOrg
	fake.mu.Unlock()
	invite := func(token string, body map[string]any) answer {
		return w.call("POST", "/v1/admin/invitations", body, token)
	}

	everything := map[string]any{"email": "new@example.com", "role": "tester", "agency_roles": []string{"caller"}, "agency_team_ids": []string{mgmtTeam},
		"own_agency": map[string]any{"plan": "solo", "payment": "free", "months": 3, "role": "owner"}}
	// A system admin invites testers only.
	if a := invite(admin, everything); a.status != 403 {
		t.Fatalf("a system admin gave an agency: %d %v", a.status, a.body)
	}
	if a := invite(admin, map[string]any{"email": "sa@example.com", "role": "system_admin"}); a.status != 403 {
		t.Fatalf("a system admin made a system admin: %d %v", a.status, a.body)
	}
	if a := invite(owner, map[string]any{"email": "nothing@example.com"}); a.status != 400 {
		t.Fatalf("an invitation that gives nothing: %d %v", a.status, a.body)
	}
	if a := invite(owner, map[string]any{"email": "paid@example.com", "own_agency": map[string]any{"plan": "solo", "payment": "manual"}}); a.status != 400 {
		t.Fatalf("a paid agency by invitation: %d %v", a.status, a.body)
	}
	if a := invite(owner, map[string]any{"email": "other@example.com", "agency_roles": []string{"owner"}}); a.status != 400 {
		t.Fatalf("the owner's role in the agency: %d %v", a.status, a.body)
	}

	sent := invite(owner, everything)
	if sent.status != 201 {
		t.Fatalf("invite: %d %v", sent.status, sent.body)
	}
	if expires := int64(sent.body["expires_at"].(float64)); expires < now()+6*86400 || expires > now()+7*86400+60 {
		t.Fatalf("it lasts seven days: %d", expires-now())
	}
	link, err := url.Parse(sent.str("link"))
	if err != nil {
		t.Fatal(err)
	}
	id, key := link.Query().Get("invitation"), link.Query().Get("key")
	if id != sent.str("id") || key == "" {
		t.Fatalf("the link to copy carries its key: %s", link)
	}
	if w.lastLink() != sent.str("link") {
		t.Fatalf("the email carries the same link: %s", w.lastLink())
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND link_key_hash=$2", id, sha256Hex(key)); n != 1 {
		t.Fatal("only the key's hash is kept")
	}
	preview := w.call("GET", "/v1/invitations/"+id+"/preview?key="+url.QueryEscape(key), nil, "")
	if preview.status != 200 || preview.str("email") != "new@example.com" || preview.str("scope") != "platform" || preview.body["staff"] != true || preview.body["account_exists"] != false ||
		!strings.Contains(preview.str("gives"), "Tester") || !strings.Contains(preview.str("gives"), "Caller in Blue Door Homes") || !strings.Contains(preview.str("gives"), "an agency of your own") {
		t.Fatalf("preview: %d %v", preview.status, preview.body)
	}
	if a := w.call("GET", "/v1/admin/invitations", nil, owner); a.status != 200 {
		t.Fatalf("list: %d", a.status)
	} else if items := a.body["invitations"].([]any); len(items) != 1 || items[0].(map[string]any)["agency_name"] != "Blue Door Homes" || items[0].(map[string]any)["own_agency"] == nil {
		t.Fatalf("the list says what it gives: %v", items)
	}

	// Another account cannot use it.
	if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, other); a.status != 403 || a.str("code") != "other_address" {
		t.Fatalf("another address accepted it: %d %v", a.status, a.body)
	}
	// The person signs up inside the link (sign-up is closed otherwise) and accepts.
	made := w.call("POST", "/v1/accounts", map[string]any{"name": "Nia", "email": "new@example.com", "password": goodPassword, "birth_date": "1990-01-01",
		"terms_version": termsVersion, "invitation_id": id, "invitation_key": key}, "")
	if made.status != 201 {
		t.Fatalf("sign up inside the link: %d %v", made.status, made.body)
	}
	accepted := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, made.access())
	if accepted.status != 200 {
		t.Fatalf("accept: %d %v", accepted.status, accepted.body)
	}
	nia := w.idOf("new@example.com")
	fake.mu.Lock()
	role, placed, teams, own := fake.platform[nia], fake.members[mgmtOrg][nia], fake.teams[nia], fake.owns[nia]
	fake.mu.Unlock()
	if role != "tester" || len(placed) != 1 || placed[0] != "caller" || len(teams) != 1 || teams[0] != mgmtTeam || own == "" || accepted.str("org_id") != own {
		t.Fatalf("what they got: role %q, agency roles %v, teams %v, own agency %q (answer %v)", role, placed, teams, own, accepted.body)
	}
	if n := w.count("SELECT count(*) FROM workspace_memberships WHERE org_id=$1 AND user_id=$2 AND plan='solo' AND payment='free'", own, nia); n != 1 {
		t.Fatal("their agency has its plan")
	}
	if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, made.access()); a.status != 409 {
		t.Fatalf("used twice: %d", a.status)
	}
	if a := w.call("GET", "/v1/invitations/"+id+"/preview?key="+url.QueryEscape(key), nil, ""); a.status != 403 {
		t.Fatalf("the link after use: %d", a.status)
	}

	// An invitation that gives only an agency of their own: no place on Caller Whale's team, and its owner tells what their business is.
	alone := invite(owner, map[string]any{"email": "founder@example.com", "own_agency": map[string]any{"plan": "solo", "payment": "trial", "days": 14}})
	if alone.status != 201 || alone.str("delivery_state") != "sent" {
		t.Fatalf("an agency alone: %d %v", alone.status, alone.body)
	}
	if p := w.call("GET", "/v1/invitations/"+alone.str("id")+"/preview?key="+url.QueryEscape(w.linkKey()), nil, ""); p.status != 200 || p.body["staff"] != false || p.str("gives") != "an agency of your own (Solo, 14-day trial)" {
		t.Fatalf("its preview: %d %v", p.status, p.body)
	}
	if me := w.call("GET", "/v1/me", nil, founder); me.status != 200 || me.body["work_profile"] != nil {
		t.Fatalf("an owner to be is asked about their business: %v", me.body)
	}

	// Someone who already runs an agency is not given another; a system admin's tester invitation works, and ends after seven days.
	if a := invite(owner, map[string]any{"email": "new@example.com", "own_agency": map[string]any{"plan": "solo", "payment": "trial", "days": 14}}); a.status != 409 {
		t.Fatalf("a second agency: %d %v", a.status, a.body)
	}
	tester := invite(admin, map[string]any{"email": "tester@example.com", "role": "tester"})
	if tester.status != 201 {
		t.Fatalf("a system admin invites a tester: %d %v", tester.status, tester.body)
	}
	testerLink, _ := url.Parse(tester.str("link"))
	clock = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	if a := w.call("GET", "/v1/invitations/"+tester.str("id")+"/preview?key="+url.QueryEscape(testerLink.Query().Get("key")), nil, ""); a.status != 403 {
		t.Fatalf("an ended link: %d", a.status)
	}
}

// An open link is made without an email address, for someone whose address the sender does not have. Its sender opening it (or
// someone it cannot give its access to) never uses it; the first person who can use it claims it, signed in or signing up inside
// it, and then it is theirs alone. It lasts a day until claimed.
func TestAnOpenLinkIsClaimedOnceByWhoeverOpensItFirst(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	admin := w.stepped("admin@example.com").access()
	member := w.confirmed("member@example.com").access()
	w.s.cfg.publicSignup = false
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.platform[w.idOf("admin@example.com")] = "system_admin"
	fake.owns[w.idOf("owner@example.com")] = mgmtOrg
	fake.mu.Unlock()
	keyOf := func(a answer) string {
		link, err := url.Parse(a.str("link"))
		if err != nil {
			t.Fatal(err)
		}
		return link.Query().Get("key")
	}
	claim := func(token, id, key string) answer {
		return w.call("POST", "/v1/me/invitations/"+id+"/claim", map[string]any{"key": key}, token)
	}

	sent := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester", "agency_roles": []string{"caller"}, "agency_team_ids": []string{mgmtTeam}}, owner)
	if sent.status != 201 || sent.str("delivery_state") != "link" || keyOf(sent) == "" {
		t.Fatalf("an open link: %d %v", sent.status, sent.body)
	}
	if expires := int64(sent.body["expires_at"].(float64)); expires > now()+openLinkSeconds+60 || expires < now()+openLinkSeconds-60 {
		t.Fatalf("it lasts a day: %d", expires-now())
	}
	id, key := sent.str("id"), keyOf(sent)
	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester"}, owner); a.status != 201 {
		t.Fatalf("any number of open links may wait: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester"}, admin); a.status != 201 {
		t.Fatalf("a system admin makes an open tester link: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "system_admin"}, admin); a.status != 403 {
		t.Fatalf("but only for testers: %d %v", a.status, a.body)
	}
	if p := w.call("GET", "/v1/invitations/"+id+"/preview?key="+url.QueryEscape(key), nil, ""); p.status != 200 || p.body["open"] != true || p.str("email") != "" || p.body["account_exists"] != false || p.body["expires_at"] == nil {
		t.Fatalf("preview: %d %v", p.status, p.body)
	}
	// Its sender opening it, or staff it cannot be given to, does not use it.
	if a := claim(owner, id, key); a.status != 409 || a.str("code") != "own_link" {
		t.Fatalf("its sender: %d %v", a.status, a.body)
	}
	if a := claim(admin, id, key); a.status != 409 || a.str("code") != "not_needed" || !strings.Contains(a.str("error"), "You are already on Caller Whale's team") {
		t.Fatalf("someone with a platform role: %d %v", a.status, a.body)
	}
	// Someone who runs an agency opens a link that gives one: told so in words meant for them, and the link still works.
	gift := w.call("POST", "/v1/admin/invitations", map[string]any{"own_agency": map[string]any{"plan": "solo", "payment": "free", "months": 1, "role": "solo"}}, owner)
	if gift.status != 201 {
		t.Fatalf("an open link for an agency: %d %v", gift.status, gift.body)
	}
	fake.mu.Lock()
	fake.owns[w.idOf("member@example.com")] = "77777777-7777-4777-8777-777777777777"
	fake.mu.Unlock()
	if a := claim(member, gift.str("id"), keyOf(gift)); a.status != 409 || a.str("code") != "not_needed" || !strings.HasPrefix(a.str("error"), "You already run an agency") {
		t.Fatalf("someone who runs an agency: %d %v", a.status, a.body)
	}
	fake.mu.Lock()
	delete(fake.owns, w.idOf("member@example.com"))
	fake.mu.Unlock()
	if p := w.call("GET", "/v1/invitations/"+gift.str("id")+"/preview?key="+url.QueryEscape(keyOf(gift)), nil, ""); p.status != 200 || p.str("gives") != "an agency of your own (Solo, free for 1 month)" {
		t.Fatalf("the link after it was not used: %d %v", p.status, p.body)
	}
	if a := claim(member, id, "wrong"); a.status != 403 {
		t.Fatalf("the wrong key: %d %v", a.status, a.body)
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND email='' AND link_key_hash IS NOT NULL", id); n != 1 {
		t.Fatal("still open")
	}

	// Someone new signs up inside it (sign-up is closed otherwise) with their own address: it is theirs, and nobody else's.
	made := w.call("POST", "/v1/accounts", map[string]any{"name": "Omar", "email": "omar@example.com", "password": goodPassword, "birth_date": "1990-01-01",
		"terms_version": termsVersion, "invitation_id": id, "invitation_key": key}, "")
	if made.status != 201 {
		t.Fatalf("sign up inside the open link: %d %v", made.status, made.body)
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND email='omar@example.com' AND claimed_at IS NOT NULL AND link_key_hash IS NULL AND expires_at>$2", id, now()+6*86400); n != 1 {
		t.Fatal("claimed, its key used up, and seven days from now")
	}
	if p := w.call("GET", "/v1/invitations/"+id+"/preview?key="+url.QueryEscape(key), nil, ""); p.status != 403 {
		t.Fatalf("the link after it was claimed: %d", p.status)
	}
	if a := claim(member, id, key); a.status != 410 || a.str("code") != "used" {
		t.Fatalf("someone else after it was claimed: %d %v", a.status, a.body)
	}
	if a := claim(made.access(), id, key); a.status != 200 || a.body["claimed"] != true {
		t.Fatalf("its claimer opening it again: %d %v", a.status, a.body)
	}
	// The link did not prove the address: it is confirmed first, then accepting gives the access.
	if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, made.access()); a.status != 403 || a.str("code") != "email_unverified" {
		t.Fatalf("before the address is confirmed: %d %v", a.status, a.body)
	}
	token := strings.TrimPrefix(w.mail.links[len(w.mail.links)-1], "http://landing.example/verify?token=")
	if a := w.call("POST", "/v1/email/verify", map[string]any{"token": token}, ""); a.status != 200 {
		t.Fatalf("confirm: %d", a.status)
	}
	omar := w.call("POST", "/v1/sessions/refresh", map[string]any{"refresh_token": made.refresh()}, "").access()
	if a := w.call("GET", "/v1/me/invitations", nil, omar); a.status != 200 || len(a.body["invitations"].([]any)) != 1 || a.body["invitations"].([]any)[0].(map[string]any)["claimed_at"] == nil {
		t.Fatalf("their invitation, marked claimed: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, omar); a.status != 200 {
		t.Fatalf("accept: %d %v", a.status, a.body)
	}
	fake.mu.Lock()
	role, placed := fake.platform[w.idOf("omar@example.com")], fake.members[mgmtOrg][w.idOf("omar@example.com")]
	fake.mu.Unlock()
	if role != "tester" || len(placed) != 1 || placed[0] != "caller" {
		t.Fatalf("what they got: %q %v", role, placed)
	}

	// Someone already signed in, with a confirmed address, claims another open link and accepts it at once.
	second := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester"}, owner)
	if a := claim(member, second.str("id"), keyOf(second)); a.status != 200 || a.body["claimed"] != true {
		t.Fatalf("claim while signed in: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/me/invitations/"+second.str("id")+"/accept", nil, member); a.status != 200 {
		t.Fatalf("accept the claimed link: %d %v", a.status, a.body)
	}
	// Its sender sees who claimed it; an email invitation is left as it is by a claim.
	if a := w.call("GET", "/v1/admin/invitations", nil, owner); a.status != 200 {
		t.Fatalf("list: %d", a.status)
	}
	bound := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "bound@example.com", "role": "tester"}, owner)
	if a := claim(member, bound.str("id"), keyOf(bound)); a.status != 200 || a.body["claimed"] != false {
		t.Fatalf("an email invitation: %d %v", a.status, a.body)
	}

	// Unclaimed, it ends after a day.
	third := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester"}, owner)
	clock = func() time.Time { return time.Now().Add(25 * time.Hour) }
	if p := w.call("GET", "/v1/invitations/"+third.str("id")+"/preview?key="+url.QueryEscape(keyOf(third)), nil, ""); p.status != 403 {
		t.Fatalf("an open link after a day: %d", p.status)
	}
}

// A link can carry a name its sender chose instead of the random one. An open link's name ends in six random characters; a named link's preview shows the address masked (a name can be guessed); signing
// up inside a named link does not confirm the address (a name can be guessed). One waiting invitation per name.
func TestANamedLinkCarriesItsName(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	w.s.cfg.publicSignup = false
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.mu.Unlock()

	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "x@example.com", "role": "tester", "link_name": "ab"}, owner); a.status != 400 {
		t.Fatalf("a name too short: %d %v", a.status, a.body)
	}
	sent := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "rana@example.com", "role": "tester", "link_name": "Rana the Smartest!"}, owner)
	if sent.status != 201 || !strings.HasSuffix(sent.str("link"), "/dashboard?invitation=rana-the-smartest") {
		t.Fatalf("a named link: %d %v", sent.status, sent.body)
	}
	if w.lastLink() != sent.str("link") {
		t.Fatalf("the email carries the named link: %s", w.lastLink())
	}
	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "other@example.com", "role": "tester", "link_name": "rana the smartest"}, owner); a.status != 409 {
		t.Fatalf("the same name twice: %d %v", a.status, a.body)
	}
	p := w.call("GET", "/v1/invitations/rana-the-smartest/preview?key=rana-the-smartest", nil, "")
	if p.status != 200 || p.str("id") != sent.str("id") || p.body["named"] != true || p.str("email") != maskEmail("rana@example.com") || p.body["email_hidden"] != true {
		t.Fatalf("preview by name: %d %v", p.status, p.body)
	}
	if a := w.call("GET", "/v1/invitations/rana-the-smartest/preview?key=wrong", nil, ""); a.status != 403 {
		t.Fatalf("the name is the key: %d", a.status)
	}
	made := w.call("POST", "/v1/accounts", map[string]any{"name": "Rana", "email": "rana@example.com", "password": goodPassword, "birth_date": "1990-01-01",
		"terms_version": termsVersion, "invitation_id": sent.str("id"), "invitation_key": "rana-the-smartest"}, "")
	if made.status != 201 {
		t.Fatalf("sign up inside the named link: %d %v", made.status, made.body)
	}
	if n := w.count("SELECT count(*) FROM users WHERE email='rana@example.com' AND email_verified_at IS NULL"); n != 1 {
		t.Fatal("a named link does not confirm the address")
	}

	// An open link's name cannot be guessed; withdrawing an invitation frees its name.
	open := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester", "link_name": "team tester"}, owner)
	link, _ := url.Parse(open.str("link"))
	name := link.Query().Get("invitation")
	if open.status != 201 || !strings.HasPrefix(name, "team-tester.") || len(name) != len("team-tester.")+openLinkSuffixLength {
		t.Fatalf("an open named link: %d %v", open.status, open.body)
	}
	if p := w.call("GET", "/v1/invitations/"+url.QueryEscape(name)+"/preview?key="+url.QueryEscape(name), nil, ""); p.status != 200 || p.body["open"] != true {
		t.Fatalf("preview of the open named link: %d %v", p.status, p.body)
	}
	// Signing up inside it by its name, as its address carries it, claims it: nobody else can use it after (CRM-44 review).
	if made := w.call("POST", "/v1/accounts", map[string]any{"name": "Tess", "email": "tess@example.com", "password": goodPassword, "birth_date": "1990-01-01",
		"terms_version": termsVersion, "invitation_id": name, "invitation_key": name}, ""); made.status != 201 {
		t.Fatalf("sign up inside the open named link: %d %v", made.status, made.body)
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND email='tess@example.com' AND link_key_hash IS NULL", open.str("id")); n != 1 {
		t.Fatal("signing up inside an open named link by its name did not claim it")
	}
	pending := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "sam@example.com", "role": "tester", "link_name": "sam"}, owner)
	if a := w.call("DELETE", "/v1/invitations/"+pending.str("id"), nil, owner); a.status != 200 {
		t.Fatalf("withdraw: %d %v", a.status, a.body)
	}
	// A withdrawn invitation is gone: its link no longer opens and the list no longer shows it.
	if a := w.call("GET", "/v1/invitations/sam/preview?key=sam", nil, ""); a.status != 403 {
		t.Fatalf("a withdrawn link still opens: %d %v", a.status, a.body)
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND (link_key_hash IS NOT NULL OR link_name IS NOT NULL)", pending.str("id")); n != 0 {
		t.Fatal("a withdrawn invitation keeps its link key")
	}
	if list := w.call("GET", "/v1/admin/invitations", nil, owner); list.status != 200 || strings.Contains(mustJSON(list.body), pending.str("id")) {
		t.Fatalf("a withdrawn invitation is still listed: %d %v", list.status, list.body)
	}
	// The access history has what was done, newest first, with who did it.
	history := w.call("GET", "/v1/admin/access-log", nil, owner)
	seen := mustJSON(history.body)
	if history.status != 200 || !strings.Contains(seen, `"invitation.withdrawn"`) || !strings.Contains(seen, `"invitation.sent"`) || !strings.Contains(seen, "sam@example.com") {
		t.Fatalf("the access history: %d %v", history.status, history.body)
	}
	if w.count("SELECT count(*) FROM access_log WHERE scope='platform' AND action='invitation.withdrawn' AND actor_id=$1", w.idOf("owner@example.com")) != 1 {
		t.Fatal("the withdrawal is not recorded against the owner")
	}
	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "sam2@example.com", "role": "tester", "link_name": "sam"}, owner); a.status != 201 {
		t.Fatalf("a freed name: %d %v", a.status, a.body)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
