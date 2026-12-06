package main

// Deleting a closed agency's data after its 30 days to reopen (D82, D206; CRM-05) — a dry run.
//
// Authorization says when an agency is closed and when its data is due to go (plan-stage's delete_at). Once a day this service finds
// the agencies past that day and asks each service that holds agency data what it holds for them: crm-core (leads, calls, notes, ...)
// and messaging (agency chats). The answer is kept in agency_deletion_checks, staff read it at GET /v1/admin/agency-deletions, and
// the founders get one email the first time an agency comes due.
//
// Nothing is deleted. Deleting needs two things that do not exist yet: the lawyer's list of what the law requires keeping (LAW-12),
// which goes in keptByLaw below, and the owner turning it on. AUTH_AGENCY_DELETION accepts only "dry-run" until then; any other
// value is refused at start with a log line, and the check stays a dry run.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// keptByLaw is what the law requires keeping when an agency is deleted, as "service:schema.table" with the reason. Empty until the
// lawyer's retention periods (LAW-12) are written down. While it is empty, deletion cannot be turned on.
var keptByLaw = map[string]string{}

// agencyDataSource is one service that holds agency data and can count it.
type agencyDataSource struct {
	name, url, token string
}

func (s *server) agencyDataSources() []agencyDataSource {
	out := []agencyDataSource{}
	if s.cfg.crmURL != "" && s.cfg.crmAgencyDataToken != "" {
		out = append(out, agencyDataSource{"crm-core", s.cfg.crmURL, s.cfg.crmAgencyDataToken})
	}
	if s.cfg.messagingURL != "" && s.cfg.messagingToken != "" {
		// During a rotation AUTH_MESSAGING_TOKEN holds "new,old": send the new one, which messaging has from the first step.
		current, _, _ := strings.Cut(s.cfg.messagingToken, ",")
		out = append(out, agencyDataSource{"messaging", s.cfg.messagingURL, strings.TrimSpace(current)})
	}
	return out
}

// watchClosedAgencies checks once an hour for closed agencies past their day; each is counted again at most once a day.
func (s *server) watchClosedAgencies(ctx context.Context) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		s.checkClosedAgencies(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *server) checkClosedAgencies(ctx context.Context) {
	if s.cfg.authzURL == "" || s.cfg.authzToken == "" {
		return
	}
	var listed struct {
		Agencies []graceAgency `json:"agencies"`
	}
	if err := s.authzGet(ctx, "/v1/orgs", &listed); err != nil {
		log.Printf("WARN the closed-agency check could not list the agencies: %v", err)
		return
	}
	due := []string{}
	for _, a := range listed.Agencies {
		if a.UnpaidSince == nil && a.ClosedAt == nil {
			continue
		}
		name, newlyDue, err := s.checkClosedAgency(ctx, a)
		if err != nil {
			log.Printf("WARN the closed-agency check for %s: %v", a.OrgID, err)
			continue
		}
		if newlyDue {
			due = append(due, name)
		}
	}
	if len(due) > 0 {
		lines := append([]string{"These closed agencies are past their 30 days to reopen. Nothing was deleted: deleting stays a dry run until the lawyer's list of what must be kept is written (LAW-12). What each one holds is under Agencies to delete in the staff dashboard."}, due...)
		if s.tellFounders(ctx, "Caller Whale: closed agencies due for deletion (dry run)", lines) {
			_, _ = s.db.Exec(ctx, `UPDATE agency_deletion_checks SET founders_told = true WHERE NOT founders_told`)
		}
	}
}

