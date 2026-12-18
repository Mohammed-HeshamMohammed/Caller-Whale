package main

import (
	"net/http"
	"testing"
	"time"
)

func TestDebtsAreSettledFromTheirPayments(t *testing.T) {
	d := debtItem{AmountMinor: 100000, Due: "2026-12-01", Payments: []debtPayment{{AmountMinor: 30000}, {AmountMinor: 20000}}}
	d.settle("2026-12-18")
	if d.PaidMinor != 50000 || d.LeftMinor != 50000 || d.Status != "overdue" {
		t.Fatalf("past its due day: %+v", d)
	}
	d.settle("2026-11-30")
	if d.Status != "open" {
		t.Fatalf("before its due day: %s", d.Status)
	}
	d.Due = ""
	d.settle("2030-01-01")
	if d.Status != "open" {
		t.Fatalf("with no due day: %s", d.Status)
	}
	d.Payments = append(d.Payments, debtPayment{AmountMinor: 50000})
	d.Due = "2026-12-01"
	d.settle("2026-12-18")
	if d.LeftMinor != 0 || d.Status != "paid" {
		t.Fatalf("paid in full: %+v", d)
	}
}

func TestDebtPaymentsShowOnTheirOwnLinesAndLeaveWhatIsLeftAlone(t *testing.T) {
	out := moneyAnswer{Currency: "USD", Months: []monthMoney{{Month: "2026-11", Left: 5000}, {Month: "2026-12", Left: 7000}}}
	debts := []debtItem{
		{Direction: "we_owe", Currency: "USD", Payments: []debtPayment{{AmountMinor: 1000, Day: "2026-11-03"}, {AmountMinor: 2000, Day: "2026-12-10"}}},
		{Direction: "owed_to_us", Currency: "USD", Payments: []debtPayment{{AmountMinor: 400, Day: "2026-12-01"}}},
		{Direction: "we_owe", Currency: "EUR", Payments: []debtPayment{{AmountMinor: 9999, Day: "2026-12-02"}}}, // no rate: left out
		{Direction: "we_owe", Currency: "USD", Payments: []debtPayment{{AmountMinor: 777, Day: "2025-12-02"}}},  // a year before: not shown
	}
	debtPaymentsByMonth(&out, debts, nil)
	nov, dec := out.Months[0], out.Months[1]
	if nov.DebtPaid != 1000 || nov.DebtReceived != 0 || dec.DebtPaid != 2000 || dec.DebtReceived != 400 {
		t.Fatalf("months %+v", out.Months)
	}
	if nov.Left != 5000 || dec.Left != 7000 {
		t.Fatalf("what is left changed: %+v", out.Months)
	}
}

