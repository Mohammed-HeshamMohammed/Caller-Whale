package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river"
)

// wholeNumber finds one of this test's numbers however it is written: 555 alone is also in one random id out of a hundred.
var wholeNumber = regexp.MustCompile(`555\D{0,2}01(41|42|99)`)

// Whoever uploads a list or gives leads says whether agents see the whole numbers (D449), and a number that is hidden is hidden everywhere:
// among the lead's other phones, in a name that is the number, and from a search that tries it digit by digit. People are told of leads
// given to them, and a lead's history tells who gave it and which list it came from.
func TestWhoeverGivesLeadsSaysWhoSeesTheNumber(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamT, dave = "aaaaaaaa-0000-4000-8000-000000000101", "44444444-4444-4444-8444-444444444444"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "assign", "call", "import"}, Roles: []string{"manager"}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: dave, Roles: []string{"manager"}, TeamIDs: []string{teamT}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}}}
	for user, role := range map[string]string{dave: "manager", bob: "caller"} {
		e.rules.people_[user] = peopleReply{UserID: user, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{role}}}}
	}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)
	var mu sync.Mutex
	var notices []map[string]any
	e.s.noticer = func(_ context.Context, n map[string]any) error {
		mu.Lock()
		defer mu.Unlock()
		notices = append(notices, n)
		return nil
	}
	told := func(text string) map[string]any {
		t.Helper()
		for range 100 {
			mu.Lock()
			for _, n := range notices {
				if n["text"] == text {
					mu.Unlock()
					return n
				}
			}
			mu.Unlock()
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("nobody was told %q: %v", text, notices)
		return nil
	}

	// A list the team's lead uploads, whose agents may see the numbers of; one row has no name, one names a second phone.
	var job string
	if err := e.admin.QueryRow(ctx, `INSERT INTO importing.jobs (org_id, user_id, team_id, name, filename, size, chunk_size, total_chunks, status, kind, columns)
		VALUES ($1, $2, $3, 'Austin owners', 'a.csv', 10, 10, 1, 'ready', 'lead_list', '[]') RETURNING id::text`, orgA, dave, teamT).Scan(&job); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO importing.rows (job_id, row_no, fp, cells, name, phone, contacts, state) VALUES
		($1, 1, '\x0301', '{}', '', '(512) 555-0141', '{"phones": [{"number": "(512) 555-0141", "type": "mobile"}, {"number": "(512) 555-0199", "type": "landline"}]}', 'clean'),
		($1, 2, '\x0302', '{}', 'Kim Seller', '(512) 555-0142', '{}', 'clean')`, job); err != nil {
		t.Fatal(err)
	}
	if status, out := e.call(dave, orgA, "POST", "/api/v1/imports/"+job+"/merge", map[string]any{"show_number": "yes"}); status != 400 {
		t.Fatalf("a choice that is none: %d %v", status, out)
	}
	if status, out := e.call(dave, orgA, "POST", "/api/v1/imports/"+job+"/merge", map[string]any{"show_number": true}); status != 200 {
		t.Fatalf("adding the list: %d %v", status, out)
	}
	leads := map[string]string{} // by the last digits
	for range 150 {
		rows, err := e.admin.Query(ctx, `SELECT right(phone, 4), id::text FROM crm.leads WHERE org_id = $1 AND source = 'Import' AND show_number`, orgA)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var tail, id string
			_ = rows.Scan(&tail, &id)
			leads[tail] = id
		}
		rows.Close()
		if len(leads) == 2 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(leads) != 2 {
		t.Fatalf("the list's leads, shown whole: %v", leads)
	}
	unnamed, kim := leads["0141"], leads["0142"]

	give := func(user string, body map[string]any) {
		t.Helper()
		status, run := e.call(user, orgA, "POST", "/api/v1/assignments", body)
		for i := 0; i < 200 && status == 200 && run["status"] == "running"; i++ {
			time.Sleep(50 * time.Millisecond)
			_, run = e.call(user, orgA, "GET", "/api/v1/assignments/"+run["id"].(string), nil)
		}
		if status != 200 || run["status"] != "done" {
			t.Fatalf("giving leads: %d %v", status, run)
		}
	}
	both := map[string]any{"ids": []string{unnamed, kim}}
	page := func(user, lead string) string {
		_, out := e.call(user, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil)
		return fmt.Sprint(out)
	}
	// Given without a choice they stay as the uploader set them; then hidden by whoever gives them; then shown again.
	give(dave, map[string]any{"selection": both, "to": []string{bob}})
	if saw := page(bob, unnamed); !strings.Contains(saw, "(512) 555-0141") || !strings.Contains(saw, "555-0199") {
		t.Fatalf("the uploader shows the numbers: %s", saw)
	}
	if n := told("2 leads were given to you."); fmt.Sprint(n["user_ids"], n["category"], n["org_id"], n["kind"]) != fmt.Sprint([]string{bob}, "work", orgA, "lead.assigned") {
		t.Fatalf("the agent is told: %v", n)
	}
	give(dave, map[string]any{"selection": both, "to": []string{bob}, "show_number": false})
	hidden := func(when string) {
		t.Helper()
		_, snap := e.call(bob, orgA, "GET", "/sync/snapshot", nil)
		for _, saw := range []string{page(bob, unnamed), page(bob, kim), fmt.Sprint(snap)} {
			if wholeNumber.MatchString(saw) || !strings.Contains(saw, "••• 014") {
				t.Fatalf("%s, the agent sees a whole number: %s", when, saw)
			}
		}
	}
	hidden("hidden by the giver")
	if saw := page(bob, unnamed); !strings.Contains(saw, "••• 0199") || !strings.Contains(saw, "name:••• 0141") {
		t.Fatalf("a second phone and a name that is the number are masked too: %s", saw)
	}
	if saw := page(dave, unnamed); !strings.Contains(saw, "(512) 555-0141") {
		t.Fatalf("the team's lead always sees them: %s", saw)
	}
	// Hiding a number is only for the eyes: the dialer still gets the whole one to call and text, the lead calling back is known and rings the
	// agent, and the call is kept with the whole number.
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	dialer := func(path string, body map[string]any) map[string]any {
		t.Helper()
		body["org_id"], body["user_id"] = orgA, bob
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/"+path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	if l := dialer("lead", map[string]any{"lead_id": unnamed}); l["phone"] != "(512) 555-0141" || l["may_call"] != true || l["phone_shown"] != "••• 0141" || l["name"] != "••• 0141" {
		t.Fatalf("the dialer calls the whole number of a lead whose number is hidden: %v", l)
	}
	if who := dialer("caller", map[string]any{"phone": "+15125550142"}); who["found"] != true || who["lead_id"] != kim || who["assignee_id"] != bob || who["name"] != "Kim Seller" || who["phone_shown"] != "••• 0142" {
		t.Fatalf("the lead calls back: %v", who)
	}
	e.want(dialer("calls", map[string]any{"operation_id": newID(t), "payload": map[string]any{"lead_id": kim, "outcome": "Voicemail", "phone": "+15125550142"}}), "applied")
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": kim, "outcome": "No answer", "phone": "••• 0142"}), "applied")
	var whole int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.call_events WHERE lead_id = $1 AND crm.phone_key(phone) = crm.phone_key('(512) 555-0142')`, kim).Scan(&whole); err != nil || whole != 2 {
		t.Fatalf("both calls are kept with the whole number: %d %v", whole, err)
	}
	hidden("after calls were logged")

	// The choice for the lead comes before the team's setting.
	e.call(alice, orgA, "PUT", "/api/v1/teams/"+teamT+"/full-numbers", map[string]any{"on": true})
	hidden("hidden for these leads in a team that sees whole numbers")
	found := func(user, term string) int {
		t.Helper()
		status, out := e.call(user, orgA, "GET", "/api/v1/leads/search?q="+term, nil)
		if status != 200 {
			t.Fatalf("search %q: %d %v", term, status, out)
		}
		return len(out["leads"].([]any))
	}
	// A search does not tell the hidden digits: only the four the agent sees, or the whole number, which they then have.
	for term, want := range map[string]int{"0142": 1, "512-555": 0, "5550142": 0, "51255": 0, "512-555-0142": 1, "Kim": 1, "014": 2} {
		if n := found(bob, term); n != want {
			t.Fatalf("the agent searches %q: %d leads, want %d", term, n, want)
		}
	}
	if n := found(dave, "512-555"); n != 2 {
		t.Fatalf("the team's lead searches by any part: %d", n)
	}
	// One lead: whoever gives leads changes it on the lead's page, the agent does not.
	show := func(user string, value any) map[string]any {
		return e.op(user, orgA, "lead.update", map[string]any{"id": kim, "changes": map[string]any{"show_number": value}})
	}
	if out := show(bob, true); out["status"] != "rejected" {
		t.Fatalf("an agent shows themself the number: %v", out)
	}
	e.want(show(dave, true), "applied")
	if saw := page(bob, kim); !strings.Contains(saw, "(512) 555-0142") {
		t.Fatalf("shown for one lead: %s", saw)
	}
	if n := found(bob, "555-0142"); n != 1 {
		t.Fatalf("a shown number is searched by any part: %d", n)
	}
	e.want(show(dave, nil), "applied")
	if saw := page(bob, kim); !strings.Contains(saw, "(512) 555-0142") {
		t.Fatalf("back to the team's setting, which shows them: %s", saw)
	}

	// One lead given by hand is told too, and what one gives oneself is not.
	e.want(e.op(dave, orgA, "lead.assign", map[string]any{"ids": []string{kim}, "assignee_id": dave}), "applied")
	e.want(e.op(dave, orgA, "lead.assign", map[string]any{"ids": []string{kim}, "assignee_id": bob}), "applied")
	if n := told("A lead was given to you."); fmt.Sprint(n["user_ids"], n["link"]) != fmt.Sprint([]string{bob}, "work/leads/"+kim) {
		t.Fatalf("one lead: %v", n)
	}
	mu.Lock()
	for _, n := range notices {
		if fmt.Sprint(n["user_ids"]) == fmt.Sprint([]string{dave}) {
			t.Errorf("the giver is told of what they did: %v", n)
		}
	}
	mu.Unlock()

	// The history: the list it came from, and each time it changed hands (not being given again to who had it).
	_, out := e.call(bob, orgA, "GET", "/api/v1/leads/"+kim+"/history", nil)
	said := []string{}
	for _, item := range out["events"].([]any) {
		ev := item.(map[string]any)
		said = append(said, fmt.Sprint(ev["action"], " ", ev["now"], " by ", ev["actor_id"]))
	}
	all := strings.Join(said, "\n")
	if strings.Count(all, "lead.assigned map[assignee_id:"+bob+"] by "+dave) != 2 || !strings.HasSuffix(all, "lead.imported map[list:Austin owners] by "+dave) || wholeNumber.MatchString(all) {
		t.Fatalf("the lead's history:\n%s", all)
	}
	// An agent does not change what the team lead wrote on their lead; the team lead does change theirs.
	noted := e.want(e.op(dave, orgA, "note.add", map[string]any{"lead_id": kim, "body": "Offer 200"}), "applied")
	theirs := e.want(e.op(bob, orgA, "note.add", map[string]any{"lead_id": kim, "body": "Called"}), "applied")
	for _, kind := range []string{"note.edit", "note.delete"} {
		if out := e.op(bob, orgA, kind, map[string]any{"id": noted["id"], "body": "Offer 300"}); out["status"] != "rejected" {
			t.Fatalf("an agent changes the team lead's note with %s: %v", kind, out)
		}
	}
	e.want(e.op(bob, orgA, "note.edit", map[string]any{"id": theirs["id"], "body": "Called twice"}), "applied")
	e.want(e.op(dave, orgA, "note.edit", map[string]any{"id": theirs["id"], "body": "Called three times"}), "applied")
}

