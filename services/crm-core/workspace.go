package crm

// A whole workspace download (CRM-37). The agency's owner asks for it with their second step. The dialer sends the agency's calls
// and texts, one table at a time (it collects the waiting requests, as it does erasures). The outbox queue then builds one zip:
//   - every CRM table of the agency, each twice: CSV to open in a spreadsheet, JSON lines with every value exact;
//   - the files on leads, in a folder per lead;
//   - the dialer's tables, the same two ways;
//   - a README saying what is in it and what was left out.
// Sign-in keys, signing secrets and link addresses are left out (workspaceSecretColumns), and so are the stored bytes of any column
// (the files come as files). The zip is kept in pieces in the database for 7 days. Every request and every download is recorded.

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	workspaceChunk      = 4 << 20            // bytes in each stored piece
	workspaceKeep       = 7 * 24 * time.Hour // how long a finished download stays
	workspaceDialerWait = 30 * time.Minute   // how long the build waits for the dialer's calls and texts
	workspaceAttempts   = 3
)

// workspaceSecretColumns are left out of the download: they would let someone into the agency's account, its webhooks or its links.
var workspaceSecretColumns = map[string][]string{
	"api_keys":    {"key_hash"},
	"event_hooks": {"secret"},
	"lead_emails": {"reply_token"},
	"email_links": {"token"},
	"file_shares": {"token"},
}

var dialerTableName = regexp.MustCompile(`^[a-z_]{1,40}$`)

const workspaceExportJSON = `jsonb_build_object('id', id, 'status', status, 'calls_and_texts', dialer, 'asked_by', asked_by,
	'asked_by_label', asked_label, 'asked_at', asked_at, 'ready_at', ready_at, 'expires_at', expires_at, 'size_bytes', size_bytes,
	'tables', tables, 'downloads', downloads, 'last_download_at', last_download_at, 'error', error)`

func (s *server) workspaceRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/workspace-exports", s.member(s.listWorkspaceExports))
	mux.Handle("POST /api/v1/workspace-exports", s.member(s.askWorkspaceExport))
	mux.Handle("GET /api/v1/workspace-exports/{id}/download", s.member(s.downloadWorkspaceExport))
	mux.HandleFunc("GET /internal/v1/dialer/workspace-exports", s.dialerWorkspaceExports)
	mux.HandleFunc("PUT /internal/v1/dialer/workspace-exports/{id}/tables/{table}", s.dialerWorkspaceTable)
	mux.HandleFunc("POST /internal/v1/dialer/workspace-exports/{id}/done", s.dialerWorkspaceDone)
}