// The owner keeps debts with a person or someone outside, pays them off and sees what is left; support sees none of it.
func TestDebtsAreKeptAndPaidOff(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support"})
	owner, support := token["owner@example.com"], token["support@example.com"]
	today := time.Unix(now(), 0).UTC().Format("2006-01-02")
	debt := func(change map[string]any) map[string]any {
		body := map[string]any{"direction": "we_owe", "party_name": "City Bank", "reason": "Loan for the first servers", "amount_minor": 100000, "currency": "usd", "started": today}
		for key, value := range change {
			body[key] = value
		}
		return body
	}
	for name, change := range map[string]map[string]any{"another direction": {"direction": "sideways"}, "no reason": {"reason": " "}, "no one": {"party_name": ""},
		"a future start": {"started": "2999-01-01"}, "due before it started": {"due": "2001-01-01"}, "nothing owed": {"amount_minor": 0}, "a person with no account": {"person_id": "6f1c5f1e-0000-4000-8000-000000000000"}} {
		if a := w.call("POST", "/v1/admin/debts", debt(change), owner); a.status != http.StatusBadRequest {
			t.Errorf("%s: %d %v", name, a.status, a.body)
		}
	}
	if a := w.call("POST", "/v1/admin/debts", debt(nil), support); a.status != http.StatusForbidden {
		t.Errorf("support adds: %d", a.status)
	}
	bank := w.call("POST", "/v1/admin/debts", debt(nil), owner)
	if bank.status != http.StatusCreated || bank.body["status"] != "open" || bank.body["currency"] != "USD" {
		t.Fatalf("%d %v", bank.status, bank.body)
	}
	// An advance to a staff member: the name comes from their account, whatever was typed.
	advance := w.call("POST", "/v1/admin/debts", debt(map[string]any{"direction": "owed_to_us", "person_id": w.idOf("support@example.com"), "party_name": "typed", "reason": "Pay advance", "amount_minor": 20000}), owner)
	if advance.status != http.StatusCreated || advance.str("party_name") == "typed" || advance.str("party_name") == "" {
		t.Fatalf("%d %v", advance.status, advance.body)
	}
	pay := func(id string, amount int, token string) answer {
		return w.call("POST", "/v1/admin/debts/"+id+"/payments", map[string]any{"amount_minor": amount, "day": today}, token)
	}
	if a := pay(bank.str("id"), 100001, owner); a.status != http.StatusBadRequest {
		t.Errorf("more than is left: %d", a.status)
	}
	if a := pay(bank.str("id"), 40000, support); a.status != http.StatusForbidden {
		t.Errorf("support pays: %d", a.status)
	}
	first := pay(bank.str("id"), 40000, owner)
	if first.status != http.StatusCreated {
		t.Fatalf("%d %v", first.status, first.body)
	}
	if a := pay(advance.str("id"), 20000, owner); a.status != http.StatusCreated {
		t.Fatalf("%d %v", a.status, a.body)
	}
	if a := pay(advance.str("id"), 1, owner); a.status != http.StatusBadRequest {
		t.Errorf("paid already: %d", a.status)
	}
	if a := w.call("GET", "/v1/admin/debts", nil, support); a.status != http.StatusForbidden {
		t.Errorf("support reads: %d", a.status)
	}
	list := w.call("GET", "/v1/admin/debts", nil, owner)
	debts, _ := list.body["debts"].([]any)
	if list.status != 200 || len(debts) != 2 {
		t.Fatalf("%d %v", list.status, list.body)
	}
	byID := map[string]map[string]any{} // both may be added in the same second, so the list's order is not fixed
	for _, d := range debts {
		byID[d.(map[string]any)["id"].(string)] = d.(map[string]any)
	}
	if d := byID[bank.str("id")]; d["paid_minor"] != 40000.0 || d["left_minor"] != 60000.0 || d["status"] != "open" {
		t.Errorf("the loan: %v", d)
	}
	if d := byID[advance.str("id")]; d["status"] != "paid" {
		t.Errorf("the advance: %v", d)
	}
	// This month shows the payments on their own lines.
	money, _ := w.call("GET", "/v1/admin/costs", nil, owner).body["money"].(map[string]any)
	months, _ := money["months"].([]any)
	if m := months[len(months)-1].(map[string]any); m["debt_paid_minor"] != 40000.0 || m["debt_received_minor"] != 20000.0 || m["left_minor"] != 0.0 {
		t.Errorf("this month: %v", m)
	}
	if a := w.call("DELETE", "/v1/admin/debts/"+bank.str("id")+"/payments/"+first.str("id"), nil, owner); a.status != 200 || w.count("SELECT count(*) FROM platform_debt_payments") != 1 {
		t.Errorf("remove a payment: %d", a.status)
	}
	if a := w.call("DELETE", "/v1/admin/debts/"+advance.str("id"), nil, owner); a.status != 200 || w.count("SELECT count(*) FROM platform_debt_payments") != 0 {
		t.Errorf("remove a debt and its payments: %d", a.status)
	}
	for _, action := range []string{"staff.debt_added", "staff.debt_paid", "staff.debt_payment_removed", "staff.debt_removed"} {
		if a := w.call("GET", "/v1/admin/access-log?action="+action, nil, owner); len(a.body["entries"].([]any)) == 0 {
			t.Errorf("%s in the history: %d %v", action, a.status, a.body)
		}
	}
}
