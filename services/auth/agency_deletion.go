package main

// Deleting a closed agency's data after its 30 days to reopen (D82, D206; CRM-05).
//
// Authorization says when an agency is closed and when its data is due to go (plan-stage's delete_at). Once a day this service finds
// the agencies past that day and asks each service that holds agency data what it holds for them: crm-core (leads, calls, notes, ...,
// and through it the dialer's calls and texts) and messaging (agency chats). The answer is kept in agency_deletion_checks, staff read
// it at GET /v1/admin/agency-deletions, and the founders get one email the first time an agency comes due.
//
// Staff's switch (agency_deletion_switch, PUT /v1/admin/agency-deletion-switch) decides what happens next. Off, the default: nothing
// is deleted, the count is the report (dry_run). On: once every service has answered and counted every table, crm-core deletes first
// (it refuses an agency under a legal hold, and deletes the dialer's rows before its own), then messaging; the agency is marked
// deleted and is not asked about again. A service that cannot be reached leaves it failed, tried again the next day. Kept: billing's
// invoices, the workspace record in authorization and the sign-in accounts, and the agency's phone numbers until staff release them.
// If a state's law turns out to need something kept longer, staff turn the switch off and the table goes in keptByLaw.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// keptByLaw is what the law requires keeping when an agency is deleted, as "service:schema.table" with the reason; reported as kept.
// Empty: nothing of what the services count is known to need keeping (LAW-12 may add to it).
var keptByLaw = map[string]string{}

// deletionOn says whether staff have turned deleting on.
func (s *server) deletionOn(ctx context.Context) (bool, error) {
	var on bool
	err := s.db.QueryRow(ctx, `SELECT is_on FROM agency_deletion_switch`).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return on, err
}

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
	on, err := s.deletionOn(ctx)
	if err != nil {
		log.Printf("WARN the closed-agency check could not read its switch: %v", err)
		return
	}
	due := []string{}
	for _, a := range listed.Agencies {
		if a.UnpaidSince == nil && a.ClosedAt == nil {
			continue
		}
		name, newlyDue, err := s.checkClosedAgency(ctx, a, on)
		if err != nil {
			log.Printf("WARN the closed-agency check for %s: %v", a.OrgID, err)
			continue
		}
		if newlyDue {
			due = append(due, name)
		}
	}
	if len(due) > 0 {
		title, first := "Caller Whale: closed agencies due for deletion (counted only)", "These closed agencies are past their 30 days to reopen. Nothing was deleted: deleting is off. What each one holds is under Agencies to delete in the staff dashboard, where it can be turned on."
		if on {
			title, first = "Caller Whale: closed agencies deleted", "These closed agencies were past their 30 days to reopen, and their data was deleted (or refused by a legal hold, or to be tried again). What each one held is under Agencies to delete in the staff dashboard."
		}
		if s.tellFounders(ctx, title, append([]string{first}, due...)) {
			_, _ = s.db.Exec(ctx, `UPDATE agency_deletion_checks SET founders_told = true WHERE NOT founders_told`)
		}
	}
}

// checkClosedAgency counts what one agency holds if it is closed and past its day, and deletes it when deleting is on. newlyDue is true
// the first time it is found due, and each time deleting it changes how it stands.
func (s *server) checkClosedAgency(ctx context.Context, a graceAgency, on bool) (name string, newlyDue bool, err error) {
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
	var mode string
	switch err = s.db.QueryRow(ctx, `SELECT checked_at, founders_told, mode FROM agency_deletion_checks WHERE org_id = $1`, a.OrgID).Scan(&checked, &told, &mode); {
	case err == nil && mode == "deleted":
		return name, false, nil // done; the row stays as the record
	case err == nil && t-checked < 20*3600 && !(on && mode == "dry_run"):
		return name, false, nil // counted today already (turning deleting on does not wait for tomorrow)
	case err == nil:
	case errors.Is(err, pgx.ErrNoRows):
		err = nil
	default:
		return "", false, err
	}
	before := mode
	report := s.countAgencyData(ctx, a.OrgID)
	mode = "dry_run"
	var deletedAt *int64
	if on {
		mode = s.deleteAgency(ctx, a.OrgID, report)
		if mode == "deleted" {
			deletedAt = &t
			log.Printf("INFO agency %s (%s) was deleted: closed and past its 30 days to reopen", a.OrgID, name)
		}
	}
	if mode != before {
		told = false // how it stands changed: the founders hear of it
	}
	raw, _ := json.Marshal(report)
	_, err = s.db.Exec(ctx, `INSERT INTO agency_deletion_checks (org_id, name, due_at, checked_at, mode, report, deleted_at, founders_told) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (org_id) DO UPDATE SET name = excluded.name, due_at = excluded.due_at, checked_at = excluded.checked_at, mode = excluded.mode,
			report = excluded.report, deleted_at = excluded.deleted_at, founders_told = excluded.founders_told`,
		a.OrgID, name, standing.DeleteAt, t, mode, raw, deletedAt, told)
	return name, err == nil && !told, err
}

