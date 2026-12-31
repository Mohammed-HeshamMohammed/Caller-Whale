import { useEffect, useState } from "react";
import { FloppyDisk, Handshake } from "@phosphor-icons/react";
import { ROLES } from "./data.ts";
import { teamNames } from "./model.ts";
import { useCrm } from "./context.jsx";
import { SITE, api } from "./remote/api.ts";
import { clearDraft, loadDraft, saveDraft } from "./handoff-draft.ts";
import { answersInWords, missingAnswers, shownAnswers, shownQuestions } from "./handoff-form.ts";
import { Button, Field, Modal, Select } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

// The agency's form, kept for the session after the first handoff opens it, and read again in the background each time.
let knownForm = null;

/** The handoff window: the agency's own form when it made one (calls topic 6), else the free-text note. Opens on the lead page and on
 * the call screen. With fillOnly it is the Calls card's Handoff form: the caller fills it during the call and saves it on this device,
 * and Qualify & hand off later opens with those answers to send. */
export function HandoffDialog({ lead, onClose, onSent, fillOnly = false }) {
  const { state, dispatch, notify } = useCrm();
  const people = teamNames(state).filter(name => name !== ROLES[state.role].person);
  const me = state.remote?.user.id || "";
  const [draft] = useState(() => loadDraft(me, lead.id));
  const [recipient, setRecipient] = useState(people[0] || "");
  const [note, setNote] = useState(draft?.note ?? (lead.motivation || ""));
  const [extra, setExtra] = useState(draft?.extra || "");
  const [answers, setAnswers] = useState(draft?.answers || {});
  const [tried, setTried] = useState(false);
  const [form, setForm] = useState(state.remote ? knownForm : state.handoffForm || []);
  useEffect(() => {
    if (!state.remote) return undefined;
    let live = true;
    api
      .handoffForm()
      .then(value => {
        knownForm = value.questions || [];
        if (live) setForm(knownForm);
      })
      .catch(() => live && setForm(current => current || [])); // the free-text note still works; the server checks the rest
    return () => {
      live = false;
    };
  }, [state.remote]);

  const canInvite = ["owner", "admin", "manager"].some(role => state.remote?.roles?.includes(role));
  const open = state.handoffs.some(item => item.leadId === lead.id && item.status === "Requested");
  const withForm = Boolean(form && form.length);
  const missing = withForm ? missingAnswers(form, answers) : [];
  const words = withForm ? [answersInWords(form, answers), extra.trim()].filter(Boolean).join("\n") : note.trim();
  const ready = Boolean(recipient) && !open && form !== null && words !== "" && missing.length === 0;
  const set = (id, value) => setAnswers(current => ({ ...current, [id]: value }));

  const keep = () => saveDraft(me, lead.id, { answers, extra, note });

  // An agency whose owner still works alone: a form with nobody to send it to would be a dead end.
  if (!fillOnly && !people.length)
    return (
      <Modal title="Nobody to hand this lead to yet" onClose={onClose}>
        <p>You are the only one in {state.remote?.organization || "this workspace"} so far. Once a teammate has joined, you can hand {lead.name} to them here.</p>
        <div className="row">
          {canInvite && <a className="button primary" href={`${SITE}/dashboard#invitations`} target="_blank" rel="noopener noreferrer">Invite a teammate</a>}
          <Button onClick={onClose}>Close</Button>
        </div>
      </Modal>
    );

  return (
    <Modal title={fillOnly ? "Handoff form" : "Give the next person a good start."} onClose={onClose}>
      <p className="muted">
        {fillOnly
          ? `Fill this in while you talk to ${lead.name}. Save keeps it on this device; Qualify & hand off sends it when you're ready.`
          : `Request a handoff for ${lead.name}. Responsibility changes when the recipient accepts.`}
      </p>
      {!fillOnly && draft && <p className="muted" role="status">Your saved answers from the call are filled in.</p>}
      <form
        className="handoff-form"
        onSubmit={event => {
          event.preventDefault();
          if (fillOnly) {
            keep();
            notify("Handoff answers saved. Send them with Qualify & hand off.");
            onSent?.();
            return;
          }
          setTried(true);
          if (!ready) return;
          const kept = withForm ? shownAnswers(form, answers) : null;
          dispatch({
            type: "HANDOFF",
            leadId: lead.id,
            to: recipient,
            note: words,
            ...(withForm
              ? {
                  answers: kept,
                  extra: extra.trim(),
                  answered: shownQuestions(form, answers)
                    .filter(question => kept[question.id] !== undefined)
                    .map(question => ({ question: question.label, kind: question.kind, answer: kept[question.id] })),
                }
              : {}),
          });
          clearDraft(me, lead.id);
          notify("Handoff requested");
          onSent?.();
        }}
      >
        {!fillOnly && (
          <Field label="Send to">
            <Select aria-label="Handoff recipient" value={recipient} onChange={event => setRecipient(event.target.value)}>
              {people.map(name => (
                <option key={name}>{name}</option>
              ))}
            </Select>
          </Field>
        )}
        {form === null && <SkeletonLines>Loading the agency's handoff form…</SkeletonLines>}
        {form !== null && !withForm && (
          <Field label="Qualification & seller context">
            <textarea maxLength={20000} aria-label="Handoff context" required={!fillOnly} value={note} onChange={event => setNote(event.target.value)} />
          </Field>
        )}
        {withForm &&
          shownQuestions(form, answers).map(question => {
            const label = question.label + (question.required ? " *" : "");
            const answer = answers[question.id];
            const unanswered = tried && missing.includes(question.label);
            if (question.kind === "yesno")
              return (
                <fieldset key={question.id} className={"handoff-question" + (unanswered ? " missing" : "")}>
                  <legend>{label}</legend>
                  <div className="handoff-options">
                    {["yes", "no"].map(value => (
                      <label key={value} className="handoff-option">
                        <input type="radio" name={question.id} checked={answer === value} onChange={() => set(question.id, value)} />
                        <span>{value === "yes" ? "Yes" : "No"}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>
              );
            if (question.kind === "choice") {
              const picked = Array.isArray(answer) ? answer : [];
              return (
                <fieldset key={question.id} className={"handoff-question" + (unanswered ? " missing" : "")}>
                  <legend>
                    {label}
                    {question.many && <small className="muted"> · pick any</small>}
                  </legend>
                  <div className="handoff-options">
                    {(question.options || []).map(option => (
                      <label key={option} className="handoff-option">
                        <input
                          type={question.many ? "checkbox" : "radio"}
                          name={question.id}
                          checked={picked.includes(option)}
                          onChange={event =>
                            set(question.id, question.many ? (event.target.checked ? [...picked, option] : picked.filter(item => item !== option)) : [option])
                          }
                        />
                        <span>{option}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>
              );
            }
            return (
              <div key={question.id} className={unanswered ? "handoff-question missing" : undefined}>
                <Field label={label}>
                  {question.long ? (
                    <textarea value={answer || ""} maxLength={3000} onChange={event => set(question.id, event.target.value)} />
                  ) : (
                    <input value={answer || ""} maxLength={300} onChange={event => set(question.id, event.target.value)} />
                  )}
                </Field>
              </div>
            );
          })}
        {withForm && (
          <Field label="Anything else (optional)">
            <textarea aria-label="Anything else for the recipient" value={extra} maxLength={2000} onChange={event => setExtra(event.target.value)} />
          </Field>
        )}
        {tried && missing.length > 0 && (
          <p className="notice bad" role="alert">
            Answer first: {missing.map(label => `“${label}”`).join(", ")}
          </p>
        )}
        {fillOnly ? (
          <button className="button primary" type="submit" disabled={form === null}>
            <FloppyDisk size={17} />
            Save answers
          </button>
        ) : (
          <>
            {open && <p className="muted">This lead already has a handoff waiting.</p>}
            <div className="row">
              <button className="button primary" type="submit" disabled={open || form === null || !recipient}>
                <Handshake size={17} />
                Request handoff
              </button>
              <button
                className="button"
                type="button"
                onClick={() => {
                  keep();
                  notify("Handoff answers saved for later.");
                  onClose();
                }}
              >
                Save for later
              </button>
            </div>
          </>
        )}
      </form>
    </Modal>
  );
}
