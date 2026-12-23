package telnyx

// Going live with the API key alone. What calls and texts need inside the Telnyx account is found by name or made here at start: an
// outbound voice profile and a Call Control application (calls), a credential SIP connection (the browser phones) and a messaging
// profile (texts). The webhooks' public key is read from the account. An id given in the settings is used as it is, and nothing is
// made for it. Buying a number costs money, so that stays with the owner; once bought, the number is picked up by itself.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	setupVoiceProfile = "Caller Whale outgoing calls"
	setupCallApp      = "Caller Whale calls"
	setupBrowserPhone = "Caller Whale browser phone"
	setupTexts        = "Caller Whale texts"

	// ownWebhookURL is where Telnyx sends events when TELNYX_WEBHOOK_URL is empty: this service's address on the gateway.
	ownWebhookURL = "https://dialer.callerwhale.com/webhooks/telnyx"
)

var errNotOurNumber = errors.New("the number is not on the Telnyx account")

// setUp fills in what the settings left out.
func (t *telnyx) setUp(ctx context.Context) error {
	hook := t.webhookURL
	if hook == "" {
		hook = ownWebhookURL
	}
	if t.connectionID == "" {
		profile, err := t.ensure(ctx, "/outbound_voice_profiles", "name", setupVoiceProfile, nil,
			map[string]any{"whitelisted_destinations": []string{"US", "CA"}})
		if err != nil {
			return err
		}
		// Version 2 webhooks: Telnyx's default for an application is the old format, which this service does not read.
		if t.connectionID, err = t.ensure(ctx, "/call_control_applications", "application_name", setupCallApp, map[string]any{
			"webhook_event_url": hook, "webhook_api_version": "2", "outbound": map[string]any{"outbound_voice_profile_id": profile}}, nil); err != nil {
			return err
		}
	}
	if t.sipConnID == "" {
		// Calls from this account only, and no outbound voice profile (browserDialsOut). Its own login is never used: each person gets
		// their own credential on it.
		id, err := t.ensure(ctx, "/credential_connections", "connection_name", setupBrowserPhone, map[string]any{"sip_uri_calling_preference": "internal"},
			map[string]any{"user_name": "callerwhale" + randomHex(8), "password": randomHex(32)})
		if err != nil {
			return err
		}
		t.sipConnID = id
	}
	if t.profileID == "" {
		id, err := t.ensure(ctx, "/messaging_profiles", "name", setupTexts, map[string]any{"webhook_url": hook, "webhook_api_version": "2"},
			map[string]any{"whitelisted_destinations": []string{"US", "CA"}})
		if err != nil {
			return err
		}
		t.profileID = id
	}
	return nil
}

// ensure answers the id of the account's item with this name, making it when there is none. `must` is what it needs to work: an
// item that differs is put right. `first` is only for making it, so what the owner changes there later stays.
func (t *telnyx) ensure(ctx context.Context, path, nameField, name string, must, first map[string]any) (string, error) {
	filter := "filter[" + nameField + "]"
	if path != "/messaging_profiles" {
		filter += "[contains]"
	}
	var list struct {
		Data []map[string]any `json:"data"`
	}
	if err := t.do(ctx, http.MethodGet, path+"?"+url.Values{filter: {name}, "page[size]": {"50"}}.Encode(), nil, "", &list); err != nil {
		return "", err
	}
	body := map[string]any{nameField: name}
	maps.Copy(body, must)
	for _, found := range list.Data {
		id, _ := found["id"].(string)
		if id == "" || found[nameField] != name {
			continue
		}
		if holds(found, must) {
			return id, nil
		}
		return id, t.do(ctx, http.MethodPatch, path+"/"+id, body, "", nil)
	}
	maps.Copy(body, first)
	var made struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodPost, path, body, "", &made); err != nil {
		return "", err
	}
	if made.Data.ID == "" {
		return "", fmt.Errorf("%w: POST %s answered no id", errCarrier, path)
	}
	log.Printf("INFO Telnyx: made %q", name)
	return made.Data.ID, nil
}

