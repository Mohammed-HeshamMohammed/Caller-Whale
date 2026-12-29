// Help and feedback (D292-D295). The help pages, the support conversation for owners and admins, "What's new",
// early features, the "Send feedback" button, and staff's side of each.
import { lazy, Suspense, useCallback, useEffect, useState, type ComponentType } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { useAsked } from "./dashboard-link.ts";
import { Link } from "./nav.tsx";
import { Loading, PageHead } from "./ui.tsx";
import { helpArticles, searchHelp, withWritten, type HelpArticle } from "./content/help.ts";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";
import { isStreamed, readAnswer } from "./streamed.ts";

// The staff's own tools: a visitor reading the help page does not fetch them.
const HelpEditor = lazy<ComponentType<Parameters<typeof import("./StaffTools.tsx").HelpEditor>[0]>>(() => import("./StaffTools.tsx").then(module => ({ default: module.HelpEditor }),
  () => ({ default: () => <p className="notice bad" role="alert">The help articles did not open. Check your connection, then reload the page.</p> })));

const appVersion = String(import.meta.env.VITE_APP_VERSION || "web");

function useAuthRequest(auth: Auth, authBase: string) {
  return useCallback(async (path: string, method = "GET", body?: unknown, onText: (soFar: string) => void = () => {}) => {
    const token = await auth.accessToken();
    if (!token) throw new Error("Sign in again.");
    const send = path.endsWith("/draft") ? fetch : steadyFetch; // a draft comes as it is written
    const response = await send(`${authBase}${path}`, { method, headers: { Authorization: `Bearer ${token}`, ...(body === undefined ? {} : { "Content-Type": "application/json" }) }, body: body === undefined ? undefined : JSON.stringify(body) });
    const written = isStreamed(response);
    const result = await readAnswer<any>(response, onText).catch(() => (written ? { error: "It broke off. Try again in a moment." } : {}));
    if (!response.ok || (written && result.error)) throw Object.assign(new Error(result.error || "That did not work. Try again in a moment."), { code: result.code });
    return result;
  }, [auth, authBase]);
}

const when = (value: string) => new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" });

/** /help: every article, filtered as the person types. */
export function HelpPage({ authBase }: { authBase: string }) {
  const [query, setQuery] = useState("");
  // The built-in articles show at once; what the staff wrote replaces or joins them when it arrives.
  const [articles, setArticles] = useState<HelpArticle[]>(helpArticles);
  useEffect(() => { let live = true; fetch(`${authBase}/v1/help-articles`).then(response => response.ok ? response.json() : null).then(result => { if (live && result?.articles) setArticles(withWritten(result.articles)); }, () => undefined); return () => { live = false; }; }, [authBase]);
  const found = searchHelp(query, articles);
  return <>
    <PageHead eyebrow="Help" title="Short answers to" accent="common questions." lead="In the app, the assistant answers the rest; owners and admins can also write to us from the dashboard." />
    <section className="section help">
      <label className="help-search">Search help<input maxLength={200} type="search" value={query} onChange={event => setQuery(event.target.value)} placeholder="Try: import, texting, files" /></label>
      {found.length === 0 ? <p className="muted help-none" role="status">Nothing matches. Ask the assistant in the app, or <Link to="/contact">contact us</Link>.</p> : <div className="help-list">{found.map(article => <section key={article.slug} id={article.slug} className="card">
        <span className="eyebrow">{article.topic}</span>
        <h2>{article.title}</h2>
        {article.body.map(line => <p key={line}>{line}</p>)}
      </section>)}</div>}
      <p className="muted help-count">{articles.length} articles.</p>
    </section>
  </>;
}

/** "Send feedback": the note, the page's path and the app version. Nothing from the page's content is sent (D295). */
export function FeedbackButton({ auth, authBase, orgId }: { auth: Auth; authBase: string; orgId?: string }) {
  const request = useAuthRequest(auth, authBase);
  const [open, setOpen] = useState(false);
  const [note, setNote] = useState("");
  const [message, setMessage] = useState("");
  const send = async () => {
    try {
      await request("/v1/feedback", "POST", { note, page: window.location.pathname, version: appVersion, org_id: orgId });
      setNote(""); setMessage("Thank you: we read every note."); setOpen(false);
    } catch (error) { setMessage(error instanceof Error ? error.message : "That did not send."); }
  };
  return <div className="feedback-button">
    {open ? <div className="card feedback-form" role="dialog" aria-label="Send feedback">
      <label>What should we improve?<textarea value={note} maxLength={3000} rows={4} onChange={event => setNote(event.target.value)} /></label>
      <p className="muted">We get this page's address and the app version, never your leads.</p>
      <button type="button" className="button" disabled={note.trim().length < 3} onClick={() => void send()}>Send</button>{" "}
      <button type="button" className="staff-text-button" onClick={() => setOpen(false)}>Cancel</button>
    </div> : <button type="button" className="button raised" onClick={() => { setOpen(true); setMessage(""); }}>Send feedback</button>}
    {message && <p className="notice" role="status">{message}</p>}
  </div>;
}

