package telnyx

// The CRM (crm-core) over the private network: /internal/v1/dialer/*, with CRM_TOKEN (crm-core's DIALER_TOKEN). See
// services/crm-core/dialer.go.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type leadInfo struct {
	Found  bool   `json:"found"`
	LeadID string `json:"lead_id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	// The number as the CRM shows it to this person: masked for a caller (D163). Phone is only ever dialled.
	PhoneShown string `json:"phone_shown"`
	Stage      string `json:"stage"`
	Verdict    string `json:"verdict"`
	DoNotCall  bool   `json:"do_not_call"`
	MayCall    bool   `json:"may_call"`
	Reason     string `json:"reason"`
	// For the lead's text thread: who works it, its team's leads and deputies, and the asker's rank toward it.
	AssigneeID      string `json:"assignee_id"`
	TeamID          string `json:"team_id"`
	ClientID        string `json:"client_id"`
	WaitingApproval bool   `json:"waiting_approval"` // its list waits for the client's approval
	// The number's blocks: calls and texts each, with why; and whether its list carries the agency's consent to text (D355).
	BlockedCalls bool   `json:"blocked_calls"`
	BlockedTexts bool   `json:"blocked_texts"`
	BlockReason  string `json:"block_reason"`
	ListConsent  bool   `json:"list_consent"`
	TextsWait    string `json:"texts_wait"`    // a calling rule of the number's area code: why a text may not go now
	CallsAtOnce  int    `json:"calls_at_once"` // staff's cap on the agency's calls in the air; 0 for none
	// How many calls the staff's caps and the area's rules leave today, for the agency and to this number; nil when none counts them.
	CallsLeftToday  *int `json:"calls_left_today"`
	CallsLeftNumber *int `json:"calls_left_number"`
	// The AI's call suggestions for the asker on this lead's team, and whether captions must run (D148).
	AISuggestions    bool     `json:"ai_suggestions"`
	CaptionsRequired bool     `json:"captions_required"`
	TeamLeads        []string `json:"team_leads"`
	TeamDeputies     []string `json:"team_deputies"`
	TeamAgents       []string `json:"team_agents"` // the team's other people, for an incoming call
	Rank             string   `json:"rank"`
	ErrMessage       string   `json:"-"`
}

// opAnswer is crm-core's answer to an operation: applied, duplicate (already logged), rejected or conflict.
type opAnswer struct {
	ID      string         `json:"id"`
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Result  map[string]any `json:"result"`
}

type crm interface {
	lead(ctx context.Context, org, user, lead string) (leadInfo, error)
	// number says whether the person may call a number typed on the dial pad; LeadID names the lead it is, if it is one of theirs.
	number(ctx context.Context, org, user, phone string) (leadInfo, error)
	findLead(ctx context.Context, org, user, phone string) (leadInfo, error)
	// caller is the lead who calls from this number, whoever works it, with who may be rung; its number as the user may see it.
	caller(ctx context.Context, org, user, phone string) (leadInfo, error)
	// leadsSeen answers which of these leads the person may see, as the CRM shows them to them.
	leadsSeen(ctx context.Context, org, user string, leads []string) ([]seenLead, error)
	// strangers says which numbers are leads of the agency; strangerLead makes one a lead, a new one by name or one there is (strangers.go).
	strangers(ctx context.Context, org, user string, phones []string) (strangersReply, error)
	strangerLead(ctx context.Context, org, user, operationID, phone, lead, name string) (opAnswer, error)
	recordCall(ctx context.Context, org, user, operationID string, payload map[string]any) (opAnswer, error)
	addRecording(ctx context.Context, org, user, operationID string, payload map[string]any) (opAnswer, error)
	// block puts a number on the agency's block list after the lead's own opt-out reply, or lifts that block on START.
	block(ctx context.Context, org, user, phone, lead string, payload map[string]any) error
	// status tells the CRM someone set their status, for attendance and timesheets.
	status(ctx context.Context, org, user, status string, at time.Time) error
	// carrier tells the CRM an agency's carrier registration and texting standing; the answer carries a staff review.
	carrier(ctx context.Context, org string, standing map[string]any) (carrierReply, error)
	// erasures are numbers whose calls and texts must go after a person's data request; erasureDone says they went.
	erasures(ctx context.Context) ([]erasure, error)
	erasureDone(ctx context.Context, id string) error
	// workspaceExports are the owners' whole workspace downloads waiting for the calls and texts (CRM-37); sendWorkspaceTable sends
	// one table of them, workspaceDone says every table went.
	workspaceExports(ctx context.Context) ([]workspaceExport, error)
	sendWorkspaceTable(ctx context.Context, id, table string, body io.Reader) error
	workspaceDone(ctx context.Context, id string) error
	// aiCost tells the CRM what one AI answer for the agency cost (CRM-48): the CRM keeps every agency's AI cost by month.
	aiCost(ctx context.Context, org, user string, used aiUsage) error
	// ownerChoices is what Caller Whale's owner picked for every agency's calls (owner_choices.go).
	ownerChoices(ctx context.Context) (ownerChoices, error)
	// numberPeople asks who an agency's numbers belong to now: the CRM answers those whose person or team is gone, as they must be.
	numberPeople(ctx context.Context, org string, numbers []numberPeople) ([]numberPeople, error)
}

// aiUsage is one answer's cost as the assistant reports it: tokens, and OpenRouter's charge in millionths of a US dollar.
type aiUsage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	CostMicros       int64 `json:"cost_micros"`
}

// carrierReply is the CRM's answer: when staff last cleared the agency's texting, and their note.
type carrierReply struct {
	ClearedAt *time.Time `json:"cleared_at"`
	ClearNote string     `json:"clear_note"`
}

func (c *crmClient) carrier(ctx context.Context, org string, standing map[string]any) (carrierReply, error) {
	var out carrierReply
	standing["org_id"] = org
	return out, c.post(ctx, "/internal/v1/dialer/carrier", standing, &out)
}

func (c *crmClient) numberPeople(ctx context.Context, org string, numbers []numberPeople) ([]numberPeople, error) {
	var out struct {
		Numbers []numberPeople `json:"numbers"`
	}
	return out.Numbers, c.post(ctx, "/internal/v1/dialer/number-people", map[string]any{"org_id": org, "numbers": numbers}, &out)
}

// errCRMRefused is crm-core saying no for a reason that will not change by asking again (the person or lead is out of reach).
type errCRMRefused struct{ message string }

func (e errCRMRefused) Error() string { return e.message }

type crmClient struct {
	base, token string
	http        *http.Client
}

// get reads one of crm-core's internal answers.
func (c *crmClient) get(ctx context.Context, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("crm-core: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("crm-core %s: status %d", path, res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(into)
}

func (c *crmClient) post(ctx context.Context, path string, body, into any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("crm-core: %w", err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	switch {
	case res.StatusCode == http.StatusOK:
		return json.Unmarshal(data, into)
	case res.StatusCode >= 400 && res.StatusCode < 500 && res.StatusCode != http.StatusUnauthorized && res.StatusCode != http.StatusTooManyRequests:
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		// "404 page not found" is a crm-core that does not know this question yet, during a release: asked again, not taken as a no.
		if json.Unmarshal(data, &e) != nil && res.StatusCode == http.StatusNotFound {
			break
		}
		return errCRMRefused{e.Error.Message}
	}
	return fmt.Errorf("crm-core %s: status %d", path, res.StatusCode)
}

func (c *crmClient) lead(ctx context.Context, org, user, lead string) (leadInfo, error) {
	var out leadInfo
	err := c.post(ctx, "/internal/v1/dialer/lead", map[string]any{"org_id": org, "user_id": user, "lead_id": lead}, &out)
	out.Found = err == nil
	return out, err
}

func (c *crmClient) number(ctx context.Context, org, user, phone string) (leadInfo, error) {
	var out leadInfo
	err := c.post(ctx, "/internal/v1/dialer/number", map[string]any{"org_id": org, "user_id": user, "phone": phone}, &out)
	return out, err
}

func (c *crmClient) findLead(ctx context.Context, org, user, phone string) (leadInfo, error) {
	var out leadInfo
	err := c.post(ctx, "/internal/v1/dialer/find-lead", map[string]any{"org_id": org, "user_id": user, "phone": phone}, &out)
	return out, err
}

func (c *crmClient) caller(ctx context.Context, org, user, phone string) (leadInfo, error) {
	var out leadInfo
	err := c.post(ctx, "/internal/v1/dialer/caller", map[string]any{"org_id": org, "user_id": user, "phone": phone}, &out)
	return out, err
}

func (c *crmClient) recordCall(ctx context.Context, org, user, id string, payload map[string]any) (opAnswer, error) {
	var out opAnswer
	err := c.post(ctx, "/internal/v1/dialer/calls", map[string]any{"org_id": org, "user_id": user, "operation_id": id, "payload": payload}, &out)
	return out, err
}

func (c *crmClient) addRecording(ctx context.Context, org, user, id string, payload map[string]any) (opAnswer, error) {
	var out opAnswer
	err := c.post(ctx, "/internal/v1/dialer/recording", map[string]any{"org_id": org, "user_id": user, "operation_id": id, "payload": payload}, &out)
	return out, err
}

func (c *crmClient) status(ctx context.Context, org, user, status string, at time.Time) error {
	var out map[string]any
	return c.post(ctx, "/internal/v1/dialer/status", map[string]any{"org_id": org, "user_id": user,
		"payload": map[string]any{"status": status, "at": at.UTC().Format(time.RFC3339Nano)}}, &out)
}

func (c *crmClient) aiCost(ctx context.Context, org, user string, used aiUsage) error {
	var out map[string]any
	return c.post(ctx, "/internal/v1/dialer/ai-cost", map[string]any{"org_id": org, "user_id": user, "payload": used}, &out)
}

func (c *crmClient) ownerChoices(ctx context.Context) (ownerChoices, error) {
	var out ownerChoices
	err := c.get(ctx, "/internal/v1/dialer/choices", &out)
	return out, err
}

func (c *crmClient) block(ctx context.Context, org, user, phone, lead string, payload map[string]any) error {
	var out map[string]any
	return c.post(ctx, "/internal/v1/dialer/block", map[string]any{"org_id": org, "user_id": user, "phone": phone, "lead_id": lead, "payload": payload}, &out)
}

var errNoCRM = errors.New("CRM_URL is not set")