// Leads are given in bulk by crm-merge, which has no address for the notification service: the notice goes through the job queue, and
// crm-outbox, which has it, sends it.
func TestANoticeFromAContainerWithoutTheNotificationService(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.seed()
	merge := &server{cfg: config{}, st: e.s.st, now: time.Now}
	if err := merge.startJobs(ctx, nil); err != nil { // adds jobs, works none
		t.Fatal(err)
	}
	merge.tellGiven(ctx, scope{orgID: orgA, userID: alice}, map[string]int64{bob: 2, alice: 1}, "", "e1000000-0000-4000-8000-000000000001")

	var queue string
	var raw []byte
	if err := e.admin.QueryRow(ctx, `SELECT queue, args FROM crm.river_job WHERE kind = 'notice'`).Scan(&queue, &raw); err != nil {
		t.Fatalf("no notice was queued: %v", err)
	}
	var args noticeArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatal(err)
	}
	if queue != queueOutbox || args.Notice["text"] != "2 leads were given to you." || fmt.Sprint(args.Notice["user_ids"]) != "["+bob+"]" {
		t.Fatalf("queued for %s: %v", queue, args.Notice)
	}

	answer, got := http.StatusOK, map[string]any{}
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/notices" || r.Header.Get("Authorization") != "Bearer notice-token" {
			t.Errorf("asked %s with %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(answer)
	}))
	defer service.Close()
	outbox := &noticeWorker{s: &server{cfg: config{notifyMailURL: service.URL, notifyMailToken: "notice-token"}}}
	if err := outbox.Work(ctx, &river.Job[noticeArgs]{Args: args}); err != nil || got["text"] != "2 leads were given to you." || got["org_id"] != orgA {
		t.Fatalf("sent %v, %v", got, err)
	}
	answer = http.StatusServiceUnavailable
	if err := outbox.Work(ctx, &river.Job[noticeArgs]{Args: args}); err == nil {
		t.Fatal("a notice the service did not take is not tried again")
	}
}