type Note = { id: string; title: string; body: string; kind: string; published_at: string };

/** The "What's new" notes for this person in the agency that they have not seen; each goes once read (D293). */
export function WhatsNew({ auth, authBase, orgId }: { auth: Auth; authBase: string; orgId: string }) {
  const request = useAuthRequest(auth, authBase);
  const [notes, setNotes] = useState<Note[]>([]);
  useEffect(() => { request(`/v1/whats-new?org=${orgId}`).then(result => setNotes(result.notes || []), () => setNotes([])); }, [request, orgId]);
  if (!notes.length) return null;
  const seen = (id: string) => { void request(`/v1/whats-new/${id}/seen`, "POST").catch(() => undefined); setNotes(list => list.filter(note => note.id !== id)); };
  return <section className="card" aria-labelledby={`whats-new-${orgId}`}>
    <span className="eyebrow">What's new</span>
    <h2 id={`whats-new-${orgId}`}>{notes.length === 1 ? notes[0].title : `${notes.length} new things`}</h2>
    {notes.map(note => <div key={note.id} className="whats-new-note">
      {notes.length > 1 && <h3>{note.title}</h3>}
      <p>{note.body}</p>
      <button type="button" className="staff-text-button" onClick={() => seen(note.id)}>Got it</button>
    </div>)}
  </section>;
}

type Feature = { name: string; title: string; description: string; on: boolean };

/** Early features the owner switches on for the agency (D294). */
export function EarlyFeatures({ auth, authBase, orgId, owner }: { auth: Auth; authBase: string; orgId: string; owner: boolean }) {
  const request = useAuthRequest(auth, authBase);
  const [features, setFeatures] = useState<Feature[]>([]);
  const [message, setMessage] = useState("");
  useEffect(() => { request(`/v1/orgs/${orgId}/early-features`).then(result => setFeatures(result.features || []), () => setFeatures([])); }, [request, orgId]);
  const toggle = async (feature: Feature) => {
    try { const result = await request(`/v1/orgs/${orgId}/early-features/${feature.name}`, "PUT", { on: !feature.on }); setFeatures(result.features || []); setMessage(""); }
    catch (error) { setMessage((error as { code?: string }).code === "mfa_required" ? "Sign in with two-step sign-in first." : error instanceof Error ? error.message : "That did not work."); }
  };
  if (!features.length) return null;
  return <section className="card" aria-labelledby={`early-${orgId}`}>
    <h2 id={`early-${orgId}`}>Early features</h2>
    <p className="muted">Try what is coming before everyone else. These may still change.</p>
    <ul className="membership-list">{features.map(feature => <li key={feature.name}>
      <strong>{feature.title}</strong> <span className="muted">{feature.description}</span>{" "}
      {owner ? <button type="button" className="button" onClick={() => void toggle(feature)}>{feature.on ? "Switch off" : "Switch on"}</button> : <span className="muted">{feature.on ? "On" : "Off"}</span>}
    </li>)}</ul>
    {message && <p className="notice" role="status">{message}</p>}
  </section>;
}

type Chat = { id: string; subject: string; status: string; waiting_on: string; updated_at: string; org_id?: string };
type Message = { id: string; from_staff: boolean; author: string; body: string; created_at: string };

