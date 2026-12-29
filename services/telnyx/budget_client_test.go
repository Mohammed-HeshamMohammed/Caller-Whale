package telnyx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// What billing refuses reaches the person in billing's words; a fault between the services does not.
func TestABillingRefusalKeepsItsWords(t *testing.T) {
	status, body := 402, `{"error": "Not enough call minutes left this period: 0 left, and this needs 1.", "code": "limit_reached"}`
	billing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer billing.Close()
	client := &billingClient{base: billing.URL, token: "t", http: billing.Client()}
	var refused *apiError
	if err := client.use(context.Background(), usageAsk{}); !errors.As(err, &refused) || refused.status != 402 || refused.code != "limit_reached" || refused.message != "Not enough call minutes left this period: 0 left, and this needs 1." {
		t.Fatalf("out of minutes: %v", err)
	}
	refused = nil
	status, body = 401, `{"error": "This request is for Caller Whale's own services.", "code": "unknown_caller"}`
	if err := client.use(context.Background(), usageAsk{}); err == nil || errors.As(err, &refused) {
		t.Fatalf("a wrong token: %v", err)
	}
}
