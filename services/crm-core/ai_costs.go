package crm

// What the AI really costs each agency (CRM-48, migrations/0064). The assistant service says what each answer cost (tokens and
// OpenRouter's charge, in millionths of a US dollar) and keeps nothing; the caller, which knows the agency, adds it to the agency's
// month here: the in-app assistant (assistant.go) directly, the dialer's call summaries through POST /internal/v1/dialer/ai-cost. The
// sign-in service reads every agency's months for the staff dashboard through GET /internal/v1/ai-costs. Staff drafts and the public
// website's assistant belong to no agency and are not counted.

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"time"
)

// aiUsage is one answer's cost, as the assistant service reports it.
type aiUsage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	CostMicros       int64 `json:"cost_micros"`
}

func (s *server) aiCostRoutes(mux *http.ServeMux) {
	if s.cfg.dialerToken != "" {
		mux.Handle("POST /internal/v1/dialer/ai-cost", s.dialerOnly(s.dialerAICost))
	}
	if s.cfg.agencyDataToken != "" {
		mux.HandleFunc("GET /internal/v1/ai-costs", s.aiCosts)
		mux.HandleFunc("GET /internal/v1/phone-costs", s.phoneCosts) // phone_costs.go
	}
}

// recordAICost adds one answer to the agency's month. A failure is logged, not shown: the person already has the answer.
func (s *server) recordAICost(ctx context.Context, org string, u aiUsage) {
	if !validID(org) || u.PromptTokens < 0 || u.CompletionTokens < 0 || u.CostMicros < 0 || u.CostMicros > 100_000_000 {
		return
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO ai_costs (org_id, month, uses, prompt_tokens, completion_tokens, cost_micros)
		VALUES ($1, date_trunc('month', now() AT TIME ZONE 'UTC')::date, 1, $2, $3, $4)
		ON CONFLICT (org_id, month) DO UPDATE SET uses = ai_costs.uses + 1, prompt_tokens = ai_costs.prompt_tokens + $2,
			completion_tokens = ai_costs.completion_tokens + $3, cost_micros = ai_costs.cost_micros + $4`,
		org, u.PromptTokens, u.CompletionTokens, u.CostMicros); err != nil {
		log.Printf("WARN ai cost for %s: %v", org, err)
	}
}

// dialerAICost is POST /internal/v1/dialer/ai-cost {org_id, user_id, payload: {prompt_tokens, completion_tokens, cost_micros}}: a call
// summary's cost.
func (s *server) dialerAICost(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	num := func(key string) int64 {
		n, _ := ask.Payload[key].(float64)
		return int64(n)
	}
	s.recordAICost(r.Context(), sc.orgID, aiUsage{num("prompt_tokens"), num("completion_tokens"), num("cost_micros")})
	writeJSON(w, http.StatusOK, map[string]any{"recorded": true})
	return nil
}

// aiCosts is GET /internal/v1/ai-costs: every agency's AI uses, tokens and cost by month, the last twelve months, for the sign-in service.
func (s *server) aiCosts(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.agencyDataToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	now := time.Now().UTC()
	since := time.Date(now.Year(), now.Month()-11, 1, 0, 0, 0, 0, time.UTC)
	rows, err := s.st.db.Query(r.Context(), `SELECT org_id::text, to_char(month, 'YYYY-MM'), uses, prompt_tokens, completion_tokens, cost_micros
		FROM ai_costs WHERE month >= $1::date ORDER BY month, org_id`, since.Format("2006-01")+"-01")
	if err != nil {
		writeError(w, err)
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var org, month string
		var uses, prompt, completion, cost int64
		if err := rows.Scan(&org, &month, &uses, &prompt, &completion, &cost); err != nil {
			writeError(w, err)
			return
		}
		out = append(out, map[string]any{"org_id": org, "month": month, "uses": uses, "prompt_tokens": prompt, "completion_tokens": completion, "cost_micros": cost})
	}
	if err := rows.Err(); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"currency": "USD", "costs": out})
}