function Conversation({ request, id, onBack, drafts = false }: { request: ReturnType<typeof useAuthRequest>; id: string; onBack: () => void; drafts?: boolean }) {
  const [drafting, setDrafting] = useState(false);
  const draft = async () => {
    setDrafting(true); setError("");
    try { const result = await request(`/v1/admin/support-chats/${id}/draft`, "POST", { stream: true, help: helpArticles.map(article => `${article.title}: ${article.body.join(" ")}`).join("\n") }, setReply); setReply(result.text); }
    catch (failure) { setReply(""); setError(failure instanceof Error ? failure.message : "No draft could be made."); }
    setDrafting(false);
  };
  const [messages, setMessages] = useState<Message[] | null>(null);
  const [more, setMore] = useState(false); // earlier messages that are not shown yet
  const [status, setStatus] = useState("");
  const [reply, setReply] = useState("");
  const [error, setError] = useState("");
  const load = useCallback(() => request(`/v1/support-chats/${id}`).then(result => { setMessages(result.messages || []); setMore(Boolean(result.more)); setStatus(result.status); }, failure => { setMessages(shown => shown || []); setError(failure.message); }), [request, id]);
  const earlier = () => request(`/v1/support-chats/${id}?before=${messages?.[0]?.id}`).then(result => { setMessages(shown => [...(result.messages || []), ...(shown || [])]); setMore(Boolean(result.more)); }, failure => setError(failure.message));
  useEffect(() => { void load(); }, [load]);
  const send = async () => {
    try { await request(`/v1/support-chats/${id}/messages`, "POST", { body: reply }); setReply(""); await load(); } catch (failure) { setError(failure instanceof Error ? failure.message : "That did not send."); }
  };
  const close = async () => { await request(`/v1/support-chats/${id}/close`, "POST").catch(() => undefined); onBack(); };
  return <div>
    <button type="button" className="staff-text-button" onClick={onBack}>← All conversations</button>
    {more && <button type="button" className="staff-text-button" onClick={() => void earlier()}>Show earlier messages</button>}
    {!messages ? <Loading>Loading the conversation…</Loading> : <ol className="support-messages">{messages.map(message => <li key={message.id} className={message.from_staff ? "from-staff" : "from-agency"}>
      <strong>{message.author || "You"}</strong> <span className="muted">{when(message.created_at)}</span><p>{message.body}</p>
    </li>)}</ol>}
    <label className="support-reply">Reply<textarea value={reply} rows={3} maxLength={5000} readOnly={drafting} onChange={event => setReply(event.target.value)} /></label>
    <button type="button" className="button primary" disabled={drafting || !reply.trim()} onClick={() => void send()}>Send</button>{" "}
    {drafts && status === "open" && <button type="button" className="staff-text-button" disabled={drafting || Boolean(reply.trim())} title={reply.trim() ? "Empty the reply first" : "The AI reads this conversation and the help articles"} onClick={() => void draft()}>{drafting ? "Drafting…" : "Draft a reply"}</button>}{" "}
    {status === "open" && <button type="button" className="staff-text-button" onClick={() => void close()}>Close conversation</button>}
    {error && <p className="notice" role="alert">{error}</p>}
  </div>;
}

/** The agency's support conversations with Caller Whale, for its owner and admins (D292). */
export function SupportChats({ auth, authBase, orgId }: { auth: Auth; authBase: string; orgId: string }) {
  const request = useAuthRequest(auth, authBase);
  const [chats, setChats] = useState<Chat[]>([]);
  const [openId, setOpenId] = useState("");
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [message, setMessage] = useState("");
  // What the person typed in the chat: they check it here and send it themselves.
  useAsked("support", asked => { setOpenId(""); setSubject(asked.subject); setBody(asked.message); setMessage("Filled in from the chat. Nothing is sent until you send it here."); });
  const load = useCallback(() => request(`/v1/orgs/${orgId}/support-chats`).then(result => setChats(result.chats || []), failure => setMessage(failure.message)), [request, orgId]);
  useEffect(() => { void load(); }, [load]);
  const start = async () => {
    try { const result = await request(`/v1/orgs/${orgId}/support-chats`, "POST", { subject, body }); setSubject(""); setBody(""); setOpenId(result.id); }
    catch (failure) { setMessage(failure instanceof Error ? failure.message : "That did not send."); }
  };
  return <section className="card" aria-labelledby={`support-chats-${orgId}`}>
    <h2 id={`support-chats-${orgId}`}>Support</h2>
    {openId ? <Conversation request={request} id={openId} onBack={() => { setOpenId(""); void load(); }} /> : <>
      <p className="muted">Write to Caller Whale. We answer here and by email. Many answers are already in <Link to="/help">Help</Link>.</p>
      <div className="support-form">
        <label>Subject<input value={subject} maxLength={150} placeholder="What is it about?" onChange={event => setSubject(event.target.value)} /></label>
        <label>Message<textarea value={body} rows={6} placeholder="What happened, and what did you expect?" maxLength={5000} onChange={event => setBody(event.target.value)} /></label>
        <button type="button" className="button primary" disabled={subject.trim().length < 3 || !body.trim()} onClick={() => void start()}>Send to support</button>
      </div>
      {chats.length > 0 && <ul className="membership-list">{chats.map(chat => <li key={chat.id}>
        <button type="button" className="staff-text-button" onClick={() => setOpenId(chat.id)}>{chat.subject}</button>{" "}
        <span className="muted">{chat.status === "closed" ? "Closed" : chat.waiting_on === "agency" ? "Answered" : "Waiting for us"} · {when(chat.updated_at)}</span>
      </li>)}</ul>}
    </>}
    {message && <p className="notice" role="status">{message}</p>}
  </section>;
}

