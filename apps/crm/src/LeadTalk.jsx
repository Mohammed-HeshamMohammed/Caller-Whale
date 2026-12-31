import { useEffect, useMemo, useRef, useState } from "react";
import { ArrowsClockwise, PaperPlaneTilt } from "@phosphor-icons/react";
import { ChatMessage, ExpressionPanel } from "./chat.jsx";
import { useCrm } from "./context.jsx";
import { capability, visibleLeads, visibleThreads } from "./model.ts";
import { helpFor, reasonFor, textId } from "./remote/leadtalk.ts";
import { textFinds } from "./search.ts";
import { Button, Empty, Field, formatPhone, Modal, Search } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

// Texts and emails with leads in a signed-in workspace (remote/leadtalk.ts): the conversation by text in the Inbox and beside a call,
// and a new email in Mail. Where something may not be sent, the reason takes the composer's place, with what helps beside it.

/** Why a text or an email may not go, and what this person can do about it. */
export function WhyNot({ may, thread = {}, leadId, id }) {
  const { state, navigate, notify } = useCrm();
  const [busy, setBusy] = useState(false);
  const [becoming, setBecoming] = useState("");
  const managed = capability(state, "admin");
  const talk = state.talk?.client;
  if (!may || (may.allowed && !may.message)) return null;
  const act = async help => {
    if (help.become) return setBecoming(help.become);
    if (help.path) return navigate(help.path);
    if (help.lead) return navigate("work/leads/" + leadId);
    setBusy(true);
    const answer = await (help.act === "consent" ? talk.consent(id, help.source) : ["stop", "keep"].includes(help.act) ? talk.answerStop(id, help.act === "stop") : talk.answers(id, help.act));
    setBusy(false);
    if (!answer.ok) notify(answer.error);
  };
  const helps = helpFor(may, thread, managed);
  return (
    <>
      <div className="notice subtle why-not" role="status">
        <span>{reasonFor(may, thread, managed)}</span>
        {helps.length > 0 && (
          <span className="why-not-help">
            {helps.map(help => (
              <Button key={help.label} disabled={busy} onClick={() => act(help)}>
                {help.label}
              </Button>
            ))}
          </span>
        )}
      </div>
      {becoming && <StrangerLead thread={thread} known={becoming === "known"} onClose={() => setBecoming("")} />}
    </>
  );
}

/** An unknown number becomes a lead: a new one by name, or one there is, who writes from another phone. */
function StrangerLead({ thread, known, onClose }) {
  const { state, dispatch, notify } = useCrm();
  const [name, setName] = useState("");
  const [leadId, setLeadId] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const lead = visibleLeads(state).find(item => item.id === leadId);
  const ready = Boolean((known ? lead : name.trim()) && !saving && state.online);
  const save = async () => {
    if (!ready) return;
    setSaving(true);
    setError("");
    const answer = await state.talk.client.becomeLead(thread.id, known ? { leadId } : { name });
    setSaving(false);
    if (!answer.ok) return setError(answer.error);
    dispatch({ type: "SYNC" }); // the lead's record, for their page
    notify(known ? lead.name + " has this number now" : name.trim() + " is a lead now");
    onClose();
  };
  return (
    <Modal title={known ? "Which lead is it?" : "Add as a lead"} onClose={onClose}>
      <form
        className="new-email"
        onSubmit={event => {
          event.preventDefault();
          void save();
        }}
      >
        <p className="muted">
          {known ? "The lead you choose gets " + thread.title + " as their phone number, and these texts." : "The new lead gets " + thread.title + " as their phone number, and these texts."}
        </p>
        {known ? (
          <>
            <LeadPicker by="name" value={leadId} onChange={setLeadId} />
            {lead?.phone && <p className="muted">It replaces the number they have now, {formatPhone(lead.phone)}.</p>}
          </>
        ) : (
          <Field label="Name">
            <input value={name} maxLength={200} autoComplete="off" onChange={event => setName(event.target.value)} placeholder="Rosa Vega" required />
          </Field>
        )}
        {error && <p className="notice bad" role="alert">{error}</p>}
        <button type="submit" className="button primary" disabled={!ready}>
          {saving ? "Saving…" : known ? "Use this number" : "Add lead"}
        </button>
      </form>
    </Modal>
  );
}

