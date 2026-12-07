package telnyx

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// CRM-37: for an owner's whole workspace download the dialer sends each of its tables of the agency's calls and texts, as gzipped
// JSON lines (the columns first), nothing of another agency, and then says it is done.
func TestWorkspaceDownloadSendsTheAgencysCallsAndTexts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	lead := e.addLead("+15125553711")
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125553711", "to": e.number, "text": "Is the house still for sale?"})
	e.sim.drain()
	if status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status != 200 {
		t.Fatalf("call: %d %v", status, out)
	}
	// Another agency's text, which must stay out.
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO sms_messages SELECT (jsonb_populate_record(NULL::sms_messages,
		to_jsonb(m) || jsonb_build_object('id', gen_random_uuid(), 'org_id', gen_random_uuid(), 'carrier_id', 'other-' || gen_random_uuid(), 'body', 'Another agency'))).* FROM sms_messages m LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	const id = "eeeeeeee-0000-4000-8000-000000003711"
	e.crm.mu.Lock()
	e.crm.waitingWS = []workspaceExport{{ID: id, OrgID: e.org}}
	e.crm.mu.Unlock()
	e.s.sendWorkspaces(ctx)

	e.crm.mu.Lock()
	defer e.crm.mu.Unlock()
	if len(e.crm.wsDone) != 1 || e.crm.wsDone[0] != id {
		t.Fatalf("the CRM was not told it is done: %v", e.crm.wsDone)
	}
	read := func(table string) (cols []string, rows []map[string]any) {
		raw, ok := e.crm.wsTables[id+"/"+table]
		if !ok {
			t.Fatalf("%s was not sent", table)
		}
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(gz)
		sc.Buffer(nil, 1<<24)
		for i := 0; sc.Scan(); i++ {
			if i == 0 {
				if err := json.Unmarshal(sc.Bytes(), &cols); err != nil {
					t.Fatalf("%s columns: %v", table, err)
				}
				continue
			}
			var m map[string]any
			if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
				t.Fatal(err)
			}
			rows = append(rows, m)
		}
		return cols, rows
	}
	for _, table := range workspaceTables {
		read(table)
	}
	cols, texts := read("sms_messages")
	found := false
	for _, m := range texts {
		if m["org_id"] != e.org {
			t.Fatalf("another agency's text was sent: %v", m)
		}
		found = found || m["body"] == "Is the house still for sale?"
	}
	if len(cols) == 0 || cols[0] != "id" || !found {
		t.Fatalf("texts: %v %v", cols, texts)
	}
	if _, calls := read("calls"); len(calls) != 1 || !strings.HasSuffix(calls[0]["to_number"].(string), "5125553711") {
		t.Fatalf("calls: %v", calls)
	}
}