/** Staff: support conversations, What's new notes and feedback (D292, D293, D295). */
export function StaffHelp({ auth, authBase, canAct, open = "" }: { auth: Auth; authBase: string; canAct: boolean; open?: string }) {
  const request = useAuthRequest(auth, authBase);
  const [chats, setChats] = useState<Chat[]>([]);
  const [openId, setOpenId] = useState(open);
  useEffect(() => { if (open) setOpenId(open); }, [open]);
  const [notes, setNotes] = useState<(Note & { roles: string[]; feature: string; seen_by: number })[]>([]);
  const [feedback, setFeedback] = useState<{ id: string; from: string; page: string; version: string; note: string; created_at: string }[]>([]);
  const [draft, setDraft] = useState({ title: "", body: "", roles: "", feature: "", kind: "feature" });
  const [message, setMessage] = useState("");
  const load = useCallback(() => {
    request("/v1/admin/support-chats").then(result => setChats(result.chats || []), () => setChats([]));
    request("/v1/admin/whats-new").then(result => setNotes(result.notes || []), () => setNotes([]));
    request("/v1/admin/feedback").then(result => setFeedback(result.feedback || []), () => setFeedback([]));
  }, [request]);
  useEffect(() => { load(); }, [load]);
  const publish = async () => {
    try {
      await request("/v1/admin/whats-new", "POST", { ...draft, roles: draft.roles.split(",").map(role => role.trim()).filter(Boolean) });
      setDraft({ title: "", body: "", roles: "", feature: "", kind: "feature" }); setMessage("Published."); load();
    } catch (failure) { setMessage(failure instanceof Error ? failure.message : "That did not work."); }
  };
  return <div className="dashboard-page">
    <section className="card" aria-labelledby="staff-support"><h2 id="staff-support">Support conversations</h2>
      {openId ? <Conversation request={request} id={openId} drafts={canAct} onBack={() => { setOpenId(""); load(); }} /> : chats.length === 0 ? <p className="muted">None open.</p> : <ul className="membership-list">{chats.map(chat => <li key={chat.id}>
        <button type="button" className="staff-text-button" onClick={() => setOpenId(chat.id)}>{chat.subject}</button> <span className="muted">{chat.waiting_on === "staff" ? "Waiting for us" : "Answered"} · {when(chat.updated_at)}</span>
      </li>)}</ul>}
    </section>
    <section className="card" aria-labelledby="staff-whats-new"><h2 id="staff-whats-new">What's new</h2>
      {canAct && <div className="staff-fields">
        <label>Title<input value={draft.title} maxLength={120} onChange={event => setDraft({ ...draft, title: event.target.value })} /></label>
        <label>Note<textarea value={draft.body} rows={3} maxLength={4000} onChange={event => setDraft({ ...draft, body: event.target.value })} /></label>
        <label>Roles (comma-separated; empty: everyone)<input maxLength={200} value={draft.roles} onChange={event => setDraft({ ...draft, roles: event.target.value })} placeholder="caller, closer" /></label>
        <label>Switch (only where it is on)<input maxLength={60} value={draft.feature} onChange={event => setDraft({ ...draft, feature: event.target.value })} placeholder="teams_v2" /></label>
        <label>Kind<select value={draft.kind} onChange={event => setDraft({ ...draft, kind: event.target.value })}><option value="feature">Feature</option><option value="fix">Fix</option><option value="terms">Terms or privacy</option></select></label>
        <button type="button" className="button" onClick={() => void publish()}>Publish</button>
      </div>}
      <ul className="membership-list">{notes.map(note => <li key={note.id}><strong>{note.title}</strong> <span className="muted">{note.roles.length ? note.roles.join(", ") : "everyone"}{note.feature ? ` · ${note.feature}` : ""} · seen by {note.seen_by}</span></li>)}</ul>
      {message && <p className="notice" role="status">{message}</p>}
    </section>
    <section className="card" aria-labelledby="staff-help-articles"><h2 id="staff-help-articles">Help articles</h2><Suspense fallback={<Loading />}><HelpEditor request={request} canAct={canAct} /></Suspense></section>
    <section className="card" aria-labelledby="staff-feedback"><h2 id="staff-feedback">Feedback</h2>
      {feedback.length === 0 ? <p className="muted">Nothing new.</p> : <ul className="membership-list">{feedback.map(item => <li key={item.id}>
        <p>{item.note}</p><span className="muted">{item.from} · {item.page || "—"} · {item.version} · {when(item.created_at)}</span>{" "}
        <button type="button" className="staff-text-button" disabled={!canAct} onClick={() => void request(`/v1/admin/feedback/${item.id}/handled`, "POST").then(load)}>Handled</button>
      </li>)}</ul>}
    </section>
  </div>;
}