func workspaceOwner(q *req) error {
	if !isOwner(q.sc) {
		return forbidden("Only the owner downloads the whole workspace.")
	}
	if !q.sc.secondStep {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	return nil
}

// listWorkspaceExports is GET /api/v1/workspace-exports: the owner's last 20 requests, newest first.
func (s *server) listWorkspaceExports(q *req) error {
	if !isOwner(q.sc) {
		return forbidden("Only the owner downloads the whole workspace.")
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT `+workspaceExportJSON+` FROM workspace_exports WHERE org_id = $1 ORDER BY asked_at DESC LIMIT 20`, q.sc.orgID)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"exports": list})
	return nil
}

// askWorkspaceExport is POST /api/v1/workspace-exports: the owner asks for a download. One is made at a time: asking while one is
// being made answers that one.
func (s *server) askWorkspaceExport(q *req) error {
	if err := workspaceOwner(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	dialer := "waiting"
	if s.cfg.dialerToken == "" {
		dialer = "off"
	}
	var out json.RawMessage
	err := s.st.db.QueryRow(ctx, `INSERT INTO workspace_exports (org_id, asked_by, asked_label, dialer) VALUES ($1, $2, $3, $4)
		ON CONFLICT (org_id) WHERE status IN ('waiting', 'building') DO NOTHING RETURNING `+workspaceExportJSON,
		q.sc.orgID, q.sc.userID, q.sc.label, dialer).Scan(&out)
	if err == nil {
		writeJSON(q.w, http.StatusCreated, map[string]any{"export": out})
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err := s.st.db.QueryRow(ctx, `SELECT `+workspaceExportJSON+` FROM workspace_exports WHERE org_id = $1 AND status IN ('waiting', 'building')`,
		q.sc.orgID).Scan(&out); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"export": out, "already_asked": true})
	return nil
}

// downloadWorkspaceExport is GET /api/v1/workspace-exports/{id}/download: the zip, to the owner with their second step, recorded.
func (s *server) downloadWorkspaceExport(q *req) error {
	if err := workspaceOwner(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	id := q.r.PathValue("id")
	// One snapshot: a deletion that takes the download back while it is sent leaves this one whole, and one that took it back already
	// leaves nothing to send. Before, the pieces were read after the download was counted, and could be gone by then: the answer was a
	// 200 with the old length and no body (CRM-37 review).
	tx, err := s.st.beginTx(ctx, scope{orgID: q.sc.orgID}, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var size int64
	var readyAt time.Time
	var pieces int64
	err = tx.QueryRow(ctx, `SELECT size_bytes, ready_at, (SELECT count(*) FROM workspace_export_chunks c WHERE c.export_id = x.id AND c.part = 'zip')
		FROM workspace_exports x WHERE id = $1 AND org_id = $2 AND status = 'ready' AND expires_at > now()`, nullID(id), q.sc.orgID).Scan(&size, &readyAt, &pieces)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && pieces != (size+workspaceChunk-1)/workspaceChunk {
		return notFound("No download is ready with that id; it may have expired.")
	}
	if err != nil {
		return err
	}
	tag, err := s.st.db.Exec(ctx, `UPDATE workspace_exports SET downloads = downloads + 1, last_download_at = now(), last_download_by = $3
		WHERE id = $1 AND org_id = $2 AND status = 'ready'`, id, q.sc.orgID, q.sc.userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("No download is ready with that id; it may have expired.")
	}
	rows, err := tx.Query(ctx, `SELECT data FROM workspace_export_chunks WHERE export_id = $1 AND part = 'zip' ORDER BY n`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	// A large zip takes longer than the server's usual five minutes to send.
	_ = http.NewResponseController(q.w).SetWriteDeadline(time.Time{})
	h := q.w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="callerwhale-workspace-%s.zip"`, readyAt.UTC().Format("2006-01-02")))
	h.Set("Content-Length", fmt.Sprint(size))
	h.Set("Cache-Control", "no-store")
	q.w.WriteHeader(http.StatusOK)
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			log.Printf("WARN sending a workspace download: %v", err)
			return nil
		}
		if _, err := q.w.Write(data); err != nil {
			return nil // the person went away
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("WARN sending a workspace download: %v", err)
	}
	return nil
}

// dialerWorkspaceExports is GET /internal/v1/dialer/workspace-exports: the requests waiting for the dialer's calls and texts.
func (s *server) dialerWorkspaceExports(w http.ResponseWriter, r *http.Request) {
	if !s.fromDialer(w, r) {
		return
	}
	rows, err := s.st.db.Query(r.Context(), `SELECT jsonb_build_object('id', id, 'org_id', org_id) FROM workspace_exports x
		WHERE status = 'waiting' AND dialer = 'waiting' AND `+noErasureWaiting+` ORDER BY asked_at LIMIT 20`)
	if err != nil {
		writeError(w, err)
		return
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exports": list})
}

// waitingForDialer is the agency of a request still waiting for the dialer, or a refusal; q is the pool or, under the workspace lock,
// the upload's own transaction. A request whose agency has a deletion the dialer has not yet carried out is not waiting (CRM-37 review).
func waitingForDialer(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id string) (string, error) {
	var org string
	err := q.QueryRow(ctx, `SELECT org_id::text FROM workspace_exports x WHERE id = $1 AND status = 'waiting' AND dialer = 'waiting' AND `+noErasureWaiting,
		nullID(id)).Scan(&org)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", &apiError{http.StatusConflict, "not_waiting", "That download no longer waits for the dialer."}
	}
	return org, err
}

