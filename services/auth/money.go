package main

// Money in and out by month, for the owner and cofounders: what customers paid (billing), the income and costs the owner enters, and what
// the customers cost (call minutes, storage, payment fees and the AI). "Usage and money" and "Costs and income" both show this one answer.

import (
	"context"
	"log"
	"math"
	"sync"
	"time"
)

type monthMoney struct {
	Month         string `json:"month"`
	Customers     int64  `json:"customers_minor"`      // payments taken
	OtherIncome   int64  `json:"other_income_minor"`   // entered by hand
	CustomerCosts int64  `json:"customer_costs_minor"` // minutes, storage, payment fees and AI
	RunningCosts  int64  `json:"running_costs_minor"`  // entered by hand
	Left          int64  `json:"left_minor"`
	DebtPaid      int64  `json:"debt_paid_minor"`     // paid on what the company owes; not in what is left
	DebtReceived  int64  `json:"debt_received_minor"` // taken in on what is owed to the company; not in what is left
}

type moneyAnswer struct {
	Currency      string       `json:"currency"`
	Months        []monthMoney `json:"months"` // oldest first, from the first month with anything in it
	BillingSet    bool         `json:"billing_set"`
	Customers     bool         `json:"customers_counted"` // billing answered
	Minutes       bool         `json:"minutes_counted"`   // billing answered and there is a price for a minute
	AI            bool         `json:"ai_counted"`
	OtherCurrency int          `json:"other_currency_costs"`
}

// startMonth is the month an entry counts from.
func (c costItem) startMonth() string {
	if len(c.Day) >= 7 {
		return c.Day[:7]
	}
	if c.CreatedAt == 0 {
		return ""
	}
	return time.Unix(c.CreatedAt, 0).UTC().Format("2006-01")
}

// in is what an entry adds to a month: a yearly one is spread over its months.
func (c costItem) in(month string) int64 {
	start := c.startMonth()
	switch {
	case c.Interval == "once" && start == month:
		return c.AmountMinor
	case c.Interval == "monthly" && start <= month:
		return c.AmountMinor
	case c.Interval == "yearly" && start <= month:
		return c.AmountMinor / 12
	}
	return 0
}

// moneyByMonth adds up the last twelve months in one currency. Rates are today's; nothing keeps what they were.
func moneyByMonth(b *billingSummary, u *billingUsage, ai []map[string]any, entries []costItem, rates []rateItem, currency string, fx *fxTable, at time.Time) moneyAnswer {
	entries, rates, _, left := inCurrency(entries, rates, currency, fx)
	minute, gb, fee := rateOf(rates, "minute", currency), rateOf(rates, "gb", currency), rateOf(rates, "payment_fee", currency)
	out := moneyAnswer{Currency: currency, Months: []monthMoney{}, Customers: b != nil, Minutes: u != nil && minute != nil, AI: ai != nil, OtherCurrency: left}
	for i := 11; i >= 0; i-- {
		month := time.Date(at.Year(), at.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
		m := monthMoney{Month: month}
		var payments, minutes int64
		if b != nil {
			for _, row := range b.RevenueByMonth {
				if amount, ok := fx.convert(row.AmountMinor, row.Currency, currency); ok && row.Month == month {
					m.Customers += amount
					payments += int64(row.Payments)
				}
			}
		}
		if u != nil {
			for _, row := range u.Usage {
				if row.Month == month && row.Kind == "minutes" {
					minutes += row.Amount
				}
			}
		}
		if minute != nil {
			m.CustomerCosts += minorOf(minutes*minute.RateMicros, currency)
		}
		if gb != nil && (costItem{CreatedAt: gb.CreatedAt}).startMonth() <= month {
			m.CustomerCosts += minorOf(gb.Quantity*gb.RateMicros, currency)
		}
		if fee != nil {
			m.CustomerCosts += m.Customers*int64(fee.PercentBP)/10000 + minorOf(payments*fee.FixedMicros, currency)
		}
		var aiMicros float64
		for _, row := range ai {
			if row["month"] == month {
				micros, _ := row["cost_micros"].(float64)
				aiMicros += micros
			}
		}
		if spent, ok := fx.convert(int64(math.Round(aiMicros/1e4)), "USD", currency); ok {
			m.CustomerCosts += spent
		}
		for _, e := range entries {
			if e.Currency != currency {
				continue
			}
			if e.Direction == "income" {
				m.OtherIncome += e.in(month)
			} else {
				m.RunningCosts += e.in(month)
			}
		}
		m.Left = m.Customers + m.OtherIncome - m.CustomerCosts - m.RunningCosts
		if len(out.Months) > 0 || m != (monthMoney{Month: month}) || i == 0 {
			out.Months = append(out.Months, m)
		}
	}
	return out
}

// money asks billing and the CRM at once and adds up the months in the owner's main currency, as the overview does.
func (s *server) money(ctx context.Context, user string, entries []costItem) (moneyAnswer, error) {
	rates, err := s.readRates(ctx)
	if err != nil {
		return moneyAnswer{}, err
	}
	var b *billingSummary
	var u *billingUsage
	var ai []map[string]any
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); b = s.billing(ctx) }()
	go func() {
		defer wg.Done()
		var err error
		if u, err = s.billingUsageFor(ctx); err != nil {
			log.Printf("WARN money by month: %v", err)
			u = nil
		}
	}()
	go func() { defer wg.Done(); ai = s.aiCostsFor(ctx) }()
	wg.Wait()
	var main string
	_ = s.db.QueryRow(ctx, "SELECT currency FROM users WHERE id = $1", user).Scan(&main)
	fx, at := s.fx.rates(ctx), time.Unix(now(), 0).UTC()
	out := moneyByMonth(b, u, ai, entries, rates, financeFrom(b, entries, rates, fx, main, at).Currency, fx, at)
	out.BillingSet = s.billingConnected()
	if debts, err := s.readDebts(ctx); err != nil {
		log.Printf("WARN money by month, debts: %v", err)
	} else {
		debtPaymentsByMonth(&out, debts, fx)
	}
	return out, nil
}
