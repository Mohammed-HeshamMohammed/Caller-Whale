package crm

// What every agency's calls run on, as Caller Whale's owner picks it in the management dashboard. The dialer asks for the choices and
// follows them from the next call (services/telnyx/owner_choices.go).

import (
	"context"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// platformChoices are the choices and the values each may have; "" is the usual one.
var platformChoices = map[string][]string{
	// The speech engine's level (package pace in engines/speech-engine). "": automatic.
	"captions": {"", "light", "fast", "best"},
	// What tells a voicemail from a person: our own detector (package detect in engines/speech-engine), Telnyx's standard or premium
	// detection, or nothing. "": as the dialer's server is set (TELNYX_AMD).
	"voicemail": {"", "own", "standard", "premium", "off"},
}

func (s *server) platformChoiceRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/choices", s.user(s.staffChoices))
	mux.Handle("PUT /api/v1/platform/choices/{name}", s.user(s.staffSetChoice))
	mux.HandleFunc("GET /internal/v1/dialer/choices", s.dialerChoices)
}

type platformChoice struct {
	Value     string     `json:"value"`
	ChangedBy string     `json:"changed_by"`
	ChangedAt *time.Time `json:"changed_at"`
}

// choices is every choice, the ones never changed included.
func (s *server) choices(ctx context.Context) (map[string]platformChoice, error) {
	out := map[string]platformChoice{}
	for name := range platformChoices {
		out[name] = platformChoice{}
	}
	rows, err := s.st.db.Query(ctx, `SELECT name, value, changed_by, changed_at FROM platform_choices`)
	if err != nil {
		return nil, err
	}
	var name string
	var c platformChoice
	_, err = pgx.ForEachRow(rows, []any{&name, &c.Value, &c.ChangedBy, &c.ChangedAt}, func() error {
		if slices.Contains(platformChoices[name], c.Value) {
			out[name] = c
		}
		return nil
	})
	return out, err
}

// staffChoices is GET /api/v1/platform/choices: the choices, who set them, and whether this person may change them.
func (s *server) staffChoices(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	p, err := s.rules.people(q.r.Context(), q.c.Sub)
	if err != nil {
		return err
	}
	all, err := s.choices(q.r.Context())
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"choices": all, "can_change": p.PlatformRole == "owner"})
	return nil
}

// staffSetChoice is PUT /api/v1/platform/choices/{name} {value}: the platform's owner, with the second step passed.
func (s *server) staffSetChoice(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	ctx, name := q.r.Context(), q.r.PathValue("name")
	p, err := s.rules.people(ctx, q.c.Sub)
	if err != nil {
		return err
	}
	if p.PlatformRole != "owner" {
		return forbidden("Only Caller Whale's owner picks this.")
	}
	values, known := platformChoices[name]
	if !known {
		return notFound("No such choice.")
	}
	var body struct {
		Value *string `json:"value"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Value == nil || !slices.Contains(values, *body.Value) {
		return bad("Pick one of the choices shown.")
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO platform_choices (name, value, changed_by) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET value = excluded.value, changed_by = excluded.changed_by, changed_at = now()`, name, *body.Value, label(q.c)); err != nil {
		return err
	}
	log.Printf("INFO the platform's %s choice set to %q by %s", name, *body.Value, q.c.Sub)
	return s.staffChoices(q)
}

// dialerChoices is GET /internal/v1/dialer/choices, for the dialer only: each choice's value by name.
func (s *server) dialerChoices(w http.ResponseWriter, r *http.Request) {
	if !s.fromDialer(w, r) {
		return
	}
	all, err := s.choices(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	values := map[string]string{}
	for name, c := range all {
		values[name] = c.Value
	}
	writeJSON(w, http.StatusOK, values)
}
