package crm

// The agency's own handoff form (calls topic 6). The owner or an admin makes it from three kinds of question: yes or no, multiple choice
// (one answer or several) and a text box (short or long). Any question can be required, and a question can show only after a certain
// answer to an earlier yes-or-no or multiple-choice question. A question that stays hidden is never required. Until the agency makes a
// form, a handoff is the free-text note it always was.
//
// GET /api/v1/handoff-form is the form, for everyone in the agency. PUT replaces it (the owner or an admin). handoff.request checks the
// answers against it and keeps them, with each question's words, on the handoff.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

const (
	maxFormQuestions = 40
	maxQuestionWords = 200
	maxChoices       = 20
	maxChoiceWords   = 100
	maxShortAnswer   = 300
	maxLongAnswer    = 3000
)

// formQuestion is one question of the form.
type formQuestion struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"` // yesno, choice or text
	Label    string   `json:"label"`
	Required bool     `json:"required"`
	Many     bool     `json:"many,omitempty"`    // choice: several answers may be picked
	Long     bool     `json:"long,omitempty"`    // text: a long box
	Options  []string `json:"options,omitempty"` // choice: what can be picked
	ShowIf   *showIf  `json:"show_if,omitempty"`
}

// showIf shows a question only when an earlier question was answered this way ("yes", "no", or one of its choices).
type showIf struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// keptAnswer is one answer as the handoff keeps it: the question's words then, and what was answered.
type keptAnswer struct {
	Question string `json:"question"`
	Kind     string `json:"kind"`
	Answer   any    `json:"answer"`
}

// checkForm cleans a form and says what is wrong with it, if anything.
func checkForm(form []formQuestion) ([]formQuestion, error) {
	if len(form) > maxFormQuestions {
		return nil, reject("A form has up to %d questions", maxFormQuestions)
	}
	seen := map[string]formQuestion{}
	for i := range form {
		q := &form[i]
		q.ID, q.Label = strings.TrimSpace(q.ID), strings.TrimSpace(q.Label)
		n := i + 1
		if q.ID == "" || len(q.ID) > 40 {
			return nil, reject("Question %d needs an id", n)
		}
		if _, twice := seen[q.ID]; twice {
			return nil, reject("Two questions have the same id")
		}
		if q.Label == "" || len(q.Label) > maxQuestionWords {
			return nil, reject("Question %d needs its words, up to %d characters", n, maxQuestionWords)
		}
		switch q.Kind {
		case "yesno":
			q.Many, q.Long, q.Options = false, false, nil
		case "text":
			q.Many, q.Options = false, nil
		case "choice":
			q.Long = false
			var options []string
			for _, option := range q.Options {
				option = strings.TrimSpace(option)
				if option == "" {
					continue
				}
				if len(option) > maxChoiceWords {
					return nil, reject("Question %d: each choice is up to %d characters", n, maxChoiceWords)
				}
				if slices.Contains(options, option) {
					return nil, reject("Question %d has the same choice twice", n)
				}
				options = append(options, option)
			}
			if len(options) < 2 || len(options) > maxChoices {
				return nil, reject("Question %d needs 2 to %d choices", n, maxChoices)
			}
			q.Options = options
		default:
			return nil, reject("Question %d: choose yes or no, multiple choice, or a text box", n)
		}
		if q.ShowIf != nil {
			before, ok := seen[q.ShowIf.Question]
			if !ok {
				return nil, reject("Question %d can only depend on a question above it", n)
			}
			switch before.Kind {
			case "yesno":
				if q.ShowIf.Answer != "yes" && q.ShowIf.Answer != "no" {
					return nil, reject("Question %d: choose Yes or No for when it shows", n)
				}
			case "choice":
				if !slices.Contains(before.Options, q.ShowIf.Answer) {
					return nil, reject("Question %d: choose one of the earlier question's choices for when it shows", n)
				}
			default:
				return nil, reject("Question %d can only depend on a yes-or-no or multiple-choice question", n)
			}
		}
		seen[q.ID] = *q
	}
	if form == nil {
		form = []formQuestion{}
	}
	return form, nil
}