// dialerWorkspaceTable is PUT /internal/v1/dialer/workspace-exports/{id}/tables/{table}: one of the dialer's tables, gzipped JSON
// lines (the column names first, then one row per line). Sending a table again replaces it.
func (s *server) dialerWorkspaceTable(w http.ResponseWriter, r *http.Request) {
	if !s.fromDialer(w, r) {
		return
	}
	ctx := r.Context()
	id, table := r.PathValue("id"), r.PathValue("table")
	if !dialerTableName.MatchString(table) {
		writeError(w, bad("A table name is lowercase letters and underscores."))
		return
	}
	org, err := waitingForDialer(ctx, s.st.db, id)
	if err != nil {
		writeError(w, err)
		return
	}
	_ = http.NewResponseController(w).SetReadDeadline(time.Time{})
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	before, err := deletionsCarriedOut(ctx, tx, org)
	if err != nil {
		writeError(w, err)
		return
	}
	part := "dialer/" + table
	if _, err := tx.Exec(ctx, `DELETE FROM workspace_export_chunks WHERE export_id = $1 AND part = $2`, id, part); err != nil {
		writeError(w, err)
		return
	}
	cw := &chunkWriter{ctx: ctx, tx: tx, id: id, org: org, part: part}
	n, err := io.Copy(cw, http.MaxBytesReader(w, r.Body, 16<<30))
	if err == nil {
		err = cw.flush()
	}
	// A deletion carried out while the table was coming in took the request back: what the dialer read may name the person.
	if err == nil {
		err = lockWorkspace(ctx, tx, org)
	}
	if err == nil {
		_, err = waitingForDialer(ctx, tx, id)
	}
	if err == nil {
		var now int
		if now, err = deletionsCarriedOut(ctx, tx, org); err == nil && now != before {
			err = &apiError{http.StatusConflict, "not_waiting", "A person's data was deleted while the table came in: send it again."}
		}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"table": table, "bytes": n})
}

// dialerWorkspaceDone is POST /internal/v1/dialer/workspace-exports/{id}/done: every table was sent; the build can start.
func (s *server) dialerWorkspaceDone(w http.ResponseWriter, r *http.Request) {
	if !s.fromDialer(w, r) {
		return
	}
	ctx := r.Context()
	id := r.PathValue("id")
	org, err := waitingForDialer(ctx, s.st.db, id)
	if err != nil {
		writeError(w, err)
		return
	}
	// Only with the tables it sent, read under the agency's row security and the workspace lock: a deletion in between removed them,
	// and then the request waits for them again (CRM-37 review).
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	if err := lockWorkspace(ctx, tx, org); err != nil {
		writeError(w, err)
		return
	}
	tag, err := tx.Exec(ctx, `UPDATE workspace_exports x SET dialer = 'included' WHERE id = $1 AND status = 'waiting' AND dialer = 'waiting'
		AND `+noErasureWaiting+` AND EXISTS (SELECT 1 FROM workspace_export_chunks c WHERE c.export_id = x.id AND c.part LIKE 'dialer/%')`, nullID(id))
	if err == nil && tag.RowsAffected() == 0 {
		err = &apiError{http.StatusConflict, "not_waiting", "That download no longer waits for the dialer."}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "included"})
}

// chunkWriter stores what is written to it in pieces of workspaceChunk bytes.
type chunkWriter struct {
	ctx           context.Context
	tx            pgx.Tx
	id, org, part string
	n             int
	buf           []byte
	size          int64
}

func (c *chunkWriter) Write(p []byte) (int, error) {
	written := len(p)
	for len(p) > 0 {
		room := workspaceChunk - len(c.buf)
		if room > len(p) {
			room = len(p)
		}
		c.buf = append(c.buf, p[:room]...)
		p = p[room:]
		if len(c.buf) == workspaceChunk {
			if err := c.flush(); err != nil {
				return 0, err
			}
		}
	}
	return written, nil
}