// deleteAgency deletes the agency in every source once the count is complete, crm-core first (it holds the legal hold). It writes what
// happened into the report and gives the mode: deleted, refused (a legal hold) or failed (tried again the next day).
func (s *server) deleteAgency(ctx context.Context, org string, report map[string]any) string {
	report["mode"] = "deleted"
	if report["complete"] != true {
		report["mode"], report["why"] = "failed", "Not every service answered, or a table could not be counted: nothing was deleted, and it is tried again tomorrow."
		return "failed"
	}
	sources := s.agencyDataSources()
	slices.SortStableFunc(sources, func(a, b agencyDataSource) int {
		return boolOrder(a.name != "crm-core") - boolOrder(b.name != "crm-core")
	})
	deleted := []string{}
	for _, src := range sources {
		var got struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		status, err := postJSONStatus(ctx, src.url+"/internal/v1/agency-data/"+org+"/delete", src.token, &got)
		switch {
		case err == nil && status == http.StatusOK:
			deleted = append(deleted, src.name)
		case err == nil && status == http.StatusConflict && got.Code == "legal_hold":
			report["mode"], report["why"], report["deleted_in"] = "refused", "Under a legal hold: "+got.Message, deleted
			return "refused"
		default:
			if err == nil {
				err = fmt.Errorf("answered %d", status)
			}
			report["mode"], report["why"], report["deleted_in"] = "failed", src.name+" "+err.Error()+": tried again tomorrow.", deleted
			return "failed"
		}
	}
	report["deleted_in"] = deleted
	return "deleted"
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}

// postJSONStatus sends an empty POST and reads the JSON answer, whatever its status.
func postJSONStatus(ctx context.Context, url, token string, into any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return 0, fmt.Errorf("could not be reached")
	}
	defer res.Body.Close()
	_ = json.NewDecoder(res.Body).Decode(into)
	return res.StatusCode, nil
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
		"not_asked":          "billing (invoices: kept), auth (sign-in accounts: people may belong to other workspaces), authz (the workspace record, closed)",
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
	on, err := s.deletionOn(r.Context())
	if err != nil {
		return err
	}
	var by string
	var at int64
	if err = s.db.QueryRow(r.Context(), `SELECT changed_by, changed_at FROM agency_deletion_switch`).Scan(&by, &at); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	rows, err := s.db.Query(r.Context(), `SELECT org_id, name, due_at, checked_at, mode, report, deleted_at FROM agency_deletion_checks ORDER BY due_at`)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var org, name, mode string
		var due, checked int64
		var deleted *int64
		var report map[string]any
		if err = rows.Scan(&org, &name, &due, &checked, &mode, &report, &deleted); err != nil {
			return err
		}
		list = append(list, map[string]any{"org_id": org, "name": name, "due_at": due, "checked_at": checked, "mode": mode, "report": report, "deleted_at": deleted})
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agencies": list, "on": on, "changed_by": by, "changed_at": at})
	return nil
}

// setAgencyDeletion answers PUT /v1/admin/agency-deletion-switch {on}: founders and system admins turn deleting closed agencies on or off.
// Turned on, the agencies already due are deleted right away.
func (s *server) setAgencyDeletion(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	var in struct {
		On *bool `json:"on"`
	}
	if err = readJSON(w, r, &in); err != nil {
		return err
	}
	if in.On == nil {
		return bad("Say on or off.")
	}
	by := c.Email
	if by == "" {
		by = c.Sub
	}
	if _, err = s.db.Exec(r.Context(), `INSERT INTO agency_deletion_switch (only_row, is_on, changed_by, changed_at) VALUES (true, $1, $2, $3)
		ON CONFLICT (only_row) DO UPDATE SET is_on = excluded.is_on, changed_by = excluded.changed_by, changed_at = excluded.changed_at`, *in.On, by, now()); err != nil {
		return err
	}
	log.Printf("INFO deleting closed agencies was turned %s by %s", map[bool]string{true: "on", false: "off"}[*in.On], by)
	if *in.On {
		go s.checkClosedAgencies(context.WithoutCancel(r.Context()))
	}
	writeJSON(w, http.StatusOK, map[string]any{"on": *in.On})
	return nil
}
