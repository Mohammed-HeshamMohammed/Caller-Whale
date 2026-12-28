package crm

// What calls and texts really cost each agency (D435). The dialer reads it from the carrier's own records; the sign-in service asks here,
// with the secret it already has for the AI's cost (ai_costs.go), and the dialer's answer is passed on as it is.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

// phoneCosts is GET /internal/v1/phone-costs, for the sign-in service only.
func (s *server) phoneCosts(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.agencyDataToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	away := &apiError{http.StatusServiceUnavailable, "dialer_unavailable", "The phone service did not say what calls cost."}
	if s.cfg.dialerURL == "" || s.cfg.dialerToken == "" {
		writeError(w, away)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second) // the sign-in service waits 8
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.dialerURL+"/internal/v1/phone-costs", nil)
	if err != nil {
		writeError(w, away)
		return
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.dialerToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("WARN phone costs: %v", err)
		writeError(w, away)
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil || res.StatusCode != http.StatusOK || !json.Valid(body) {
		log.Printf("WARN phone costs: the dialer answered %d", res.StatusCode)
		writeError(w, away)
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(body))
}