function TextComposer({ thread, onSent }) {
  const { state, notify } = useCrm();
  const talk = state.talk.client;
  const [text, setText] = useState(() => talk.written.get(thread.id) || "");
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);
  const later = thread.writing.code === "outside_hours";
  const write = words => {
    setText(words);
    setError("");
    if (words.trim()) talk.written.set(thread.id, words);
    else talk.written.delete(thread.id);
  };
  const send = async () => {
    const words = text;
    if (!words.trim() || sending || !state.online) return;
    write("");
    setSending(true);
    const answer = await talk.sendText(thread.id, words, later);
    setSending(false);
    if (answer.ok) {
      onSent?.();
      return;
    }
    // Refused: the words come back, to be sent again.
    talk.written.set(thread.id, words);
    setText(now => now || words);
    setError(answer.error);
    notify("The text was not sent");
  };
  return (
    <form
      className="composer"
      onSubmit={event => {
        event.preventDefault();
        void send();
      }}
    >
      {error && <p className="notice bad" role="alert">{error}</p>}
      <div className="composer-row">
        <textarea
          aria-label="Message text"
          value={text}
          rows={1}
          maxLength={1600}
          onChange={event => write(event.target.value)}
          onFocus={() => void talk.markRead(thread.id)}
          onKeyDown={event => {
            if (event.key === "Enter" && (event.ctrlKey || event.metaKey) && text.trim()) event.currentTarget.form.requestSubmit();
          }}
          placeholder={"Text " + (thread.title?.split(" ")[0] || "this lead") + "…"}
        />
        <ExpressionPanel online={state.online} onEmoji={emoji => write(text + emoji)} />
        <button className="button primary composer-send" type="submit" disabled={!text.trim() || sending || !state.online} aria-label={later ? "Send when their hours open" : "Send text"} title={later ? "Send when their hours open" : "Send text"}>
          <PaperPlaneTilt size={18} />
        </button>
      </div>
      <span className="composer-hint">{state.online ? "Ctrl + Enter to send" : "Sending needs a connection"}</span>
    </form>
  );
}

/** The texts with one lead and the place to write the next one. It is read in full when it is opened, and kept fresh while it is open. */
export function TextConversation({ thread, onSent }) {
  const { state } = useCrm();
  const talk = state.talk.client;
  const [error, setError] = useState("");
  const [again, setAgain] = useState(0);
  const history = useRef(null);
  const { id, writing } = thread;
  useEffect(() => {
    let live = true;
    setError("");
    void talk.open(id).then(answer => live && !answer.ok && setError(answer.error));
    return () => {
      live = false;
      talk.close(id);
    };
  }, [talk, id, again]);
  // The newest text is the one to read: a conversation opens at its end, and stays there as texts come.
  useEffect(() => {
    if (history.current) history.current.scrollTop = history.current.scrollHeight;
  }, [id, thread.messages.length, thread.loaded, writing?.code]);
  const open = writing && (writing.allowed || writing.code === "outside_hours");
  return (
    <>
      <div className="message-history" ref={history}>
        {thread.messages.map((message, index) => (
          <ChatMessage key={message.id} message={message} index={index} thread={thread} />
        ))}
        {thread.loaded && !thread.messages.length && <p className="muted text-start">No texts with {thread.title || "this lead"} yet.</p>}
      </div>
      {!writing && !error && <SkeletonLines>Loading the conversation…</SkeletonLines>}
      {!writing && error && (
        <div className="notice bad why-not" role="alert">
          <span>{error}</span>
          <Button icon={ArrowsClockwise} onClick={() => setAgain(again + 1)}>Try again</Button>
        </div>
      )}
      {writing && !writing.allowed && <WhyNot may={writing} thread={thread} leadId={thread.leadId} id={id} />}
      {open && <TextComposer key={id} thread={thread} onSent={onSent} />}
    </>
  );
}

/** Texting a lead without leaving the page: their conversation, as the Inbox has it. */
export function TextLead({ lead, onClose }) {
  const { state, navigate, notify } = useCrm();
  const talk = state.talk?.client;
  const id = textId(lead.id);
  const { name, phone, address } = lead;
  useEffect(() => {
    talk?.showLead({ id: lead.id, name, phone, address });
  }, [talk, lead.id, name, phone, address]);
  const thread = visibleThreads(state).find(item => item.id === id);
  return (
    <Modal title={"Text " + name} onClose={onClose}>
      <div className="text-lead">
        <p className="muted">{[phone, address].filter(Boolean).join(" · ")}</p>
        {thread ? (
          <TextConversation
            thread={thread}
            onSent={() => {
              notify("Text to " + name + " is on its way");
              onClose();
            }}
          />
        ) : (
          <SkeletonLines>Loading the conversation…</SkeletonLines>
        )}
        <button type="button" className="text-link" onClick={() => navigate("work/inbox?lead=" + lead.id)}>Open in Inbox</button>
      </div>
    </Modal>
  );
}

const SHOWN = 6;
const WITH = { phone: "a phone number", email: "an email address" };
/** Finding a lead by name, address, phone or email: those held here at once, then the ones the server finds in a big workspace. Only
 * leads that have what they are chosen `by`; everyone has a name. */
