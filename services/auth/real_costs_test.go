package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func phoneSample(t *testing.T, raw string) *phoneCosts {
	t.Helper()
	var p phoneCosts
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	return &p
}

// Calls cost what the phone company charged, in the months it is known for; the others are the minutes at the owner's price. Phone
// numbers are counted from the month an agency got them.
func TestWhatThePhoneCompanyChargedGoesBeforeThePriceOfAMinute(t *testing.T) {
	at := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	rates := []rateItem{{Kind: "minute", RateMicros: 10000, Currency: "USD"}, {Kind: "number", RateMicros: 1100000, Currency: "USD"}}
	u := &billingUsage{Usage: []usageRow{{Month: "2026-10", Kind: "minutes", Amount: 1000}, {Month: "2026-11", Kind: "minutes", Amount: 90}}}
	real := realCosts{ai: []map[string]any{{"month": "2026-11", "cost_micros": 2500000.0}}, phone: phoneSample(t, `{"costs":[
		{"org_id":"a","month":"2026-11","cost_micros":19485000},{"org_id":"b","month":"2026-11","cost_micros":5000}],
		"numbers":[{"org_id":"a","since":"2026-10","count":1},{"org_id":"b","since":"2026-11","count":2},{"org_id":"b","since":"2026-12","count":5}]}`)}
	got := moneyByMonth(nil, u, real, nil, rates, "USD", nil, at)
	if len(got.Months) != 2 || got.Months[0].CustomerCosts != 1000+110 || got.Months[1].CustomerCosts != 1949+330+250 || !got.PhoneReal || !got.Minutes {
		t.Fatalf("%+v", got)
	}
	f := financeFrom(nil, nil, rates, nil, "", at, real)
	if v := f.Variable; !v.VoipReal || v.VoipMinor != 1949 || v.NumbersMinor != 330 || v.AIMinor != 250 || v.TotalMinor != 1949+330+250 {
		t.Errorf("the overview: %+v", v)
	}
	// In another currency, at the day's rate; without a rate for it, the minutes.
	fx := &fxTable{Rates: map[string]float64{"USD": 1, "EGP": 50}}
	if v := monthCosts("2026-11", 90, 0, 0, []rateItem{{Kind: "minute", RateMicros: 500000, Currency: "EGP"}}, real, "EGP", fx); v.VoipMinor != 97450 || !v.VoipReal {
		t.Errorf("in pounds: %+v", v)
	}
	if v := monthCosts("2026-11", 90, 0, 0, []rateItem{{Kind: "minute", RateMicros: 500000, Currency: "EGP"}}, real, "EGP", nil); v.VoipMinor != 4500 || v.VoipReal {
		t.Errorf("with no exchange rate: %+v", v)
	}
	if unknown := moneyByMonth(nil, u, realCosts{}, nil, nil, "USD", nil, at); unknown.PhoneReal || unknown.Minutes || unknown.Months[0].CustomerCosts != 0 {
		t.Errorf("with neither: %+v", unknown)
	}
}

// A transfer recorded by hand carries no payment fee, and a month costs at least what customers have cost already.
func TestATransferHasNoPaymentFee(t *testing.T) {
	at := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	rates := []rateItem{{Kind: "payment_fee", PercentBP: 360, FixedMicros: 300000, Currency: "USD"}}
	real := realCosts{phone: phoneSample(t, `{"costs":[{"org_id":"a","month":"2026-12","cost_micros":21790000}],"numbers":[]}`)}
	var b billingSummary
	if f := financeFrom(&b, nil, rates, nil, "", at, real); f.VariableMonthly != 2179 || f.ProfitMonthMinor != -2179 {
		t.Errorf("with no income: %+v", f)
	}
	// Two payments of $199: one by transfer, one through Stripe.
	if err := json.Unmarshal([]byte(`{"subscriptions":[{"plan_key":"solo","name":"Solo","currency":"USD","price_minor":19900,"status":"active","workspaces":2}],
		"revenue_by_month":[{"month":"2026-12","currency":"USD","amount_minor":39800,"payments":2,"provider_minor":19900,"provider_payments":1}]}`), &b); err != nil {
		t.Fatal(err)
	}
	if f := financeFrom(&b, nil, rates, nil, "", at, real); f.Variable.FeesMinor != 746 || f.RevenueThisMonth != 39800 || f.VariableMonthly != 2179+746 {
		t.Errorf("one of two through Stripe: %+v", f)
	}
	if got := moneyByMonth(&b, nil, real, nil, rates, "USD", nil, at); got.Months[0].Customers != 39800 || got.Months[0].CustomerCosts != 2179+746 {
		t.Errorf("by month: %+v", got)
	}
}

func TestAPriceForPhoneNumbers(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	owner := token["owner@example.com"]
	if a := w.call("POST", "/v1/admin/rates", map[string]any{"label": "Telnyx number", "kind": "number", "currency": "USD"}, owner); a.status != http.StatusBadRequest {
		t.Errorf("a number for nothing: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/admin/rates", map[string]any{"label": "Telnyx number", "kind": "number", "currency": "USD", "rate_micros": 1100000}, owner); a.status != http.StatusCreated {
		t.Fatalf("%d %v", a.status, a.body)
	}
	billing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		_, _ = rw.Write([]byte(`{"usage":[],"payments":[{"org_id":"` + mgmtOrg + `","at":"2026-12-27","amount_minor":19900,"currency":"USD","status":"test","provider":"stripe"}],"past_due":[]}`))
	}))
	defer billing.Close()
	crm := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/phone-costs" || r.Header.Get("Authorization") != "Bearer crm" {
			rw.WriteHeader(503)
			return
		}
		_, _ = rw.Write([]byte(`{"currency":"USD","costs":[{"org_id":"` + mgmtOrg + `","month":"2026-12","cost_micros":19485000}],"numbers":[{"org_id":"` + mgmtOrg + `","since":"2026-12","count":1}]}`))
	}))
	defer crm.Close()
	w.s.cfg.billingURL, w.s.cfg.billingToken, w.s.cfg.crmURL, w.s.cfg.crmAgencyDataToken = billing.URL, "token", crm.URL, "crm"
	a := w.call("GET", "/v1/admin/usage", nil, owner)
	costs, _ := a.body["phone_costs"].([]any)
	numbers, _ := a.body["phone_numbers"].([]any)
	if a.status != 200 || a.body["phone_counted"] != true || a.body["ai_counted"] != false || a.body["number_micros"] != 1100000.0 || len(costs) != 1 || costs[0].(map[string]any)["cost_micros"] != 19485000.0 || len(numbers) != 1 {
		t.Fatalf("%d %v", a.status, a.body)
	}
	for _, m := range a.body["moves"].([]any) {
		if m.(map[string]any)["total_minor"] != 0.0 {
			t.Errorf("a payment in test mode is money: %v", m)
		}
	}
}