// checkClosedAgency counts what one agency holds if it is closed and past its day. newlyDue is true the first time it is found due.
func (s *server) checkClosedAgency(ctx context.Context, a graceAgency) (name string, newlyDue bool, err error) {
	var standing struct {
		Stage    string `json:"stage"`
		DeleteAt int64  `json:"delete_at"`
	}
	if err = s.authzGet(ctx, "/v1/orgs/"+a.OrgID+"/plan-stage", &standing); err != nil {
		return "", false, err
	}
	t := now()
	if standing.Stage != "closed" || standing.DeleteAt == 0 || standing.DeleteAt > t {
		// Reopened or paid since: it is not due any more.
		_, err = s.db.Exec(ctx, `DELETE FROM agency_deletion_checks WHERE org_id = $1`, a.OrgID)
		return "", false, err
	}
	name = strings.TrimSpace(a.Name)
	if name == "" {
		name = "Workspace " + shortID(a.OrgID)
	}
	var checked int64
	var told bool
	switch err = s.db.QueryRow(ctx, `SELECT checked_at, founders_told FROM agency_deletion_checks WHERE org_id = $1`, a.OrgID).Scan(&checked, &told); {
	case err == nil && t-checked < 20*3600:
		return name, false, nil // counted today already
	case err == nil:
	case errors.Is(err, pgx.ErrNoRows):
		err = nil
	default:
		return "", false, err
	}
	report := s.countAgencyData(ctx, a.OrgID)
	raw, _ := json.Marshal(report)
	_, err = s.db.Exec(ctx, `INSERT INTO agency_deletion_checks (org_id, name, due_at, checked_at, mode, report) VALUES ($1, $2, $3, $4, 'dry_run', $5)
		ON CONFLICT (org_id) DO UPDATE SET name = excluded.name, due_at = excluded.due_at, checked_at = excluded.checked_at, report = excluded.report`,
		a.OrgID, name, standing.DeleteAt, t, raw)
	return name, err == nil && !told, err
}

// countAgencyData asks every source what it holds for the agency. A source that cannot answer is reported as such, never as empty.
func (s *server) countAgencyData(ctx context.Context, org string) map[string]any {
	services := []map[string]any{}
	var total int64
	complete := true
	for _, src := range s.agencyDataSources() {
		var got struct {
			Tables []struct {
				Table   string `json:"table"`
				Counted bool   `json:"counted"`
				Rows    int64  `json:"rows"`
			} `json:"tables"`
		}
		entry := map[string]any{"service": src.name}
		if err := getJSON(ctx, src.url+"/internal/v1/agency-data/"+org, src.token, &got); err != nil {
			entry["error"] = err.Error()
			complete = false
			services = append(services, entry)
			continue
		}
		tables := []map[string]any{}
		var rows int64
		for _, t := range got.Tables {
			item := map[string]any{"table": t.Table, "counted": t.Counted, "rows": t.Rows}
			if reason, kept := keptByLaw[src.name+":"+t.Table]; kept {
				item["kept_by_law"] = reason
			} else if t.Counted {
				rows += t.Rows
			}
			if !t.Counted {
				complete = false
			}
			tables = append(tables, item)
		}
		entry["tables"], entry["would_delete_rows"] = tables, rows
		total += rows
		services = append(services, entry)
	}
	return map[string]any{"mode": "dry_run", "services": services, "would_delete_rows": total, "complete": complete,
		"not_asked":          "telnyx (numbers, recordings), billing (invoices: likely kept by law), importing files, auth (memberships), authz (the workspace)",
		"kept_by_law_listed": len(keptByLaw) > 0}
}

func getJSON(ctx context.Context, url, token string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("could not be reached")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("answered %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(into)
}

// adminAgencyDeletions answers GET /v1/admin/agency-deletions: the closed agencies past their day and what would be deleted, for staff.
func (s *server) adminAgencyDeletions(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	rows, err := s.db.Query(r.Context(), `SELECT org_id, name, due_at, checked_at, mode, report FROM agency_deletion_checks ORDER BY due_at`)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var org, name, mode string
		var due, checked int64
		var report map[string]any
		if err = rows.Scan(&org, &name, &due, &checked, &mode, &report); err != nil {
			return err
		}
		list = append(list, map[string]any{"org_id": org, "name": name, "due_at": due, "checked_at": checked, "mode": mode, "report": report})
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agencies": list, "mode": "dry_run",
		"note": "Nothing is deleted yet: deleting waits for the lawyer's list of what must be kept (LAW-12) and the owner turning it on."})
	return nil
}