export function LeadPicker({ value, onChange, by = "phone", label = "Lead" }) {
  const { state, dispatch } = useCrm();
  const [term, setTerm] = useState("");
  const leads = visibleLeads(state);
  const chosen = leads.find(item => item.id === value);
  const words = term.trim().toLowerCase();
  useEffect(() => {
    if (words.length < 2) return undefined;
    const timer = setTimeout(() => dispatch({ type: "SEARCH_LEADS", term: words }), 300);
    return () => clearTimeout(timer);
  }, [words, dispatch]);
  const found = useMemo(
    () => leads.filter(item => item[by] && !item.archived && textFinds(words, [item.name, item.address, item.city, item.email], item.phone)).slice(0, SHOWN),
    [leads, by, words],
  );
  if (chosen)
    return (
      <div className="field">
        <span>{label}</span>
        <div className="lead-chosen">
          <span>
            <strong>{chosen.name}</strong>
            <small>{[by === "email" ? chosen.email : by === "phone" && formatPhone(chosen.phone), chosen.address].filter(Boolean).join(" · ") || (WITH[by] ? "No " + by + " on the lead" : "")}</small>
          </span>
          <Button onClick={() => onChange("")}>Change</Button>
        </div>
      </div>
    );
  return (
    <div className="field">
      <span>{label}</span>
      <Search value={term} onChange={setTerm} placeholder="Search by name, address or phone" />
      <div className="lead-found">
        {found.map(item => (
          <button key={item.id} type="button" onClick={() => onChange(item.id)}>
            <strong>{item.name}</strong>
            <small>{[by === "email" ? item.email : formatPhone(item.phone), item.address].filter(Boolean).join(" · ")}</small>
          </button>
        ))}
        {!found.length && <small className="muted">{words ? "No lead " + (WITH[by] ? "with " + WITH[by] + " " : "") + "matches." : "No leads " + (WITH[by] ? "with " + WITH[by] + " " : "") + "yet."}</small>}
      </div>
    </div>
  );
}

/** A new email to a lead. Whether it may go is asked when the lead is chosen, before anything is written. */
export function EmailLead({ initialLead, onSent, onClose }) {
  const { state } = useCrm();
  const talk = state.talk?.client;
  const agency = state.talk?.status.sending;
  const [leadId, setLeadId] = useState(initialLead || "");
  const [may, setMay] = useState(null);
  const [form, setForm] = useState({ subject: "", text: "" });
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);
  useEffect(() => {
    if (!leadId || !talk) return undefined;
    let live = true;
    setMay(null);
    void talk.mayEmail(leadId).then(answer => live && setMay(answer));
    return () => {
      live = false;
    };
  }, [leadId, talk]);
  const set = key => event => setForm({ ...form, [key]: event.target.value });
  const ready = Boolean(may?.allowed && form.subject.trim() && form.text.trim() && !sending && state.online);
  const send = async () => {
    if (!ready) return;
    setSending(true);
    setError("");
    const answer = await talk.sendEmail(leadId, form.subject, form.text);
    setSending(false);
    if (answer.ok) onSent(answer.id);
    else setError(answer.error);
  };
  if (agency && !agency.allowed)
    return (
      <Modal title="New email" onClose={onClose}>
        <WhyNot may={agency} />
      </Modal>
    );
  return (
    <Modal title="New email" onClose={onClose}>
      <form
        className="new-email"
        onSubmit={event => {
          event.preventDefault();
          void send();
        }}
      >
        <LeadPicker label="To" by="email" value={leadId} onChange={setLeadId} />
        {leadId && may && !may.allowed && <WhyNot may={may} leadId={leadId} />}
        {(!may || may.allowed) && (
          <>
            <Field label="Subject">
              <input value={form.subject} maxLength={200} onChange={set("subject")} placeholder="Your property on Baywood Drive" required />
            </Field>
            <Field label="Message">
              <textarea value={form.text} maxLength={20000} onChange={set("text")} rows={8} required />
            </Field>
            {error && <p className="notice bad" role="alert">{error}</p>}
            <button type="submit" className="button primary" disabled={!ready}>
              <PaperPlaneTilt size={16} /> {sending ? "Sending…" : "Send email"}
            </button>
          </>
        )}
      </form>
    </Modal>
  );
}

/** What an empty list of conversations says while its server is still answering, or when it does not. */
export function TalkEmpty({ of, children }) {
  const { state } = useCrm();
  const status = state.talk?.status[of];
  if (status === "loading") return <SkeletonLines />;
  if (status === "error") return <Empty title={of === "texts" ? "Texts did not load" : "Emails did not load"}>The server did not answer. This page keeps trying.</Empty>;
  return children;
}
