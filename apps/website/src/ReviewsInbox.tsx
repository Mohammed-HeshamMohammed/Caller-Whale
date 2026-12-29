import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { ApiError, needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { SharedNumbers } from "./SharedNumbers.tsx";

const gateway = (import.meta.env.VITE_CALLERWHALE_GATEWAY_URL || "https://gate.callerwhale.com").replace(/\/$/, "");
const when = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const whenIso = (value?: string) => (value ? new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const phoneWords = (key: string) => (key.length === 10 ? `(${key.slice(0, 3)}) ${key.slice(3, 6)}-${key.slice(6)}` : key);
const PARTS = [["sign_in", "Sign-in"], ["crm", "CRM"], ["calls", "Calls"], ["texts", "Texts"], ["chats", "Chats"], ["email", "Email"]];

/** A request to the CRM through the gateway: its staff routes, or, with `org`, one made inside that workspace. */
export async function gatewayCall(auth: Auth, method: string, path: string, body?: object, org?: string) {
  const token = await auth.accessToken();
  if (!token) throw new Error("Sign in again to continue.");
  const response = await fetch(`${gateway}${path}`, { method, headers: { Authorization: `Bearer ${token}`, ...(org ? { "x-callerwhale-org": org } : {}), ...(body ? { "Content-Type": "application/json" } : {}) }, body: body ? JSON.stringify(body) : undefined });
  const result = await response.json().catch(() => null);
  if (!response.ok) throw new ApiError(result?.error?.message || result?.error || "The request could not be completed.", result?.error?.code);
  return result;
}

type Tab = "approvals" | "resets" | "reports" | "dnc" | "status" | "breach";
type Counts = Record<Tab, number>;

/** How many things wait for staff, for the sidebar's count. */
export async function reviewsWaiting(request: Api, auth: Auth): Promise<number> {
  const [approvals, resets, reports, dnc, status] = await Promise.all([
    request("GET", "/v1/admin/approvals").catch(() => ({ approvals: [] })),
    request("GET", "/v1/admin/reset-requests").catch(() => ({ requests: [] })),
    request("GET", "/v1/admin/invitation-reports").catch(() => ({ reports: [] })),
    gatewayCall(auth, "GET", "/api/v1/platform/do-not-call").catch(() => ({ waiting: [], reviews: [] })),
    request("GET", "/v1/status").catch(() => ({ open: [] })),
  ]);
  return (approvals.approvals || []).filter((item: any) => !item.decided_at).length + (resets.requests || []).filter((item: any) => !item.decided_at).length + (reports.reports || []).filter((item: any) => !item.handled_at).length
    + (dnc.waiting || []).length + (dnc.reviews || []).length + (status.open || []).length;
}

/** The Reviews inbox: everything that waits for Caller Whale staff in one place. Account resets after a lost authenticator, reported
 * invitations, the shared do-not-call database, the status page's incidents and breach notices to agency owners. */
export function ReviewsInbox({ request, auth, canManage, canAct }: { request: Api; auth: Auth; canManage: boolean; canAct: boolean }) {
  const [tab, setTab] = useState<Tab>(canManage ? "approvals" : "resets");
  const [approvals, setApprovals] = useState<any[] | null>(null);
  const [again, setAgain] = useState(0);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [resets, setResets] = useState<any[] | null>(null);
  const [reports, setReports] = useState<any[] | null>(null);
  const [dnc, setDnc] = useState<any>(null);
  const [status, setStatus] = useState<any>(null);
  const [notices, setNotices] = useState<any[] | null>(null);
  const second = useSecondStep(auth, "This change needs a code entered just now.");

  useEffect(() => {
    if (canManage) request("GET", "/v1/admin/approvals").then(result => setApprovals(result.approvals || []), () => setApprovals([]));
    request("GET", "/v1/admin/reset-requests").then(result => setResets(result.requests || []), () => setResets([]));
    request("GET", "/v1/admin/invitation-reports").then(result => setReports(result.reports || []), () => setReports([]));
    gatewayCall(auth, "GET", "/api/v1/platform/do-not-call").then(setDnc, () => setDnc({ waiting: [], reviews: [], heavy_markers: [], error: true }));
    request("GET", "/v1/status").then(setStatus, () => setStatus({ open: [], past: [] }));
    request("GET", "/v1/admin/breach-notices").then(result => setNotices(result.notices || []), () => setNotices([]));
  }, [again]);

  const counts: Counts = {
    approvals: (approvals || []).filter(item => !item.decided_at).length,
    resets: (resets || []).filter(item => !item.decided_at).length,
    reports: (reports || []).filter(item => !item.handled_at).length,
    dnc: (dnc?.waiting || []).length + (dnc?.reviews || []).length,
    status: (status?.open || []).length,
    breach: (notices || []).filter(item => !item.sent_at).length,
  };
  const act = (work: () => Promise<unknown>, done: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await work(); setAgain(n => n + 1); setMessage(done); }
    catch (error) {
      if (needsSecondStep(error)) { setBusy(false); throw error; }
      setMessage(error instanceof Error ? error.message : "That could not be done.");
    }
    setBusy(false);
  });
  const ask = (question: string) => { const answer = prompt(question, ""); return answer && answer.trim() ? answer.trim() : null; };

  const tabs: [Tab, string][] = [...(canManage ? [["approvals", "Approvals"] as [Tab, string]] : []), ["resets", "Account resets"], ["reports", "Reported invitations"], ["dnc", "Do-not-call"], ["status", "Status page"], ["breach", "Breach notices"]];
  return <section className="admin-manage card reviews-inbox" aria-label="Reviews">
    <div><h2>Waiting for staff</h2><p className="muted">Each decision is kept.</p></div>
    <div className="settings-tabs" role="tablist" aria-label="Reviews">
      {tabs.map(([key, label]) => <button key={key} type="button" role="tab" aria-selected={tab === key} onClick={() => { setTab(key); setMessage(""); }}>{label}{counts[key] > 0 && <span className="reviews-count">{counts[key]}</span>}</button>)}
    </div>
    {second.prompt}
    {message && <p className="notice" role="status">{message}</p>}

    {tab === "approvals" && (approvals === null ? <p className="muted" role="status">Loading…</p> : approvals.length === 0 ? <p className="muted">Nothing waits for approval. When a system admin pauses an agency, sends breach notices or makes a new system admin, it waits here for the owner or cofounder. What the owner and cofounder do themselves never waits.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>What</th><th>Asked by</th><th>Asked</th><th>Decision</th></tr></thead><tbody>
      {approvals.map(item => <tr key={item.id}><td className="reviews-text">{item.summary}<ApprovalDetail item={item} /></td><td>{item.asked_name || "—"}</td><td>{when(item.asked_at)}</td><td>{item.decided_at ? <>{item.decision === "approved" ? "Approved" : item.decision === "failed" ? "Approved, but it failed" : "Refused"} by {item.decided_name || "—"}<small className="admin-member-email">{item.failure || when(item.decided_at)}</small></> : <span className="invitation-row-actions">
        {item.can_approve && <button type="button" className="staff-text-button is-main" disabled={busy} onClick={() => { if (confirm(`Approve this? ${item.summary}. It happens at once.`)) void act(() => request("POST", `/v1/admin/approvals/${item.id}/approve`), "Approved and done."); }}>Approve</button>}
        {item.can_refuse && <button type="button" className="staff-text-button" disabled={busy} onClick={() => { if (confirm(`${item.can_approve ? "Refuse this" : "Take this back"}? ${item.summary}.`)) void act(() => request("POST", `/v1/admin/approvals/${item.id}/refuse`), item.can_approve ? "Refused." : "Taken back."); }}>{item.can_approve ? "Refuse" : "Take back"}</button>}
        {!item.can_refuse && "Waits for a founder"}
        <small className="admin-member-email">lapses {when(item.ends_at)}</small>
      </span>}</td></tr>)}
    </tbody></table></div>)}

    {tab === "resets" && (resets === null ? <p className="muted" role="status">Loading…</p> : resets.length === 0 ? <p className="muted">No one asked for an account reset.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Account</th><th>What they said</th><th>Asked</th><th>Can be approved</th><th>Decision</th></tr></thead><tbody>
      {resets.map(item => <tr key={item.id}><td>{item.email}</td><td className="reviews-text">{item.reason}</td><td>{when(item.created_at)}</td><td>{when(item.ready_at)}</td><td>{item.decided_at ? `${item.decision === "approve" ? "Approved" : "Refused"} ${when(item.decided_at)}` : canManage ? <span className="invitation-row-actions">
        <button type="button" className="staff-text-button" disabled={busy || Date.now() / 1000 < item.ready_at} title={Date.now() / 1000 < item.ready_at ? "The 7-day wait is not over" : ""} onClick={() => { if (confirm(`Approve the reset for ${item.email}? Their authenticator and recovery codes are removed, they are signed out everywhere and get a reset email.`)) void act(() => request("POST", `/v1/admin/reset-requests/${item.id}/approve`), "Reset approved and emailed."); }}>Approve</button>
        <button type="button" className="staff-text-button" disabled={busy} onClick={() => { if (confirm(`Refuse the reset for ${item.email}?`)) void act(() => request("POST", `/v1/admin/reset-requests/${item.id}/refuse`), "Reset refused."); }}>Refuse</button>
      </span> : "Waiting"}</td></tr>)}
    </tbody></table></div>)}

    {tab === "reports" && (reports === null ? <p className="muted" role="status">Loading…</p> : reports.length === 0 ? <p className="muted">No invitation was reported.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Sent by</th><th>Why it was reported</th><th>Reported</th><th>Done</th></tr></thead><tbody>
      {reports.map(item => <tr key={item.invitation_id + item.reporter_id}><td>{item.org_name || "Management"}<small className="admin-member-email">{item.owner_name}</small></td><td>{item.inviter_name || "—"}</td><td className="reviews-text">{item.reason || "No reason given"}</td><td>{when(item.reported_at)}</td><td>{item.handled_at ? <span title={item.handled_note}>Closed {when(item.handled_at)}</span> : <button type="button" className="staff-text-button" disabled={busy || !canAct} onClick={() => { const note = ask("What was done? (looked and found nothing, warned the agency, ...)"); if (note) void act(() => request("POST", `/v1/admin/invitation-reports/${item.invitation_id}/${item.reporter_id}/handled`, { note }), "Report closed."); }}>Close</button>}</td></tr>)}
    </tbody></table></div>)}

    {tab === "dnc" && (dnc === null ? <p className="muted" role="status">Loading…</p> : dnc.error ? <p role="alert">The shared do-not-call database cannot be reached right now.</p> : <>
      <h3>Numbers waiting to be confirmed</h3>
      {(dnc.waiting || []).length === 0 ? <p className="muted">None.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Kind</th><th>Marked by</th><th>Since</th><th>Decision</th></tr></thead><tbody>
        {(dnc.waiting || []).map((item: any) => <tr key={item.id}><td>{phoneWords(item.phone_key)}</td><td>{item.kind === "complainer" ? "Known complainer" : "No calls from anyone"}</td><td>{(item.marks || []).length} {(item.marks || []).length === 1 ? "agency" : "agencies"}{(item.marks || [])[0]?.note ? <small className="admin-member-email">“{item.marks[0].note}”</small> : null}</td><td>{whenIso(item.created_at)}</td><td><span className="invitation-row-actions">
          <button type="button" className="staff-text-button" disabled={busy || !canAct} onClick={() => void act(() => gatewayCall(auth, "POST", `/api/v1/platform/do-not-call/${item.id}/confirm`), "Number confirmed for every agency.")}>Confirm</button>
          <button type="button" className="staff-text-button" disabled={busy || !canAct} onClick={() => { const reason = ask("Why is it removed?"); if (reason) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/do-not-call/${item.id}/remove`, { reason }), "Number removed."); }}>Remove</button>
        </span></td></tr>)}
      </tbody></table></div>}
      <h3>Agencies asking for a review</h3>
      {(dnc.reviews || []).length === 0 ? <p className="muted">None.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Their reason</th><th>Asked</th><th>Decision</th></tr></thead><tbody>
        {(dnc.reviews || []).map((item: any) => <tr key={item.id}><td>{phoneWords(item.phone_key)}</td><td className="reviews-text">{item.reason}</td><td>{whenIso(item.at)}</td><td><span className="invitation-row-actions">
          <button type="button" className="staff-text-button" disabled={busy || !canAct} onClick={() => { const note = ask("Why does it stay?"); if (note) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/do-not-call/reviews/${item.id}/keep`, { note }), "The number stays blocked."); }}>Keep blocked</button>
          <button type="button" className="staff-text-button" disabled={busy || !canAct} onClick={() => { const reason = ask("Why is it removed?"); if (reason) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/do-not-call/${item.block_id}/remove`, { reason }), "Number removed."); }}>Remove</button>
        </span></td></tr>)}
      </tbody></table></div>}
      {(dnc.heavy_markers || []).length > 0 && <p className="notice" role="note"><strong>Marking unusually many numbers today:</strong> {(dnc.heavy_markers || []).map((row: any) => `${row.marks} by one person`).join(", ")}. Look at their agency before confirming their numbers.</p>}
      <SharedNumbers auth={auth} canAct={canAct} />
    </>)}

    {tab === "status" && <StatusIncidents request={request} status={status} busy={busy || !canAct} act={act} />}

    {tab === "breach" && <BreachNotices request={request} notices={notices} busy={busy} act={act} canManage={canManage} />}
  </section>;
}

/** What exactly would happen, for the founder deciding: the parts of the request the summary leaves out. */
function ApprovalDetail({ item }: { item: any }) {
  const p = item.payload || {};
  const lines = item.action === "breach_notice" ? [`Agencies: ${(p.org_ids || []).join(", ")}`, `Known since ${when(p.discovered_at)}`, `What happened: ${p.what}`, `What to do: ${p.to_do}`]
    : item.action === "give_membership" ? [`Role: ${p.role === "solo" ? "Solo operator" : "Agency owner"}`, p.payment === "trial" ? `Trial of ${p.days} days` : `${p.months} months`, ...(p.amount_minor != null ? [`Amount paid (minor units): ${p.amount_minor}`] : []), ...(p.limits ? [`Limits: ${Object.entries(p.limits).map(([key, value]) => `${key} ${value ?? "unlimited"}`).join(", ")}`] : [])]
    : item.action === "management_invite" ? ["The link does nothing until this is approved. Refusing it ends the invitation."]
    : item.action === "pause_agency" ? [`Agency ${p.org_id}`] : [];
  return lines.length ? <details><summary>Details</summary>{lines.map(line => <p key={line}>{line}</p>)}</details> : null;
}

function StatusIncidents({ request, status, busy, act }: { request: Api; status: any; busy: boolean; act: (work: () => Promise<unknown>, done: string) => Promise<void> }) {
  const [parts, setParts] = useState<string[]>([]);
  const [severity, setSeverity] = useState("degraded");
  const [plan, setPlan] = useState({ title: "", message: "", from: "", until: "" });
  const planIt = (event: FormEvent) => {
    event.preventDefault();
    void act(() => request("POST", "/v1/admin/status/maintenance", { components: parts, title: plan.title.trim(), message: plan.message.trim(), starts_at: Math.floor(new Date(plan.from).getTime() / 1000), ends_at: Math.floor(new Date(plan.until).getTime() / 1000) }), "Planned. It is on the status page, and people who chose status emails were told.").then(() => setPlan({ title: "", message: "", from: "", until: "" }));
  };
  const [title, setTitle] = useState("");
  const [text, setText] = useState("");
  const open = (event: FormEvent) => {
    event.preventDefault();
    void act(() => request("POST", "/v1/admin/status/incidents", { components: parts, severity, title: title.trim(), message: text.trim() }), "Incident posted on the status page. People who chose status emails were told.")
      .then(() => { setTitle(""); setText(""); setParts([]); });
  };
  if (!status) return <p className="muted" role="status">Loading…</p>;
  return <>
    <h3>Open incidents</h3>
    {(status.open || []).length === 0 ? <p className="muted">Nothing is open. Everything shows as working.</p> : <ul className="reviews-incidents">{(status.open || []).map((item: any) => <li key={item.id}>
      <strong>{item.title}</strong> <span className="muted">{item.severity === "down" ? "Down" : "Degraded"} · {(item.components || []).join(", ")} · since {when(item.started_at)}</span>
      {(item.updates || []).length > 0 && <ul>{item.updates.map((update: any, index: number) => <li key={index}>{when(update.at)}: {update.message}</li>)}</ul>}
      <span className="invitation-row-actions">
        <button type="button" className="staff-text-button" disabled={busy} onClick={() => { const message = prompt("The update people will read:", ""); if (message?.trim()) void act(() => request("POST", `/v1/admin/status/incidents/${item.id}`, { message: message.trim() }), "Update posted."); }}>Post an update</button>
        <button type="button" className="staff-text-button" disabled={busy} onClick={() => { const message = prompt("How it was fixed (optional):", "") ?? null; if (message !== null) void act(() => request("POST", `/v1/admin/status/incidents/${item.id}`, { message: message.trim(), resolved: true }), "Marked resolved. Subscribers were told."); }}>Resolve</button>
      </span>
    </li>)}</ul>}
    <h3>Post an incident</h3>
    <form className="staff-form" onSubmit={open}>
      <fieldset className="reviews-parts"><legend>What is affected</legend>{PARTS.map(([key, label]) => <label key={key} className="invite-approval"><input type="checkbox" checked={parts.includes(key)} onChange={event => setParts(current => event.target.checked ? [...current, key] : current.filter(part => part !== key))} /> {label}</label>)}</fieldset>
      <div className="staff-fields">
        <label>How bad<select value={severity} onChange={event => setSeverity(event.target.value)}><option value="degraded">Degraded (slow or partly working)</option><option value="down">Down</option></select></label>
        <label>Title<input required maxLength={120} value={title} onChange={event => setTitle(event.target.value)} placeholder="Calls are not connecting" /></label>
      </div>
      <label>What people should know<textarea rows={3} maxLength={2000} value={text} onChange={event => setText(event.target.value)} /></label>
      <button className="button primary" disabled={busy || parts.length === 0 || !title.trim()}>Post on the status page</button>
    </form>
    <h3>Planned maintenance</h3>
    {(status.maintenance || []).map((item: any) => <p key={item.id}><strong>{item.title}</strong> <span className="muted">{when(item.starts_at)} to {when(item.ends_at)} · {(item.components || []).join(", ")}</span> <button type="button" className="staff-text-button" disabled={busy} onClick={() => { if (confirm("Cancel this maintenance? People are told.")) void act(() => request("DELETE", `/v1/admin/status/maintenance/${item.id}`), "Cancelled."); }}>Cancel</button></p>)}
    <form className="staff-form" onSubmit={planIt}>
      <p className="muted">It is for the parts ticked above.</p>
      <div className="staff-fields"><label>Title<input required maxLength={120} value={plan.title} onChange={event => setPlan({ ...plan, title: event.target.value })} /></label><label>From<input required type="datetime-local" value={plan.from} onChange={event => setPlan({ ...plan, from: event.target.value })} /></label><label>Until<input required type="datetime-local" value={plan.until} onChange={event => setPlan({ ...plan, until: event.target.value })} /></label></div>
      <label>What people should know<textarea rows={2} maxLength={2000} value={plan.message} onChange={event => setPlan({ ...plan, message: event.target.value })} /></label>
      <button className="button raised" disabled={busy || parts.length === 0}>Plan it</button>
    </form>
  </>;
}

function BreachNotices({ request, notices, busy, act, canManage }: { request: Api; notices: any[] | null; busy: boolean; act: (work: () => Promise<unknown>, done: string) => Promise<void>; canManage: boolean }) {
  const [orgs, setOrgs] = useState("");
  const [discovered, setDiscovered] = useState("");
  const [what, setWhat] = useState("");
  const [toDo, setToDo] = useState("");
  const send = (event: FormEvent) => {
    event.preventDefault();
    const ids = orgs.split(/[\s,]+/).map(id => id.trim()).filter(Boolean);
    if (!confirm(`Email a breach notice to the owners of ${ids.length} ${ids.length === 1 ? "agency" : "agencies"}? This cannot be taken back.`)) return;
    void act(() => request("POST", "/v1/admin/breach-notices", { org_ids: ids, discovered_at: Math.floor(new Date(discovered).getTime() / 1000), what: what.trim(), to_do: toDo.trim() }), "Notices sent. Check the list for any that failed.")
      .then(() => { setOrgs(""); setWhat(""); setToDo(""); });
  };
  if (notices === null) return <p className="muted" role="status">Loading…</p>;
  return <>
    <p className="muted">When agency data was exposed, each agency's owner must be told within 72 hours of Caller Whale knowing. The lawyer sets the wording.</p>
    {notices.length === 0 ? <p className="muted">No notice was ever sent.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Known since</th><th>Sent to</th><th>Sent</th><th>Within 72 hours</th></tr></thead><tbody>
      {notices.map(item => <tr key={item.id}><td>{item.org_id.slice(0, 8)}</td><td>{when(item.discovered_at)}</td><td>{item.sent_to || "—"}</td><td>{item.sent_at ? when(item.sent_at) : <span className="reviews-bad" title={item.failed}>Failed: {item.failed}</span>}</td><td>{item.within_72_hours ? "Yes" : item.sent_at ? "No" : `Due by ${when(item.due_by)}`}</td></tr>)}
    </tbody></table></div>}
    {canManage && <form className="staff-form" onSubmit={send}>
      <h3>Send a breach notice</h3>
      <label>Agency ids (one per line or comma)<textarea required rows={2} value={orgs} onChange={event => setOrgs(event.target.value)} /></label>
      <label>When Caller Whale knew<input required type="datetime-local" value={discovered} onChange={event => setDiscovered(event.target.value)} /></label>
      <label>What happened<textarea required rows={3} maxLength={5000} value={what} onChange={event => setWhat(event.target.value)} /></label>
      <label>What they should do<textarea required rows={3} maxLength={5000} value={toDo} onChange={event => setToDo(event.target.value)} /></label>
      <button className="button primary" disabled={busy}>Send notices</button>
    </form>}
  </>;
}
