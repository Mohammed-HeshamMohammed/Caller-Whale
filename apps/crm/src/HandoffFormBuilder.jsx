import { useEffect, useState } from "react";
import { ArrowDown, ArrowUp, Plus, Trash } from "@phosphor-icons/react";
import { api } from "./remote/api.ts";
import { useCrm } from "./context.jsx";
import { KIND_NAMES, cleanForm, formProblem, newQuestion } from "./handoff-form.ts";
import { Button, Card, Checkbox, Field, Select } from "./ui.jsx";

// The agency's own handoff form (calls topic 6), made by the owner or an admin. Callers fill it when a lead is qualified; until there is
// one, a handoff is a free-text note.
export function HandoffFormBuilder({ notify }) {
  const { state, dispatch } = useCrm();
  // A real workspace keeps the form on the server; the demo keeps it in its own state.
  const store = state.remote
    ? { read: () => api.handoffForm(), write: questions => api.saveHandoffForm(questions) }
    : { read: async () => ({ questions: state.handoffForm || [] }), write: async questions => (dispatch({ type: "HANDOFF_FORM", questions }), { questions }) };
  const [form, setForm] = useState(null);
  const [saved, setSaved] = useState("[]");
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  useEffect(() => {
    let live = true;
    store
      .read()
      .then(value => {
        if (!live) return;
        setForm(value.questions || []);
        setSaved(JSON.stringify(value.questions || []));
      })
      .catch(() => live && setProblem("The handoff form could not be loaded. Try again in a moment."));
    return () => {
      live = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- read once when the page opens
  }, []);
  if (!form) return problem ? <Card title="Handoff form"><p className="muted">{problem}</p></Card> : null;

  const change = (index, patch) => setForm(form.map((question, at) => (at === index ? { ...question, ...patch } : question)));
  const move = (index, by) => {
    const next = [...form];
    const [question] = next.splice(index, 1);
    next.splice(index + by, 0, question);
    // A question can only depend on one above it: moving it above that one drops the condition.
    setForm(next.map((item, at) => (item.show_if && !next.slice(0, at).some(earlier => earlier.id === item.show_if.question) ? { ...item, show_if: null } : item)));
  };
  const remove = index => {
    const gone = form[index].id;
    setForm(form.filter((_, at) => at !== index).map(item => (item.show_if?.question === gone ? { ...item, show_if: null } : item)));
  };
  const add = kind => setForm([...form, newQuestion(kind, form.map(question => question.id))]);
  const save = async next => {
    const clean = cleanForm(next);
    const wrong = formProblem(clean);
    setProblem(wrong);
    if (wrong) return;
    setBusy(true);
    try {
      const result = await store.write(clean);
      setForm(result.questions || []);
      setSaved(JSON.stringify(result.questions || []));
      notify(clean.length ? "Handoff form saved. Callers see it on their next handoff." : "Handoff form removed. Callers write a free-text note again.");
    } catch (error) {
      setProblem(error?.message || "The form could not be saved. Try again.");
    }
    setBusy(false);
  };
  const changed = JSON.stringify(cleanForm(form)) !== JSON.stringify(cleanForm(JSON.parse(saved)));

  return (
    <Card
      title="Handoff form"
      subtitle="The questions a caller answers when a lead is qualified, for the closer. Without a form, callers write a free-text note."
    >
      {form.length === 0 && <p className="muted">No form yet. Add your first question below.</p>}
      <ol className="form-builder">
        {form.map((question, index) => {
          // The earlier yes-or-no and multiple-choice questions, and their answers, for "Show only when".
          const conditions = form
            .slice(0, index)
            .filter(earlier => earlier.kind !== "text")
            .flatMap(earlier =>
              (earlier.kind === "yesno" ? ["yes", "no"] : (earlier.options || []).map(option => option.trim()).filter(Boolean)).map(answer => ({
                value: earlier.id + "\u0000" + answer,
                label: `${earlier.label.trim() || "Question " + (form.indexOf(earlier) + 1)} is ${earlier.kind === "yesno" ? (answer === "yes" ? "Yes" : "No") : answer}`,
              })),
            );
          const when = question.show_if ? question.show_if.question + "\u0000" + question.show_if.answer : "";
          return (
            <li key={question.id} className="form-question">
              <div className="form-question-head">
                <strong>Question {index + 1}</strong>
                <span className="form-question-tools">
                  <Button aria-label={`Move question ${index + 1} up`} icon={ArrowUp} disabled={index === 0} onClick={() => move(index, -1)} />
                  <Button aria-label={`Move question ${index + 1} down`} icon={ArrowDown} disabled={index === form.length - 1} onClick={() => move(index, 1)} />
                  <Button aria-label={`Remove question ${index + 1}`} icon={Trash} onClick={() => remove(index)} />
                </span>
              </div>
              <div className="form-question-grid">
                <Field label="Question">
                  <input value={question.label} maxLength={200} placeholder="Is there a mortgage on the house?" onChange={event => change(index, { label: event.target.value })} />
                </Field>
                <Field label="Kind of answer">
                  <Select
                    aria-label={`Kind of answer for question ${index + 1}`}
                    value={question.kind}
                    onChange={event => {
                      const kind = event.target.value;
                      const fresh = newQuestion(kind);
                      // Questions that depended on this one's old answers no longer can.
                      setForm(form.map((item, at) => (at === index ? { ...fresh, id: question.id, label: question.label, required: question.required, show_if: question.show_if } : item.show_if?.question === question.id ? { ...item, show_if: null } : item)));
                    }}
                  >
                    {Object.entries(KIND_NAMES).map(([kind, name]) => (
                      <option key={kind} value={kind}>
                        {name}
                      </option>
                    ))}
                  </Select>
                </Field>
              </div>
              {question.kind === "choice" && (
                <div className="form-choices">
                  {(question.options || []).map((option, at) => (
                    <div className="form-choice" key={at}>
                      <input
                        aria-label={`Choice ${at + 1} of question ${index + 1}`}
                        value={option}
                        maxLength={100}
                        placeholder={`Choice ${at + 1}`}
                        onChange={event => change(index, { options: question.options.map((item, k) => (k === at ? event.target.value : item)) })}
                      />
                      <Button
                        aria-label={`Remove choice ${at + 1}`}
                        icon={Trash}
                        disabled={question.options.length <= 2}
                        onClick={() => change(index, { options: question.options.filter((_, k) => k !== at) })}
                      />
                    </div>
                  ))}
                  <Button icon={Plus} disabled={(question.options || []).length >= 20} onClick={() => change(index, { options: [...(question.options || []), ""] })}>
                    Add a choice
                  </Button>
                  <Checkbox label="Several answers can be picked" checked={Boolean(question.many)} onChange={event => change(index, { many: event.target.checked })} />
                </div>
              )}
              {question.kind === "text" && (
                <Checkbox label="A long answer (several lines)" checked={Boolean(question.long)} onChange={event => change(index, { long: event.target.checked })} />
              )}
              <div className="form-question-grid">
                <Checkbox label="Required" checked={question.required} onChange={event => change(index, { required: event.target.checked })} />
                {conditions.length > 0 && (
                  <Field label="Show">
                    <Select
                      aria-label={`When question ${index + 1} shows`}
                      value={when}
                      onChange={event => {
                        const [id, answer] = event.target.value.split("\u0000");
                        change(index, { show_if: id ? { question: id, answer } : null });
                      }}
                    >
                      <option value="">Always</option>
                      {conditions.map(condition => (
                        <option key={condition.value} value={condition.value}>
                          {"Only when " + condition.label}
                        </option>
                      ))}
                    </Select>
                  </Field>
                )}
              </div>
            </li>
          );
        })}
      </ol>
      <div className="row form-builder-add">
        <span className="muted">Add a question:</span>
        {Object.entries(KIND_NAMES).map(([kind, name]) => (
          <Button key={kind} icon={Plus} disabled={form.length >= 40} onClick={() => add(kind)}>
            {name}
          </Button>
        ))}
      </div>
      {problem && (
        <p className="notice bad" role="alert">
          {problem}
        </p>
      )}
      <div className="row">
        <Button variant="primary" disabled={busy || !changed} onClick={() => void save(form)}>
          {busy ? "Saving…" : "Save form"}
        </Button>
        {changed && (
          <Button disabled={busy} onClick={() => { setForm(JSON.parse(saved)); setProblem(""); }}>
            Undo changes
          </Button>
        )}
        {JSON.parse(saved).length > 0 && (
          <Button
            disabled={busy}
            onClick={() => {
              if (confirm("Remove the handoff form? Callers go back to writing a free-text note. Handoffs already sent keep their answers.")) void save([]);
            }}
          >
            Remove the form
          </Button>
        )}
      </div>
    </Card>
  );
}
