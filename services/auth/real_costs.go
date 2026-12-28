package main

// What customers really cost, where someone knows it (D435): the AI's charge, which crm-core keeps for each answer (CRM-48), and the
// phone company's, which the dialer reads from its records and crm-core passes on. A price typed in by hand cannot say what a call costs:
// a minute to Egypt is many times one to Texas.

import (
	"context"
	"log"
	"sync"
	"time"
)

type phoneCosts struct {
	Costs []struct {
		OrgID      string `json:"org_id"` // the nil id: a charge that names no agency
		Month      string `json:"month"`
		CostMicros int64  `json:"cost_micros"` // millionths of a US dollar
	} `json:"costs"`
	Numbers []struct {
		OrgID string `json:"org_id"`
		Since string `json:"since"` // the month the agency got them
		Count int64  `json:"count"`
	} `json:"numbers"`
}

// charged is what calls and texts cost in a month, and whether it is known: a month with no record of a charge is not, and is worked
// out from the minutes instead.
func (p *phoneCosts) charged(month string) (int64, bool) {
	var micros int64
	known := false
	if p != nil {
		for _, c := range p.Costs {
			if c.Month == month {
				micros, known = micros+c.CostMicros, true
			}
		}
	}
	return micros, known
}

// held is how many phone numbers the agencies had in a month.
func (p *phoneCosts) held(month string) int64 {
	var n int64
	if p != nil {
		for _, h := range p.Numbers {
			if h.Since <= month {
				n += h.Count
			}
		}
	}
	return n
}

type realCosts struct {
	ai    []map[string]any // nil: not counted
	phone *phoneCosts      // nil: not known
}

func (r realCosts) aiMicros(month string) float64 {
	var sum float64
	for _, row := range r.ai {
		if row["month"] == month {
			micros, _ := row["cost_micros"].(float64)
			sum += micros
		}
	}
	return sum
}

// realCostsFor asks crm-core for both at once.
func (s *server) realCostsFor(ctx context.Context) realCosts {
	var r realCosts
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); r.ai = s.aiCostsFor(ctx) }()
	go func() { defer wg.Done(); r.phone = s.phoneCostsFor(ctx) }()
	wg.Wait()
	return r
}

// phoneCostsFor is nil when crm-core or the phone service is not set up here or does not answer; the minutes are then priced with the
// owner's rate.
func (s *server) phoneCostsFor(ctx context.Context) *phoneCosts {
	if s.cfg.crmURL == "" || s.cfg.crmAgencyDataToken == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var out phoneCosts
	if err := getJSON(ctx, s.cfg.crmURL+"/internal/v1/phone-costs", s.cfg.crmAgencyDataToken, &out); err != nil {
		log.Printf("WARN phone costs: %v", err)
		return nil
	}
	return &out
}
