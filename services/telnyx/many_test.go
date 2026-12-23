package telnyx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// stuckCRM takes no call report until it is opened, and remembers who each report was for.
type stuckCRM struct {
	*fakeCRM
	open    chan struct{}
	lock    sync.Mutex
	waiting int
	by      map[string]string // call -> person
}

func (c *stuckCRM) recordCall(ctx context.Context, org, user, id string, payload map[string]any) (opAnswer, error) {
	c.lock.Lock()
	c.waiting++
	c.by[id] = user
	c.lock.Unlock()
	select {
	case <-c.open:
	case <-ctx.Done():
		return opAnswer{}, ctx.Err()
	}
	return c.fakeCRM.recordCall(ctx, org, user, id, payload)
}

// Thirty people of one agency press Call at the same moment, from the same number, each from two tabs. Every one gets one call, their own
// lead in their own browser, and their own record in the CRM. While the CRM answers nobody, with all thirty calls to be saved, the
// next person still calls.
func TestThirtyPeopleCallAtOnce(t *testing.T) {
	const people = 30
	e := newEnv(t)
	crm := &stuckCRM{fakeCRM: e.crm, open: make(chan struct{}), by: map[string]string{}}
	open := sync.OnceFunc(func() { close(crm.open) })
	defer open()
	e.s.crm, e.s.cfg.noTimers, e.s.cfg.settleDelay = crm, false, 0
	e.sim.speed = 40 // each call plays by itself, all at the same time

	rules := e.s.rules.(*fakeRules)
	type person struct{ id, login, lead, phone, call string }
	all := make([]person, people+1) // the last one calls while the CRM is stuck
	for i := range all {
		p := person{id: newUUID(), login: fmt.Sprintf("login%02d", i), phone: fmt.Sprintf("+151255560%02d", i)}
		p.lead = e.addLead(p.phone)
		rules.grants[p.id+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message"}}
		if _, err := e.s.st.db.Exec(t.Context(), `INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, $2, $3)`, p.id, "cred-"+p.login, p.login); err != nil {
			t.Fatal(err)
		}
		all[i] = p
	}
	as := func(user, method, path string, body any, within time.Duration) (int, map[string]any) {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, e.ts.URL+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
			m["sub"], m["iat"], m["exp"] = user, e.now().Unix(), e.now().Add(time.Hour).Unix()
		}))
		req.Header.Set("x-callerwhale-org", e.org)
		res, err := (&http.Client{Timeout: within}).Do(req)
		if err != nil {
			return 0, map[string]any{"error": err.Error()}
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	call := func(p person) (int, map[string]any) {
		return as(p.id, "POST", "/api/v1/calls", map[string]any{"lead_id": p.lead, "scenario": "human_answered"}, 10*time.Second)
	}
	const slow = 30 * time.Second

	start := make(chan struct{})
	var wg sync.WaitGroup
	var lock sync.Mutex
	refused := 0
	for i := range people {
		for range 2 {
			wg.Go(func() {
				<-start
				status, out := call(all[i])
				lock.Lock()
				defer lock.Unlock()
				switch {
				case status == 200 && all[i].call == "":
					all[i].call = out["id"].(string)
				case status == http.StatusConflict:
					refused++
				default:
					t.Errorf("person %d: %d %v (first call %q)", i, status, out, all[i].call)
				}
			})
		}
	}
	close(start)
	wg.Wait()
	if refused != people || t.Failed() {
		t.Fatalf("%d second calls refused, want %d", refused, people)
	}

	// Each follows their call as the CRM's screen does, and says how it went when it ends.
	for i := range people {
		wg.Go(func() {
			p := all[i]
			for until := time.Now().Add(slow); ; time.Sleep(100 * time.Millisecond) {
				status, out := as(p.id, "GET", "/api/v1/calls/"+p.call, nil, slow)
				if status == 200 && out["ended_at"] != nil {
					if out["answered_at"] == nil || out["lead_id"] != p.lead {
						t.Errorf("person %d: %v", i, out)
					}
					break
				}
				if time.Now().After(until) {
					t.Errorf("person %d: the call never ended: %d %v", i, status, out)
					return
				}
			}
			if status, out := as(p.id, "POST", "/api/v1/calls/"+p.call+"/disposition", map[string]any{"outcome": "Reached"}, slow); status != 200 {
				t.Errorf("person %d: how it went: %d %v", i, status, out)
			}
		})
	}
	for until := time.Now().Add(slow); ; time.Sleep(20 * time.Millisecond) {
		crm.lock.Lock()
		n := crm.waiting
		crm.lock.Unlock()
		if n >= 4 {
			break
		}
		if time.Now().After(until) {
			t.Fatalf("only %d reports reached the CRM", n)
		}
	}
	time.Sleep(500 * time.Millisecond) // the rest have finished too, and want to be saved
	next := all[people]
	status, out := as(next.id, "POST", "/api/v1/calls", map[string]any{"lead_id": next.lead, "scenario": "human_answered"}, 4*time.Second)
	if status != 200 {
		t.Fatalf("with the CRM stuck nobody else can call: %d %v", status, out)
	}
	if status, out := as(next.id, "POST", "/api/v1/calls/"+out["id"].(string)+"/hangup", nil, 4*time.Second); status != 200 {
		t.Fatalf("hanging up: %d %v", status, out)
	}

	open()
	wg.Wait()
	for until := time.Now().Add(slow); ; time.Sleep(50 * time.Millisecond) {
		e.s.settleDue(t.Context())
		e.crm.mu.Lock()
		saved := 0
		for _, p := range all[:people] {
			if e.crm.logged[p.call] != nil {
				saved++
			}
		}
		e.crm.mu.Unlock()
		if saved == people {
			break
		}
		if time.Now().After(until) {
			t.Fatalf("%d of %d calls saved", saved, people)
		}
	}

	e.crm.mu.Lock()
	defer e.crm.mu.Unlock()
	crm.lock.Lock()
	defer crm.lock.Unlock()
	if e.crm.reports != len(e.crm.logged) {
		t.Fatalf("%d reports for %d calls", e.crm.reports, len(e.crm.logged))
	}
	e.sim.mu.Lock()
	defer e.sim.mu.Unlock()
	heard := map[string][]string{} // browser login -> the leads put through to it
	for _, c := range e.sim.calls {
		if login, ok := strings.CutSuffix(strings.TrimPrefix(c.to, "sip:"), "@sip.telnyx.com"); ok && c.parent != nil {
			heard[login] = append(heard[login], c.parent.to)
		}
	}
	for i, p := range all[:people] {
		if saved := e.crm.logged[p.call]; crm.by[p.call] != p.id || saved["lead_id"] != p.lead || saved["phone"] != p.phone || saved["outcome"] != "Reached" {
			t.Errorf("person %d: saved for %s as %v", i, crm.by[p.call], saved)
		}
		if got := heard[p.login]; len(got) != 1 || got[0] != p.phone {
			t.Errorf("person %d heard %v, not %s", i, got, p.phone)
		}
	}
}

// One person has one call at a time; a call that is over, handed on, or lost on the way does not stop the next.
func TestOnePersonHasOneCallAtATime(t *testing.T) {
	e := newEnv(t)
	call := func(want int, when string) {
		t.Helper()
		if status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": e.addLead("+15125557800")}); status != want {
			t.Fatalf("%s: %d %v", when, status, out)
		}
	}
	change := func(set string) {
		t.Helper()
		if _, err := e.s.st.db.Exec(t.Context(), `UPDATE calls SET `+set+` WHERE report_state = 'live'`); err != nil {
			t.Fatal(err)
		}
	}
	call(200, "the first")
	call(409, "while it rings")
	change(`answered_at = now(), created_at = now() - interval '1 hour'`)
	call(409, "an hour into it")
	change(`transfer_to = '+15125550111'`)
	call(200, "after handing it on")
	change(`created_at = now() - interval '2 minutes'`)
	call(200, "when the last one's end never arrived")
	change(`ended_at = now(), report_state = 'due'`)
	call(200, "after hanging up")
}
