package crm

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// mortgageForm asks whether there is a mortgage, then how much is left only after a Yes.
func mortgageForm() []formQuestion {
	return []formQuestion{
		{ID: "why", Kind: "text", Label: "Why sell?", Required: true, Long: true},
		{ID: "when", Kind: "choice", Label: "How soon?", Required: true, Options: []string{"Now", "3 months", "Later"}},
		{ID: "mortgage", Kind: "yesno", Label: "Is there a mortgage?"},
		{ID: "left", Kind: "text", Label: "How much is left?", Required: true, ShowIf: &showIf{Question: "mortgage", Answer: "yes"}},
		{ID: "repairs", Kind: "choice", Label: "What needs work?", Many: true, Options: []string{"Roof", "Kitchen", "Nothing"}},
	}
}

func TestAFormIsCheckedBeforeItIsSaved(t *testing.T) {
	if _, err := checkForm(mortgageForm()); err != nil {
		t.Fatalf("a good form: %v", err)
	}
	bad := map[string][]formQuestion{
		"no words":         {{ID: "a", Kind: "text"}},
		"unknown kind":     {{ID: "a", Kind: "date", Label: "When?"}},
		"one choice":       {{ID: "a", Kind: "choice", Label: "Pick", Options: []string{"Only"}}},
		"same choice":      {{ID: "a", Kind: "choice", Label: "Pick", Options: []string{"A", "A"}}},
		"same id":          {{ID: "a", Kind: "text", Label: "One"}, {ID: "a", Kind: "text", Label: "Two"}},
		"depends on later": {{ID: "a", Kind: "text", Label: "One", ShowIf: &showIf{Question: "b", Answer: "yes"}}, {ID: "b", Kind: "yesno", Label: "Two"}},
		"depends on text":  {{ID: "a", Kind: "text", Label: "One"}, {ID: "b", Kind: "text", Label: "Two", ShowIf: &showIf{Question: "a", Answer: "x"}}},
		"not a choice":     {{ID: "a", Kind: "choice", Label: "One", Options: []string{"A", "B"}}, {ID: "b", Kind: "text", Label: "Two", ShowIf: &showIf{Question: "a", Answer: "C"}}},
		"yes or no only":   {{ID: "a", Kind: "yesno", Label: "One"}, {ID: "b", Kind: "text", Label: "Two", ShowIf: &showIf{Question: "a", Answer: "maybe"}}},
	}
	for name, form := range bad {
		if _, err := checkForm(form); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if form, err := checkForm(nil); err != nil || form == nil || len(form) != 0 {
		t.Fatalf("no questions is no form: %v %v", form, err)
	}
}

func TestAnswersFollowTheForm(t *testing.T) {
	form := mortgageForm()
	// "How much is left?" is required but hidden without a Yes, so it is not asked for; an answer to it is dropped.
	kept, note, err := checkAnswers(form, map[string]any{"why": "Moving away", "when": []any{"Now"}, "mortgage": "no", "left": "90000"})
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 3 || strings.Contains(note, "How much") || !strings.Contains(note, "Is there a mortgage?: No") {
		t.Fatalf("a hidden question: %v %q", kept, note)
	}
	// After a Yes it shows, and it is required.
	if _, _, err := checkAnswers(form, map[string]any{"why": "Moving", "when": []any{"Now"}, "mortgage": "yes"}); err == nil || !strings.Contains(err.Error(), "How much is left?") {
		t.Fatalf("a shown required question left empty: %v", err)
	}
	if _, _, err := checkAnswers(form, map[string]any{"when": []any{"Now"}}); err == nil {
		t.Fatal("a required question left empty")
	}
	if _, _, err := checkAnswers(form, map[string]any{"why": "x", "when": []any{"Now", "Later"}}); err == nil {
		t.Fatal("two answers to a one-answer question")
	}
	if _, _, err := checkAnswers(form, map[string]any{"why": "x", "when": []any{"Tomorrow"}}); err == nil {
		t.Fatal("an answer that is not a choice")
	}
	_, note, err = checkAnswers(form, map[string]any{"why": "x", "when": "Now", "repairs": []any{"Roof", "Kitchen"}})
	if err != nil || !strings.Contains(note, "What needs work?: Roof, Kitchen") {
		t.Fatalf("several answers: %q %v", note, err)
	}
}

func TestAHandoffCarriesTheAgencysFormAnswers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.rules.grants[alice+"|"+orgA] = owner()
	// Without a form, the note is the handoff, as before.
	if status, out := e.call(alice, orgA, "GET", "/api/v1/handoff-form", nil); status != 200 || len(out["questions"].([]any)) != 0 {
		t.Fatalf("no form yet: %d %v", status, out)
	}
	if status, _ := e.call(bob, orgA, "PUT", "/api/v1/handoff-form", map[string]any{"questions": mortgageForm()}); status != 403 {
		t.Fatalf("a caller makes the form: %d", status)
	}
	if status, out := e.call(alice, orgA, "PUT", "/api/v1/handoff-form", map[string]any{"questions": []map[string]any{{"id": "a", "kind": "date", "label": "When?"}}}); status != 400 {
		t.Fatalf("a bad form: %d %v", status, out)
	}
	if status, out := e.call(alice, orgA, "PUT", "/api/v1/handoff-form", map[string]any{"questions": mortgageForm()}); status != 200 || len(out["questions"].([]any)) != 5 {
		t.Fatalf("the owner makes the form: %d %v", status, out)
	}
	if status, out := e.call(bob, orgA, "GET", "/api/v1/handoff-form", nil); status != 200 || len(out["questions"].([]any)) != 5 {
		t.Fatalf("a caller reads the form: %d %v", status, out)
	}

	lead := newID(t)
	e.want(e.op(bob, orgA, "lead.create", map[string]any{"id": lead, "name": "Form lead"}), "applied")
	if res := e.op(bob, orgA, "handoff.request", map[string]any{"lead_id": lead, "to_user": alice, "note": "Free text only"}); res["status"] != "rejected" {
		t.Fatalf("with a form, its required questions are asked: %v", res)
	}
	answers := map[string]any{"why": "Moving for work", "when": []any{"Now"}, "mortgage": "yes", "left": "90,000"}
	req := e.want(e.op(bob, orgA, "handoff.request", map[string]any{"lead_id": lead, "to_user": alice, "answers": answers, "extra": "Call after 5."}), "applied")
	var note string
	var raw []byte
	if err := e.admin.QueryRow(context.Background(), `SELECT note, answers FROM crm.handoffs WHERE id = $1`, req["id"]).Scan(&note, &raw); err != nil {
		t.Fatal(err)
	}
	var kept []keptAnswer
	_ = json.Unmarshal(raw, &kept)
	if len(kept) != 4 || kept[3].Question != "How much is left?" || !strings.Contains(note, "Why sell?: Moving for work") || !strings.HasSuffix(note, "Call after 5.") {
		t.Fatalf("the handoff keeps the answers and says them: %q %v", note, kept)
	}
	// Changing the form later does not change what was sent.
	e.call(alice, orgA, "PUT", "/api/v1/handoff-form", map[string]any{"questions": []formQuestion{}})
	_ = e.admin.QueryRow(context.Background(), `SELECT answers FROM crm.handoffs WHERE id = $1`, req["id"]).Scan(&raw)
	if !strings.Contains(string(raw), "How much is left?") {
		t.Fatalf("kept answers after the form changed: %s", raw)
	}
}
