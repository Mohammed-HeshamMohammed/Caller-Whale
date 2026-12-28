package main

import (
	"net/http"
	"testing"
	"time"
)

// Every month has what customers paid and what was entered, less what the customers cost and what runs: an entry paid once counts in its own
// month, one that repeats from its month on, and a yearly one a twelfth at a time.
func TestMoneyByMonthPutsPaymentsIncomeAndCostsTogether(t *testing.T) {
	at := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	entries := []costItem{
		{Direction: "cost", AmountMinor: 4000, Currency: "USD", Interval: "monthly", Day: "2026-10-20"},
		{Direction: "cost", AmountMinor: 12000, Currency: "USD", Interval: "yearly", CreatedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).Unix()},
		{Direction: "income", AmountMinor: 50000, Currency: "USD", Interval: "once", Day: "2026-10-03"},
		{Direction: "income", AmountMinor: 700, Currency: "EUR", Interval: "monthly", Day: "2026-11-01"}, // no rate: left out
	}
	rates := []rateItem{{Kind: "minute", RateMicros: 10000, Currency: "USD"}, {Kind: "payment_fee", PercentBP: 500, FixedMicros: 500000, Currency: "USD"}}
	u := &billingUsage{Usage: []usageRow{{Month: "2026-10", Kind: "minutes", Amount: 1000}, {Month: "2026-10", Kind: "texts", Amount: 9}, {Month: "2026-11", Kind: "minutes", Amount: 300}}}
	ai := []map[string]any{{"month": "2026-11", "cost_micros": 2500000.0}}
	got := moneyByMonth(sample(t), u, realCosts{ai: ai}, entries, rates, "USD", nil, at)
	want := []monthMoney{
		{Month: "2026-09", Customers: 30000, CustomerCosts: 1500 + 300, Left: 28200},
		{Month: "2026-10", Customers: 50000, OtherIncome: 50000, CustomerCosts: 1000 + 2500 + 450, RunningCosts: 4000, Left: 92050},
		{Month: "2026-11", Customers: 20000, CustomerCosts: 300 + 1000 + 150 + 250, RunningCosts: 5000, Left: 13300},
	}
	if len(got.Months) != len(want) || got.OtherCurrency != 1 || !got.Customers || !got.Minutes || !got.AI {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got.Months[i] != want[i] {
			t.Errorf("%s: got %+v, want %+v", want[i].Month, got.Months[i], want[i])
		}
	}
	none := moneyByMonth(nil, nil, realCosts{}, nil, nil, "USD", nil, at)
	if len(none.Months) != 1 || none.Months[0].Month != "2026-11" || none.Customers || none.Minutes || none.AI {
		t.Errorf("with nothing: %+v", none)
	}
}

// Income entered by hand adds to the overview's profit; one that has not started yet does not.
func TestIncomeAddsToTheProfit(t *testing.T) {
	at := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	f := financeFrom(sample(t), []costItem{
		{Direction: "cost", Category: "hosting", AmountMinor: 5000, Currency: "USD", Interval: "monthly"},
		{Direction: "income", Category: "services", AmountMinor: 3000, Currency: "USD", Interval: "monthly", Day: "2026-11-01"},
		{Direction: "income", Category: "other", AmountMinor: 9000, Currency: "USD", Interval: "once", Day: "2026-11-01"},
		{Direction: "income", Category: "other", AmountMinor: 8000, Currency: "USD", Interval: "monthly", Day: "2026-12-01"},
	}, nil, nil, "", at, realCosts{})
	if f.OtherIncomeMinor != 3000 || f.MonthlyCostsMinor != 5000 || f.ProfitMonthMinor != f.MRRMinor+3000-5000 || len(f.CostsByCategory) != 1 {
		t.Fatalf("%+v", f)
	}
}

func TestIncomeIsKeptBesideTheCosts(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support"})
	owner := token["owner@example.com"]
	entry := func(change map[string]any) map[string]any {
		body := map[string]any{"direction": "income", "label": "Setup work", "category": "services", "amount_minor": 25000, "currency": "usd", "interval": "once", "day": time.Unix(now(), 0).UTC().Format("2006-01-02")}
		for key, value := range change {
			body[key] = value
		}
		return body
	}
	for name, change := range map[string]map[string]any{"a cost's category": {"category": "hosting"}, "a day that is not one": {"day": "2026-02-30"}, "another direction": {"direction": "sideways"}} {
		if a := w.call("POST", "/v1/admin/costs", entry(change), owner); a.status != http.StatusBadRequest {
			t.Errorf("%s: %d %v", name, a.status, a.body)
		}
	}
	if a := w.call("POST", "/v1/admin/costs", entry(nil), token["support@example.com"]); a.status != http.StatusForbidden {
		t.Errorf("support: %d", a.status)
	}
	added := w.call("POST", "/v1/admin/costs", entry(nil), owner)
	if added.status != http.StatusCreated || added.body["direction"] != "income" {
		t.Fatalf("%d %v", added.status, added.body)
	}
	// The website before this change sends no direction: a cost.
	if a := w.call("POST", "/v1/admin/costs", map[string]any{"label": "Server", "category": "hosting", "amount_minor": 4000, "currency": "USD", "interval": "monthly"}, owner); a.status != http.StatusCreated || a.body["direction"] != "cost" {
		t.Fatalf("%d %v", a.status, a.body)
	}
	a := w.call("GET", "/v1/admin/costs", nil, owner)
	money, _ := a.body["money"].(map[string]any)
	months, _ := money["months"].([]any)
	if a.status != 200 || len(a.body["costs"].([]any)) != 2 || len(months) != 1 {
		t.Fatalf("%d %v", a.status, a.body)
	}
	if m := months[0].(map[string]any); m["other_income_minor"] != 25000.0 || m["running_costs_minor"] != 4000.0 || m["left_minor"] != 21000.0 || money["customers_counted"] != false {
		t.Errorf("this month: %v", money)
	}
	if a := w.call("DELETE", "/v1/admin/costs/"+added.str("id"), nil, owner); a.status != 200 {
		t.Errorf("remove: %d", a.status)
	}
	for _, action := range []string{"staff.income_added", "staff.income_removed"} {
		if a := w.call("GET", "/v1/admin/access-log?action="+action, nil, owner); len(a.body["entries"].([]any)) != 1 {
			t.Errorf("%s in the history: %d %v", action, a.status, a.body)
		}
	}
}
