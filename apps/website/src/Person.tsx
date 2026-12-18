import { useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { describeEntry, type HistoryEntry } from "./AccessHistory.tsx";
import { platformRoleName, workspaceRoleName } from "./roles.ts";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";

const when = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const factorNames: Record<string, string> = { totp: "Authenticator app", email: "Code by email", telegram: "Code by Telegram", push: "Approval on another device" };

/** One person, for staff: account, second steps, devices, agencies and history; and the emergency actions for those who manage. */
export function Person({ request, auth, role = "", canManage, user, onAgency, onBack }: { request: Api; auth: Auth; role?: string; canManage: boolean; user: string; onAgency: (org: string) => void; onBack: () => void }) {
  // The same controls as the Members page: support helps a member back in; those who manage also disable and enable.
  const canHelp = canManage || role === "support";
  const [notes, setNotes] = useState<{ id: string; author: string; note: string; created_at: number }[]>([]);
  const [note, setNote] = useState("");
  useEffect(() => { request("GET", `/v1/admin/people/${user}/notes`).then(result => setNotes(result.notes || []), () => setNotes([])); }, [user, request]);
  const saveNote = async () => {
    setBusy(true);
    try { const saved = await request("POST", `/v1/admin/people/${user}/notes`, { note: note.trim() }); setNotes(list => [saved, ...list]); setNote(""); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "The note was not saved."); }
    setBusy(false);
  };
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [again, setAgain] = useState(0);
  const second = useSecondStep(auth, "This change needs a code entered just now.");
  useEffect(() => { let live = true; setData(null); setError(""); request("GET", `/v1/admin/people/${user}`).then(result => live && setData(result), reason => live && setError(reason instanceof Error ? reason.message : "This person could not be loaded.")); return () => { live = false; }; }, [user, again]);
  const act = (path: string, body: object | undefined, done: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await request("POST", `/v1/admin/people/${user}/${path}`, body); setMessage(done); setAgain(n => n + 1); }
    catch (reason) { if (needsSecondStep(reason)) { setBusy(false); throw reason; } setMessage(reason instanceof Error ? reason.message : "That could not be done."); }
    setBusy(false);
  });
  const disable = () => {
    const reason = prompt("Why is this account disabled? They are signed out everywhere and cannot sign in. The owner of each agency they are in is told they are suspended, not why.", "");
    if (reason && reason.trim()) void act("disable", { reason: reason.trim() }, "The account is disabled and signed out.");
  };
  return <section className="admin-manage card agency-page" aria-label="Person">
    <button type="button" className="staff-text-button" onClick={onBack}>← Members</button>
    {second.prompt}
    {message && <p className="notice" role="status">{message}</p>}
    {error ? <p role="alert">{error}</p> : !data ? <p className="muted" role="status">Loading…</p> : <>
      <div><span className="eyebrow">{data.platform_role ? platformRoleName(data.platform_role) : "Person"}</span><h2>{data.name || data.email}</h2><p className="muted">{data.email}{data.tag ? ` · #${data.tag}` : ""} · joined {when(data.joined_at)}</p></div>
      {data.disabled_at && <p className="notice bad" role="alert"><strong>Disabled</strong> {when(data.disabled_at)}{data.disabled_by ? ` by ${data.disabled_by}` : ""}: {data.disabled_reason}</p>}
      <div className="agency-facts">
        <div><span className="muted">Email</span><strong>{data.email_verified ? "Confirmed" : "Not confirmed"}</strong></div>
        <div><span className="muted">Second step</span><strong>{data.factors.length ? data.factors.map((factor: any) => factorNames[factor.kind] || factor.kind).join(", ") : "None"}</strong></div>
        <div><span className="muted">Signed in on</span><strong>{data.sessions.length}</strong><small>{data.sessions.length === 1 ? "device" : "devices"}</small></div>
        <div><span className="muted">Terms</span><strong>{data.terms_version || "Not accepted"}</strong><small>{data.terms_accepted_at ? when(data.terms_accepted_at) : ""}{data.terms_version && data.terms_version !== data.terms_current ? " · a newer version waits" : ""}</small></div>
      </div>
      {canHelp && <div className="agency-actions">
        {!data.email_verified && <button type="button" className="button raised" disabled={busy} onClick={() => void act("confirmation", undefined, `A new confirmation link went to ${data.email}.`)}>Resend confirmation email</button>}
        <button type="button" className="button raised" disabled={busy} onClick={() => { if (confirm(`Send a password-reset link to ${data.email}? You never see the link.`)) void act("password-reset", undefined, `A reset link went to ${data.email}.`); }}>Send password-reset link</button>
        {canManage && (data.disabled_at ? <button type="button" className="button raised" disabled={busy} onClick={() => void act("enable", undefined, "The account works again.")}>Enable the account</button> : <button type="button" className="button raised" disabled={busy} onClick={disable}>Disable the account</button>)}
        <button type="button" className="button raised" disabled={busy || !data.sessions.length} onClick={() => { if (confirm("Sign this person out on every device?")) void act("sign-out", undefined, "Signed out everywhere."); }}>Sign out everywhere</button>
      </div>}
      <h3>Notes</h3>
      {canHelp && <div className="person-note"><textarea rows={2} maxLength={2000} value={note} placeholder="What happened, e.g. called about billing" onChange={event => setNote(event.target.value)} /><button type="button" className="button raised" disabled={busy || !note.trim()} onClick={() => void saveNote()}>Save note</button></div>}
      {notes.length === 0 ? <p className="muted">No notes yet.</p> : <ol className="members-notes">{notes.map(n => <li key={n.id}><p>{n.note}</p><small className="muted">{n.author || "Staff"} · {when(n.created_at)}</small></li>)}</ol>}
      <h3>Agencies</h3>
      {data.agencies.length === 0 ? <p className="muted">In no agency.</p> : <ul className="goals-set">{data.agencies.map((agency: any) => <li key={agency.org_id}><button type="button" className="staff-text-button" onClick={() => onAgency(agency.org_id)}>{agency.name || "Unnamed agency"}</button> <span className="muted">{agency.owner ? "Owner" : (agency.roles || []).map((role: string) => workspaceRoleName(role)).join(", ")}</span></li>)}</ul>}
      <h3>Devices</h3>
      {data.sessions.length === 0 ? <p className="muted">Signed in nowhere.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Device</th><th>Country</th><th>Signed in</th><th>Last used</th></tr></thead><tbody>
        {data.sessions.map((session: any, index: number) => <tr key={index}><td>{session.device || (session.kind === "desktop" ? "Desktop app" : "Browser")}</td><td>{session.country || "—"}</td><td>{when(session.created_at)}</td><td>{when(session.last_seen_at)}</td></tr>)}
      </tbody></table></div>}
      <h3>History</h3>
      {data.history.length === 0 ? <p className="muted">Nothing is recorded.</p> : <ol className="access-history-list">{(data.history as HistoryEntry[]).map(entry => <li key={String(entry.id)}><time>{when(entry.at)}</time><span>{describeEntry(entry, "platform")}</span></li>)}</ol>}
      <p className="muted">Opening this page is recorded in the management's access history.</p>
    </>}
  </section>;
}
