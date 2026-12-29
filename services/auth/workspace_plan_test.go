package main

import "testing"

func TestAMemberSeesThePlanAndUsageAndNothingElse(t *testing.T) {
	raw := map[string]any{
		"org_id": "11111111-1111-1111-1111-111111111111", "plan": "starter", "status": "active", "period_end": "2026-12-05T00:00:00+00:00",
		"seats": float64(3), "minutes_allowed": float64(5000), "minutes_used": float64(1250), "limited": true, "payment_required": false,
		"provider_subscription_id": "sub_secret", "internal": "x",
	}
	p := planView(raw, map[string]string{"starter": "Starter"})
	if p.PlanName != "Starter" || p.Status != "active" || p.Seats != 3 || p.MinutesUsed != 1250 || p.MinutesAllowed != 5000 || !p.Limited || p.PaymentRequired {
		t.Fatalf("%+v", p)
	}
	if p.PercentUsed == nil || *p.PercentUsed != 25 {
		t.Fatalf("percent used %v", p.PercentUsed)
	}
	// With no names, the plan key is shown; with no minutes limit there is no percentage to show.
	bare := planView(map[string]any{"plan": "solo", "limited": false}, nil)
	if bare.PlanName != "solo" || bare.PercentUsed != nil {
		t.Fatalf("%+v", bare)
	}
	// A workspace with no subscription yet says so by having no plan.
	none := planView(map[string]any{"org_id": "x", "plan": nil, "limited": false, "payment_required": false}, nil)
	if none.Plan != "" || none.PlanName != "" {
		t.Fatalf("%+v", none)
	}
}

// What an agency pays for is for its own people: its owner reads the plan, a client's person and a stranger do not.
func TestAClientDoesNotReadTheAgencysPlan(t *testing.T) {
	w, fake, _ := staffWorld(t, nil)
	owner, client, both, stranger := w.confirmed("owner2@example.com"), w.confirmed("client@example.com"), w.confirmed("both@example.com"), w.confirmed("stranger@example.com")
	fake.mu.Lock()
	fake.owns[w.idOf("owner2@example.com")] = mgmtOrg
	fake.members[mgmtOrg] = map[string][]string{w.idOf("client@example.com"): {"client"}, w.idOf("both@example.com"): {"client", "caller"}}
	fake.mu.Unlock()
	for name, c := range map[string]struct {
		token string
		want  int
	}{"owner": {owner.access(), 200}, "client": {client.access(), 403}, "a client who also works there": {both.access(), 200}, "stranger": {stranger.access(), 403}} {
		if a := w.call("GET", "/v1/orgs/"+mgmtOrg+"/standing", nil, c.token); a.status != c.want {
			t.Errorf("%s: %d %v", name, a.status, a.body)
		}
	}
}