func (c *chunkWriter) flush() error {
	if len(c.buf) == 0 {
		return nil
	}
	if _, err := c.tx.Exec(c.ctx, `INSERT INTO workspace_export_chunks (export_id, org_id, part, n, data) VALUES ($1, $2, $3, $4, $5)`,
		c.id, c.org, c.part, c.n, c.buf); err != nil {
		return err
	}
	c.size += int64(len(c.buf))
	c.n++
	c.buf = c.buf[:0]
	return nil
}

// chunkReader reads the pieces of one part back, one query per piece.
type chunkReader struct {
	ctx      context.Context
	tx       pgx.Tx
	id, part string
	n        int
	buf      []byte
	done     bool
}

func (c *chunkReader) Read(p []byte) (int, error) {
	for len(c.buf) == 0 {
		if c.done {
			return 0, io.EOF
		}
		err := c.tx.QueryRow(c.ctx, `SELECT data FROM workspace_export_chunks WHERE export_id = $1 AND part = $2 AND n = $3`, c.id, c.part, c.n).Scan(&c.buf)
		if errors.Is(err, pgx.ErrNoRows) {
			c.done = true
			continue
		}
		if err != nil {
			return 0, err
		}
		c.n++
	}
	n := copy(p, c.buf)
	c.buf = c.buf[n:]
	return n, nil
}

type workspaceJob struct {
	id, org, askedBy, askedLabel, dialer string
	askedAt                              time.Time
	build                                string // this build's id: a build only finishes the request it started (CRM-37 review)
}

// errWorkspaceStale is a build or a dialer upload that overlapped a deletion carried out on request: what it read may name the person,
// so it is thrown away (CRM-37 review).
var errWorkspaceStale = errors.New("a person's data was deleted on request while this was being made")

// lockWorkspace serialises, for one agency, a deletion carried out on request with the last step of a build and of a dialer upload
// (CRM-37 review). Each of those counts the agency's deletions when it starts and again under this lock; a deletion takes the lock
// before it takes back the downloads, so either it sees what was committed before, or the build or upload sees the deletion.
func lockWorkspace(ctx context.Context, tx pgx.Tx, org string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('workspace:' || $1, 0))`, org)
	return err
}

// deletionsCarriedOut is the number of the agency's deletions carried out on request, as tx sees them.
func deletionsCarriedOut(ctx context.Context, tx pgx.Tx, org string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM data_requests WHERE org_id = $1 AND status = 'deleted'`, org).Scan(&n)
	return n, err
}

// noErasureWaiting is SQL true when the dialer has carried out every deletion of the agency (x.org_id): until then its tables may still
// name the person, so it is not asked for them and they are refused (CRM-37 review).
const noErasureWaiting = `NOT EXISTS (SELECT 1 FROM dialer_erasures e WHERE e.org_id = x.org_id)`

