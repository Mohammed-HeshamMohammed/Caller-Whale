package telnyx

// The agency's calls and texts for its owner's whole workspace download (CRM-37). The CRM lists the downloads waiting for them; the
// dialer sends each of its tables as gzipped JSON lines (the column names, then one row per line), then says it is done, and the CRM
// puts them in the zip. Stored bytes are left out. If the dialer does not answer within 30 minutes the CRM makes the zip without them.

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// workspaceTables are the dialer's tables of an agency's calls and texts that go into its download.
var workspaceTables = []string{"calls", "call_captions", "call_signals", "sms_threads", "sms_messages", "sms_notes", "sms_consents", "sms_opt_outs"}

type workspaceExport struct {
	ID    string `json:"id"`
	OrgID string `json:"org_id"`
}

func (c *crmClient) workspaceExports(ctx context.Context) ([]workspaceExport, error) {
	var out struct {
		Exports []workspaceExport `json:"exports"`
	}
	return out.Exports, c.get(ctx, "/internal/v1/dialer/workspace-exports", &out)
}

// sendWorkspaceTable streams one table to the CRM; it may take far longer than the client's usual ten seconds.
func (c *crmClient) sendWorkspaceTable(ctx context.Context, id, table string, body io.Reader) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.base+"/internal/v1/dialer/workspace-exports/"+id+"/tables/"+table, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/gzip")
	res, err := (&http.Client{Timeout: 30 * time.Minute}).Do(req) // a large table, streamed as it is read
	if err != nil {
		return fmt.Errorf("crm-core: %w", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("crm-core: sending %s: status %d", table, res.StatusCode)
	}
	return nil
}

func (c *crmClient) workspaceDone(ctx context.Context, id string) error {
	var out map[string]any
	return c.post(ctx, "/internal/v1/dialer/workspace-exports/"+id+"/done", map[string]any{}, &out)
}

// workspaceColumns are a table's columns in order, and the ones left out (stored bytes).
func (s *server) workspaceColumns(ctx context.Context, table string) (keep, dropped []string, err error) {
	rows, err := s.st.db.Query(ctx, `SELECT attname, format_type(atttypid, atttypmod) FROM pg_attribute
		WHERE attrelid = $1::regclass AND attnum > 0 AND NOT attisdropped ORDER BY attnum`, table)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	dropped = []string{}
	for rows.Next() {
		var name, kind string
		if err := rows.Scan(&name, &kind); err != nil {
			return nil, nil, err
		}
		if kind == "bytea" {
			dropped = append(dropped, name)
		} else {
			keep = append(keep, name)
		}
	}
	return keep, dropped, rows.Err()
}

// writeWorkspaceTable writes one table of one agency as gzipped JSON lines.
func (s *server) writeWorkspaceTable(ctx context.Context, w io.Writer, org, table string) error {
	cols, dropped, err := s.workspaceColumns(ctx, table)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(w)
	head, _ := json.Marshal(cols)
	if _, err := gz.Write(append(head, '\n')); err != nil {
		return err
	}
	rows, err := s.st.db.Query(ctx, `SELECT to_jsonb(t) - $2::text[] FROM `+pgx.Identifier{table}.Sanitize()+` t WHERE org_id = $1`, org, dropped)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		if _, err := gz.Write(append(raw, '\n')); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return gz.Close()
}

// sendWorkspace sends every table of one agency for one download, then says it is done.
func (s *server) sendWorkspace(ctx context.Context, e workspaceExport) error {
	if !validID(e.OrgID) || !validID(e.ID) {
		return fmt.Errorf("an odd request from the CRM: %v", e)
	}
	for _, table := range workspaceTables {
		pr, pw := io.Pipe()
		go func() { pw.CloseWithError(s.writeWorkspaceTable(ctx, pw, e.OrgID, table)) }()
		err := s.crm.sendWorkspaceTable(ctx, e.ID, table, pr)
		pr.CloseWithError(err) // stops the writer if the CRM went away
		if err != nil {
			return err
		}
	}
	return s.crm.workspaceDone(ctx, e.ID)
}

// sendWorkspaces answers every download the CRM lists as waiting for the calls and texts.
func (s *server) sendWorkspaces(ctx context.Context) {
	list, err := s.crm.workspaceExports(ctx)
	if err != nil {
		log.Printf("WARN workspace downloads waiting for calls and texts: %v", err)
		return
	}
	for _, e := range list {
		if err := s.sendWorkspace(ctx, e); err != nil {
			log.Printf("WARN sending calls and texts for a workspace download: %v", err)
		}
	}
}

// sendWorkspacesPeriodically looks every minute for workspace downloads waiting for the calls and texts.
func (s *server) sendWorkspacesPeriodically(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.onlyOne(ctx, "workspace_exports", s.sendWorkspaces)
		}
	}
}