// answerWords is an answer as a list of words: a text, "yes" or "no", or the choices picked. Nothing given is an empty list.
func answerWords(value any) []string {
	switch v := value.(type) {
	case string:
		if s := strings.TrimSpace(v); s != "" {
			return []string{s}
		}
	case bool:
		if v {
			return []string{"yes"}
		}
		return []string{"no"}
	case []any:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	}
	return nil
}

// checkAnswers checks the answers to a form: every shown required question answered, each answer of its question's kind. It returns
// the answers to keep (shown questions only, in the form's order) and the note that says them in words.
func checkAnswers(form []formQuestion, given map[string]any) ([]keptAnswer, string, error) {
	answered := map[string][]string{}
	kept := []keptAnswer{}
	var lines []string
	for _, q := range form {
		if q.ShowIf != nil && !slices.Contains(answered[q.ShowIf.Question], q.ShowIf.Answer) {
			continue // hidden: never required, and anything given for it is dropped
		}
		words := answerWords(given[q.ID])
		if len(words) == 0 {
			if q.Required {
				return nil, "", reject("Answer \"%s\" first", q.Label)
			}
			continue
		}
		var answer any
		switch q.Kind {
		case "yesno":
			if len(words) != 1 || (words[0] != "yes" && words[0] != "no") {
				return nil, "", reject("Answer \"%s\" with yes or no", q.Label)
			}
			answer = words[0]
		case "choice":
			for _, word := range words {
				if !slices.Contains(q.Options, word) {
					return nil, "", reject("\"%s\" is not one of the choices for \"%s\"", word, q.Label)
				}
			}
			if !q.Many && len(words) > 1 {
				return nil, "", reject("Pick one answer for \"%s\"", q.Label)
			}
			answer = words
		case "text":
			limit := maxShortAnswer
			if q.Long {
				limit = maxLongAnswer
			}
			if len(words) != 1 || len(words[0]) > limit {
				return nil, "", reject("The answer to \"%s\" is up to %d characters", q.Label, limit)
			}
			answer = words[0]
		}
		answered[q.ID] = words
		kept = append(kept, keptAnswer{Question: q.Label, Kind: q.Kind, Answer: answer})
		shown := strings.Join(words, ", ")
		if q.Kind == "yesno" {
			shown = map[string]string{"yes": "Yes", "no": "No"}[words[0]]
		}
		lines = append(lines, fmt.Sprintf("%s: %s", q.Label, shown))
	}
	return kept, strings.Join(lines, "\n"), nil
}

func (s *server) handoffFormRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/handoff-form", s.member(s.handoffForm))
	mux.Handle("PUT /api/v1/handoff-form", s.member(s.handoffForm))
}

// handoffForm is GET (anyone in the agency) and PUT (the owner or an admin) of the agency's handoff form.
func (s *server) handoffForm(q *req) error {
	if q.sc.external() {
		return forbidden("Clients do not see the agency's handoff form.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if q.r.Method == http.MethodPut {
		if !manages(q.sc) {
			return forbidden("The owner or an admin makes the handoff form.")
		}
		var body struct {
			Questions []formQuestion `json:"questions"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		form, err := checkForm(body.Questions)
		if err != nil {
			return bad(err.Error())
		}
		raw, _ := json.Marshal(form)
		if _, err := tx.Exec(ctx, `UPDATE orgs SET handoff_form = $1::jsonb WHERE id = cw_org()`, string(raw)); err != nil {
			return err
		}
	}
	var raw json.RawMessage
	if err := tx.QueryRow(ctx, `SELECT handoff_form FROM orgs WHERE id = cw_org()`).Scan(&raw); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"questions": raw})
	return nil
}

// agencyHandoffForm is the agency's form inside an operation, or none.
func (r *run) agencyHandoffForm() ([]formQuestion, error) {
	var raw []byte
	if err := r.tx.QueryRow(r.ctx, `SELECT handoff_form FROM orgs WHERE id = cw_org()`).Scan(&raw); err != nil {
		return nil, err
	}
	var form []formQuestion
	if err := json.Unmarshal(raw, &form); err != nil {
		return nil, err
	}
	return form, nil
}
