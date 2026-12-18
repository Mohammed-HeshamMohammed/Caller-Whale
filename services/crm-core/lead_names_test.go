package crm

import (
	"context"
	"testing"
)

func TestNamesStartWithACapital(t *testing.T) {
	for in, want := range map[string]string{"nadra rashad": "Nadra Rashad", "mcDonald": "McDonald", "": "", "sam@example.com": "sam@example.com"} {
		if got := nameCase(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// A lead's name gets its capitals in the database, however it arrives: added, renamed, or written straight into the table (imports).
func TestLeadNamesStartWithACapital(t *testing.T) {
	e := newEnv(t)
	e.seed()
	id := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": id, "name": "john mcSmith", "phone": "555-0199"}, newID(t)), "applied")
	name := func() string {
		var n string
		if err := e.admin.QueryRow(context.Background(), `SELECT name FROM crm.leads WHERE id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := name(); got != "John McSmith" {
		t.Fatalf("added: %q", got)
	}
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET name = 'mary o''neil' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if got := name(); got != "Mary O'neil" {
		t.Fatalf("renamed: %q", got)
	}
	var email string
	_ = e.admin.QueryRow(context.Background(), `SELECT crm.name_case('sam@example.com')`).Scan(&email)
	if email != "sam@example.com" {
		t.Fatalf("an email: %q", email)
	}
}