// holds says whether an item already has every wanted value.
func holds(found, want map[string]any) bool {
	for k, v := range want {
		if inner, ok := v.(map[string]any); ok {
			if got, _ := found[k].(map[string]any); got == nil || !holds(got, inner) {
				return false
			}
		} else if fmt.Sprint(found[k]) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

func randomHex(n int) string {
	b := make([]byte, n/2)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// publicKey reads the key the account's webhooks are signed with.
func (t *telnyx) publicKey(ctx context.Context) (string, error) {
	const ask = "set TELNYX_PUBLIC_KEY (Telnyx portal, Keys & Credentials, Public key)"
	var out map[string]any
	if err := t.do(ctx, http.MethodGet, "/public_key", nil, "", &out); err != nil {
		return "", fmt.Errorf("%w; %s", err, ask)
	}
	if data, ok := out["data"].(map[string]any); ok {
		out = data
	}
	for _, v := range out {
		if key, ok := v.(string); ok {
			if _, err := parsePublicKey(key); err == nil {
				return key, nil
			}
		}
	}
	return "", fmt.Errorf("%w: its public key could not be read; %s", errCarrier, ask)
}

// ---- numbers ----

type accountNumber struct {
	ID         string `json:"id"`
	Phone      string `json:"phone_number"`
	Connection string `json:"connection_id"`
	Profile    string `json:"messaging_profile_id"`
}

// accountNumbers is the account's working numbers, the first bought first; with a phone, only that one.
func (t *telnyx) accountNumbers(ctx context.Context, phone string) ([]accountNumber, error) {
	q := url.Values{"filter[status]": {"active"}, "sort": {"purchased_at"}, "page[size]": {"100"}}
	if phone != "" {
		q.Set("filter[phone_number]", strings.TrimPrefix(phone, "+"))
	}
	var out struct {
		Data []accountNumber `json:"data"`
	}
	err := t.do(ctx, http.MethodGet, "/phone_numbers?"+q.Encode(), nil, "", &out)
	return out.Data, err
}

// attachNumber sends a number's incoming calls and texts to this service. errNotOurNumber: it is not on the account.
func (t *telnyx) attachNumber(ctx context.Context, phone string) error {
	list, err := t.accountNumbers(ctx, phone)
	if err != nil {
		return err
	}
	for _, n := range list {
		if n.Phone != phone {
			continue
		}
		if t.connectionID != "" && n.Connection != t.connectionID {
			if err := t.do(ctx, http.MethodPatch, "/phone_numbers/"+n.ID, map[string]any{"connection_id": t.connectionID}, "", nil); err != nil {
				return err
			}
		}
		if t.profileID != "" && n.Profile != t.profileID {
			// A number that takes no texts still takes calls.
			if err := t.do(ctx, http.MethodPatch, "/phone_numbers/"+n.ID+"/messaging", map[string]any{"messaging_profile_id": t.profileID}, "", nil); err != nil {
				log.Printf("WARN %s does not take texts: %v", maskNumber(phone), err)
			}
		}
		return nil
	}
	return errNotOurNumber
}

// freeNumber is the first number bought that nothing else in the account uses; "" when there is none.
func (t *telnyx) freeNumber(ctx context.Context) (string, error) {
	list, err := t.accountNumbers(ctx, "")
	for _, n := range list {
		if (n.Connection == "" || n.Connection == t.connectionID) && (n.Profile == "" || n.Profile == t.profileID) {
			return n.Phone, nil
		}
	}
	return "", err
}

// claimNumber gives the number the owner bought to the first workspace that calls or texts, so the first agency starts without anyone
// setting a number up. Once any workspace has a number, the others get theirs from an admin (PUT /api/v1/numbers/{phone}), so one
// agency never takes a number bought for another.
func (s *server) claimNumber(ctx context.Context, sc scope) (string, error) {
	if s.cfg.simulate {
		return "", nil
	}
	var taken bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM numbers)`).Scan(&taken); err != nil || taken {
		return "", err
	}
	phone, err := s.carrier.freeNumber(ctx)
	if err == nil && phone != "" {
		err = s.carrier.attachNumber(ctx, phone)
	}
	if err != nil {
		log.Printf("WARN looking for a phone number at Telnyx: %v", err)
		return "", &apiError{http.StatusBadGateway, "carrier", "The carrier could not be asked for the phone number. Try again in a moment."}
	}
	if phone == "" {
		log.Print("WARN no free phone number on the Telnyx account: buy one in the Telnyx portal")
		return "", nil
	}
	if _, err = s.st.db.Exec(ctx, `INSERT INTO numbers (phone_number, org_id, user_id, calls, texts, is_default)
		SELECT $1, $2, $3, true, true, true WHERE NOT EXISTS (SELECT 1 FROM numbers) ON CONFLICT DO NOTHING`, phone, sc.orgID, sc.userID); err != nil {
		return "", err
	}
	// Two first calls at once: only the workspace that got it uses it.
	err = s.st.db.QueryRow(ctx, `SELECT phone_number FROM numbers WHERE phone_number = $1 AND org_id = $2`, phone, sc.orgID).Scan(&phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err == nil {
		s.registerNumber(ctx, sc.orgID)
	}
	return phone, err
}

// attachAll sends the calls and texts of the numbers the workspaces already have here, for those set up before the service went live.
func (s *server) attachAll(ctx context.Context) {
	rows, err := s.st.db.Query(ctx, `SELECT phone_number FROM numbers ORDER BY created_at`)
	if err != nil {
		log.Printf("WARN reading the numbers: %v", err)
		return
	}
	phones, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		log.Printf("WARN reading the numbers: %v", err)
		return
	}
	for _, p := range phones {
		if err := s.carrier.attachNumber(ctx, p); err != nil {
			log.Printf("WARN calls and texts of %s do not come here: %v", maskNumber(p), err)
		}
	}
}

// ---- at start ----

// goLive finishes a live container's settings from the account, and forgets what the simulator left in the database. It answers the
// workspaces whose carrier registration was only simulated; the CRM is told they start over.
func goLive(ctx context.Context, st *store, cfg *config) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	// One container at a time, so two never make the same thing.
	conn, err := st.db.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	if _, err = conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext('telnyx:setup'))`); err != nil {
		return nil, err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext('telnyx:setup'))`)

	t := cfg.client()
	for try := 1; ; try++ {
		if err = t.setUp(ctx); err == nil && cfg.publicKey == "" {
			cfg.publicKey, err = t.publicKey(ctx)
		}
		if err == nil {
			break
		}
		// A refusal (a wrong key, an account that may not do this) does not change by asking again; a carrier that is down does.
		if try == 5 || errors.Is(err, errCarrier) && !strings.Contains(err.Error(), ": 5") && !strings.Contains(err.Error(), ": 429") {
			return nil, fmt.Errorf("setting up Telnyx (is TELNYX_API_KEY right?): %w", err)
		}
		log.Printf("WARN setting up Telnyx, trying again: %v", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(try) * 2 * time.Second):
		}
	}
	cfg.connectionID, cfg.sipConnectionID, cfg.profileID = t.connectionID, t.sipConnID, t.profileID
	if cfg.fromNumber != "" {
		if err := t.attachNumber(ctx, cfg.fromNumber); errors.Is(err, errNotOurNumber) {
			log.Printf("WARN TELNYX_FROM_NUMBER %s is not on the Telnyx account, so it is not used", maskNumber(cfg.fromNumber))
			cfg.fromNumber = ""
		} else if err != nil {
			log.Printf("WARN TELNYX_FROM_NUMBER: %v", err)
		}
	}
	return st.forgetSimulated(ctx, cfg.sipConnectionID)
}

// forgetSimulated removes what real Telnyx does not know: browser logins made on another connection (the simulator's), which are made
// again when each person's phone next starts, and carrier registrations the simulator "verified", which would let an agency text
// without a real one. The business details the owner typed stay, ready to submit.
func (s *store) forgetSimulated(ctx context.Context, sipConnection string) ([]string, error) {
	if _, err := s.db.Exec(ctx, `DELETE FROM agent_credentials WHERE connection_id <> $1`, sipConnection); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `WITH gone AS (
			UPDATE carrier_registrations SET brand_id = NULL, brand_identity = '', brand_status = '', brand_failure = '', campaign_id = NULL,
				campaign_status = '', campaign_failure = '', submitted_by = NULL, submitted_at = NULL, brand_entity = '', old_brand_id = NULL, old_campaign_id = NULL,
				code_sent_at = NULL, code_first_at = NULL, code_sends = 0, code_tries = 0, code_failure = '', code_right_at = NULL, brand_asked_at = NULL, campaign_asked_at = NULL, company_brand_id = NULL, updated_at = now()
			WHERE simulated AND brand_id IS NOT NULL RETURNING org_id),
		cleared AS (UPDATE numbers SET campaign_status = '', campaign_id = '', campaign_refused_at = NULL WHERE org_id IN (SELECT org_id FROM gone))
		SELECT org_id::text FROM gone`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// looksLive says whether an API key is a real Telnyx one: they start with KEY. The simulator takes any value.
func looksLive(key string) bool { return strings.HasPrefix(key, "KEY") && len(key) > 20 }