// buildWorkspaceExports is the queue's minute task: expired downloads go, a build that stopped half way is tried again, and the
// oldest request that is due is built.
func (s *server) buildWorkspaceExports(ctx context.Context) error {
	if err := s.expireWorkspaceExports(ctx); err != nil {
		return err
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE workspace_exports SET status = CASE WHEN attempts >= $1 THEN 'failed' ELSE 'waiting' END,
			error = CASE WHEN attempts >= $1 THEN 'The download could not be made. Ask for it again.' ELSE error END
		WHERE status = 'building' AND building_since < now() - interval '40 minutes'`, workspaceAttempts); err != nil {
		return err
	}
	// One build a run: a second one started late in the run's 25 minutes was cut off and used up one of its tries for nothing
	// (CRM-37 review). The next run, a minute later, takes the next request.
	var j workspaceJob
	err := s.st.db.QueryRow(ctx, `UPDATE workspace_exports SET status = 'building', building_since = now(), attempts = attempts + 1, build_id = gen_random_uuid(),
			dialer = CASE WHEN dialer = 'waiting' THEN 'missing' ELSE dialer END
		WHERE id = (SELECT id FROM workspace_exports WHERE status = 'waiting' AND (dialer <> 'waiting' OR asked_at < now() - make_interval(mins => $1))
			ORDER BY asked_at LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id::text, org_id::text, asked_by::text, asked_label, dialer, asked_at, build_id::text`, int(workspaceDialerWait/time.Minute)).
		Scan(&j.id, &j.org, &j.askedBy, &j.askedLabel, &j.dialer, &j.askedAt, &j.build)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.buildWorkspace(ctx, j); errors.Is(err, errWorkspaceStale) {
		// Made again from after the deletion, and the try is not counted. A request the deletion took back is already waiting; one
		// asked for while it was carried out is still this build's.
		log.Printf("INFO workspace download %s is made again: %v", j.id, err)
		if _, uerr := s.st.db.Exec(context.WithoutCancel(ctx), `UPDATE workspace_exports SET status = 'waiting', build_id = NULL, building_since = NULL,
				attempts = greatest(attempts - 1, 0) WHERE id = $1 AND status = 'building' AND build_id = $2`, j.id, j.build); uerr != nil {
			return uerr
		}
	} else if err != nil {
		log.Printf("WARN building workspace download %s: %v", j.id, err)
		if _, uerr := s.st.db.Exec(context.WithoutCancel(ctx), `UPDATE workspace_exports SET
				status = CASE WHEN attempts >= $2 THEN 'failed' ELSE 'waiting' END,
				error = CASE WHEN attempts >= $2 THEN 'The download could not be made. Ask for it again.' ELSE error END
			WHERE id = $1 AND status = 'building' AND build_id = $3`, j.id, workspaceAttempts, j.build); uerr != nil {
			return uerr
		}
	}
	return nil
}

// expireWorkspaceExports removes the bytes of downloads past their 7 days and of failed ones; the record of each stays.
func (s *server) expireWorkspaceExports(ctx context.Context) error {
	rows, err := s.st.db.Query(ctx, `SELECT id::text, org_id::text FROM workspace_exports
		WHERE (status = 'ready' AND expires_at <= now()) OR (status = 'failed' AND building_since IS NOT NULL)`) // a failed one's leftovers go once
	if err != nil {
		return err
	}
	type gone struct{ id, org string }
	var list []gone
	for rows.Next() {
		var g gone
		if err := rows.Scan(&g.id, &g.org); err != nil {
			rows.Close()
			return err
		}
		list = append(list, g)
	}
	rows.Close()
	for _, g := range list {
		tx, err := s.st.begin(ctx, scope{orgID: g.org})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM workspace_export_chunks WHERE export_id = $1`, g.id)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE workspace_exports SET status = CASE WHEN status = 'ready' THEN 'expired' ELSE status END,
				building_since = CASE WHEN status = 'failed' THEN NULL ELSE building_since END WHERE id = $1`, g.id)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		tx.Rollback(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

// buildWorkspace makes one download: it reads one snapshot of the agency and writes the zip in the same transaction that marks it
// ready, so a build that stops leaves nothing half made.
func (s *server) buildWorkspace(ctx context.Context, j workspaceJob) error {
	read, err := s.st.beginTx(ctx, scope{orgID: j.org}, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer read.Rollback(ctx)
	before, err := deletionsCarriedOut(ctx, read, j.org) // the first read: it fixes the snapshot every table is read from
	if err != nil {
		return err
	}
	write, err := s.st.begin(ctx, scope{orgID: j.org})
	if err != nil {
		return err
	}
	defer write.Rollback(ctx)
	if _, err := write.Exec(ctx, `DELETE FROM workspace_export_chunks WHERE export_id = $1 AND part = 'zip'`, j.id); err != nil {
		return err
	}
	out := &chunkWriter{ctx: ctx, tx: write, id: j.id, org: j.org, part: "zip"}
	zw := zip.NewWriter(out)
	counts := map[string]int{}

	tables, err := agencyTables(ctx, read)
	if err != nil {
		return err
	}
	for _, t := range tables {
		cols, dropped, err := workspaceColumns(ctx, read, t)
		if err != nil {
			return err
		}
		sql := `SELECT to_jsonb(x) - $1::text[] FROM crm.` + pgx.Identifier{t}.Sanitize() + ` x`
		n, err := writeTable(zw, "crm/"+t, cols, func(row func([]byte) error) error {
			rows, err := read.Query(ctx, sql, dropped)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var raw []byte
				if err := rows.Scan(&raw); err != nil {
					return err
				}
				if err := row(raw); err != nil {
					return err
				}
			}
			return rows.Err()
		})
		if err != nil {
			return fmt.Errorf("table %s: %w", t, err)
		}
		counts["crm/"+t] = n
	}

	files, err := writeLeadFiles(ctx, read, zw)
	if err != nil {
		return fmt.Errorf("the files on leads: %w", err)
	}
	counts["files"] = files

	if j.dialer == "included" {
		rows, err := read.Query(ctx, `SELECT DISTINCT part FROM workspace_export_chunks WHERE export_id = $1 AND part LIKE 'dialer/%' ORDER BY 1`, j.id)
		if err != nil {
			return err
		}
		parts, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, part := range parts {
			n, err := writeDialerTable(ctx, read, zw, j.id, part)
			if err != nil {
				return fmt.Errorf("%s: %w", part, err)
			}
			counts[part] = n
		}
	}

	var agency string
	_ = read.QueryRow(ctx, `SELECT name FROM orgs WHERE id = $1`, j.org).Scan(&agency)
	readme, err := zw.Create("README.txt")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(readme, workspaceReadme(agency, j, s.now().UTC(), counts)); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := out.flush(); err != nil {
		return err
	}
	if _, err := write.Exec(ctx, `DELETE FROM workspace_export_chunks WHERE export_id = $1 AND part <> 'zip'`, j.id); err != nil {
		return err
	}
	if s.workspaceBuilt != nil {
		s.workspaceBuilt()
	}
	if err := lockWorkspace(ctx, write, j.org); err != nil {
		return err
	}
	if now, err := deletionsCarriedOut(ctx, write, j.org); err != nil {
		return err
	} else if now != before {
		return errWorkspaceStale
	}
	rawCounts, _ := json.Marshal(counts)
	tag, err := write.Exec(ctx, `UPDATE workspace_exports SET status = 'ready', ready_at = now(), expires_at = now() + make_interval(days => $2),
		size_bytes = $3, tables = $4, error = '' WHERE id = $1 AND status = 'building' AND build_id = $5`,
		j.id, int(workspaceKeep/(24*time.Hour)), out.size, string(rawCounts), j.build)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("the request changed while it was being built")
	}
	if err := write.Commit(ctx); err != nil {
		return err
	}
	// A deletion may have taken it back the moment the lock was let go: then there is nothing to tell (CRM-37 review).
	var ready bool
	if err := s.st.db.QueryRow(ctx, `SELECT status = 'ready' FROM workspace_exports WHERE id = $1 AND build_id = $2`, j.id, j.build).Scan(&ready); err == nil && ready {
		s.tellWorkspaceReady(context.WithoutCancel(ctx), j)
	}
	return nil
}

// withdrawWorkspaceExports is called, in its transaction, when a person's data is deleted on request: a whole workspace download made
// before it still held them for up to 7 days (CRM-37 review). Under the agency's workspace lock, so a build or a dialer upload that
// read before the deletion either finished before this (and is taken back here) or is thrown away after it:
//   - a ready download is taken back and the reason recorded;
//   - one waiting or being built starts again, without the dialer's tables it already had, and the try is not counted;
//   - every stored piece of the agency's downloads goes, a failed one's too.
// The dialer is asked for its tables again only once it has carried out its own part of the deletion (noErasureWaiting).
func withdrawWorkspaceExports(ctx context.Context, tx pgx.Tx, org string) error {
	if err := lockWorkspace(ctx, tx, org); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE workspace_exports SET build_id = NULL,
			status = CASE WHEN status = 'ready' THEN 'expired' ELSE 'waiting' END,
			expires_at = CASE WHEN status = 'ready' THEN now() ELSE expires_at END,
			error = CASE WHEN status = 'ready' THEN 'Taken back: a person''s data was deleted on request after it was made. Ask for a new download.' ELSE error END,
			building_since = CASE WHEN status = 'ready' THEN building_since END,
			attempts = CASE WHEN status = 'building' THEN greatest(attempts - 1, 0) ELSE attempts END,
			dialer = CASE WHEN status <> 'ready' AND dialer = 'included' THEN 'waiting' ELSE dialer END
		WHERE org_id = $1 AND status IN ('waiting', 'building', 'ready')`, org); err != nil {
		return fmt.Errorf("workspace downloads: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM workspace_export_chunks WHERE org_id = $1`, org); err != nil {
		return fmt.Errorf("workspace downloads: %w", err)
	}
	return nil
}

// workspaceColumns are a table's columns in order, without stored bytes or secrets, and the ones left out.
func workspaceColumns(ctx context.Context, tx pgx.Tx, table string) (keep, dropped []string, err error) {
	rows, err := tx.Query(ctx, `SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = 'crm' AND table_name = $1
		ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	secret := workspaceSecretColumns[table]
	for rows.Next() {
		var name, kind string
		if err := rows.Scan(&name, &kind); err != nil {
			return nil, nil, err
		}
		if kind == "bytea" || slices.Contains(secret, name) {
			dropped = append(dropped, name)
		} else {
			keep = append(keep, name)
		}
	}
	if dropped == nil {
		dropped = []string{}
	}
	return keep, dropped, rows.Err()
}

// writeTable puts one table in the zip twice, from two reads of the same rows: name.jsonl (one JSON object per line, exact) and
// name.csv (the columns in order). It answers the number of rows.
func writeTable(zw *zip.Writer, name string, cols []string, each func(row func([]byte) error) error) (int, error) {
	w, err := zw.Create(name + ".jsonl")
	if err != nil {
		return 0, err
	}
	n := 0
	if err := each(func(raw []byte) error {
		n++
		if _, err := w.Write(raw); err != nil {
			return err
		}
		_, err := w.Write([]byte{'\n'})
		return err
	}); err != nil {
		return 0, err
	}
	w, err = zw.Create(name + ".csv")
	if err != nil {
		return 0, err
	}
	c := csv.NewWriter(w)
	if err := c.Write(cols); err != nil {
		return 0, err
	}
	record := make([]string, len(cols))
	if err := each(func(raw []byte) error {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		for i, col := range cols {
			record[i] = csvCell(m[col])
		}
		return c.Write(record)
	}); err != nil {
		return 0, err
	}
	c.Flush()
	return n, c.Error()
}

// csvCell writes a JSON value as a spreadsheet cell: text as it is (a formula's first character kept as text), numbers and
// true/false as written, nested values as JSON, nothing for null.
func csvCell(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return string(raw)
		}
		if formulaLike(s) {
			return "'" + s
		}
		return s
	}
	return string(raw)
}

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

// writeLeadFiles puts every file on a lead in the zip, as files/<lead>/<file id>-<name>, one file read at a time.
func writeLeadFiles(ctx context.Context, tx pgx.Tx, zw *zip.Writer) (int, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, lead_id::text, name, created_at FROM lead_files ORDER BY lead_id, created_at`)
	if err != nil {
		return 0, err
	}
	type file struct {
		id, lead, name string
		at             time.Time
	}
	var list []file
	for rows.Next() {
		var f file
		if err := rows.Scan(&f.id, &f.lead, &f.name, &f.at); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, f := range list {
		var body []byte
		if err := tx.QueryRow(ctx, `SELECT body FROM lead_files WHERE id = $1`, f.id).Scan(&body); err != nil {
			return 0, err
		}
		name := strings.Trim(unsafeFileChars.ReplaceAllString(f.name, "_"), " .")
		if len(name) > 100 {
			name = name[len(name)-100:]
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "files/" + f.lead + "/" + f.id + "-" + name, Method: zip.Deflate, Modified: f.at})
		if err != nil {
			return 0, err
		}
		if _, err := w.Write(body); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}

// writeDialerTable puts one of the dialer's tables in the zip, from the gzipped JSON lines it sent: the column names, then the rows.
func writeDialerTable(ctx context.Context, tx pgx.Tx, zw *zip.Writer, id, part string) (int, error) {
	open := func() (*bufio.Reader, func(), []string, error) {
		gz, err := gzip.NewReader(&chunkReader{ctx: ctx, tx: tx, id: id, part: part})
		if err != nil {
			return nil, nil, nil, err
		}
		br := bufio.NewReaderSize(gz, 1<<20)
		first, err := br.ReadBytes('\n')
		if err != nil && !(errors.Is(err, io.EOF) && len(first) > 0) {
			gz.Close()
			return nil, nil, nil, fmt.Errorf("no column names: %w", err)
		}
		var cols []string
		if err := json.Unmarshal(first, &cols); err != nil {
			gz.Close()
			return nil, nil, nil, fmt.Errorf("the column names: %w", err)
		}
		return br, func() { gz.Close() }, cols, nil
	}
	_, done, cols, err := open()
	if err != nil {
		return 0, err
	}
	done()
	return writeTable(zw, part, cols, func(row func([]byte) error) error {
		br, done, _, err := open()
		if err != nil {
			return err
		}
		defer done()
		for {
			line, err := br.ReadBytes('\n')
			if line = bytes.TrimSpace(line); len(line) > 0 {
				if rerr := row(line); rerr != nil {
					return rerr
				}
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
		}
	})
}

func workspaceReadme(agency string, j workspaceJob, made time.Time, counts map[string]int) string {
	var b strings.Builder
	if agency == "" {
		agency = "your agency"
	}
	asker := j.askedLabel
	if asker == "" {
		asker = "the owner"
	}
	fmt.Fprintf(&b, "Caller Whale: the whole workspace of %s\r\n", agency)
	fmt.Fprintf(&b, "Asked for by %s on %s UTC; made %s UTC.\r\n\r\n", asker, j.askedAt.UTC().Format("2006-01-02 15:04"), made.Format("2006-01-02 15:04"))
	b.WriteString("crm/     Every table of the CRM, each twice: .csv to open in a spreadsheet, and .jsonl (one JSON object per line) with every value exact.\r\n")
	b.WriteString("files/   The files on leads, in a folder for each lead.\r\n")
	switch j.dialer {
	case "included":
		b.WriteString("dialer/  The calls and texts, the same two ways.\r\n")
	case "missing":
		b.WriteString("dialer/  Not included: the dialer did not send the calls and texts in time. Ask for a new download to try again.\r\n")
	default:
		b.WriteString("dialer/  Not included: no dialer is connected.\r\n")
	}
	b.WriteString("\r\nLeft out on purpose: sign-in keys, webhook signing secrets, the addresses of shared-file and email links, and calendar tokens.\r\n")
	b.WriteString("In the CSV files a text cell that a spreadsheet could run (one that starts with = + - @, a tab or a return) begins with ' so it is kept as text.\r\n\r\nRows in each file:\r\n")
	names := make([]string, 0, len(counts))
	for k := range counts {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Fprintf(&b, "  %-50s %d\r\n", k, counts[k])
	}
	return b.String()
}

// tellWorkspaceReady tells the person who asked that the download is ready.
func (s *server) tellWorkspaceReady(ctx context.Context, j workspaceJob) {
	send := s.noticer
	if send == nil {
		send = s.sendNotice
	}
	if err := send(ctx, map[string]any{"user_ids": []string{j.askedBy}, "category": "account", "org_id": j.org, "kind": "workspace.download_ready",
		"group": j.id, "text": "Your workspace download is ready. You can download it for 7 days.", "link": "settings/workspace-download"}); err != nil {
		log.Printf("WARN workspace download notice: %v", err)
	}
}
