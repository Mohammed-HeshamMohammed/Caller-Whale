import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { CallingRules, Practice } from "./StaffTools.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";

const when = (value?: string | null) => (value ? new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const percent = (value?: number | null) => (value == null ? "—" : `${(Number(value) * 100).toFixed(2)}%`);
type Limits = { calls_stopped: boolean; texts_stopped: boolean; stop_reason: string; calls_per_lead: number; calls_at_once: number; calls_per_day: number; legal_hold: boolean; legal_hold_why: string };

/** Loads one of the CRM's staff lists, and says so when it cannot. */
function useCrm(auth: Auth, path: string, again = 0) {
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState("");
  useEffect(() => { let live = true; setError(""); gatewayCall(auth, "GET", path).then(result => live && setData(result), reason => live && setError(reason instanceof Error ? reason.message : "The CRM cannot be reached.")); return () => { live = false; }; }, [auth, path, again]);
  return { data, error };
}

/** What staff may do about an agency's calling, texting and data from the CRM's side. */
export function PlatformOps({ request, auth, canManage, onAgency }: { request: Api; auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [tab, setTab] = useState<"carrier" | "email" | "limits" | "rules" | "restores" | "deletions" | "learning" | "practice" | "choices">("carrier");
  const tabs = [["carrier", "Carrier and texting"], ["email", "Email standing"], ["limits", "Stops and limits"], ["rules", "Calling rules"], ["restores", "Restores"], ["deletions", "Agencies to delete"], ["learning", "Shared learning"], ["practice", "Practice agencies"], ["choices", "Captions and voicemail"]] as const;
  return <section className="admin-manage card" aria-label="Calling and data">
    <div><h2 className="sr-only">Calling and data</h2><p className="muted">How each agency stands with the carriers and with email, what is stopped or capped, and requests about its data.</p></div>
    <div className="settings-tabs" role="tablist" aria-label="Calling and data">{tabs.map(([key, label]) => <button key={key} type="button" role="tab" aria-selected={tab === key} onClick={() => setTab(key)}>{label}</button>)}</div>
    {tab === "carrier" && <Carrier auth={auth} canManage={canManage} onAgency={onAgency} />}
    {tab === "email" && <EmailStanding auth={auth} canManage={canManage} onAgency={onAgency} />}
    {tab === "limits" && <AllLimits auth={auth} onAgency={onAgency} />}
    {tab === "rules" && <CallingRules auth={auth} canManage={canManage} />}
    {tab === "practice" && <Practice request={request} auth={auth} canManage={canManage} onAgency={onAgency} />}
    {tab === "restores" && <Restores auth={auth} canManage={canManage} onAgency={onAgency} />}
    {tab === "deletions" && <Deletions request={request} canManage={canManage} onAgency={onAgency} />}
    {tab === "choices" && <Choices auth={auth} />}
    {tab === "learning" && <Learning auth={auth} canManage={canManage} onAgency={onAgency} />}
  </section>;
}

function useAct(auth: Auth, reload: () => void) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const second = useSecondStep(auth, "This change needs a code entered just now.");
  const act = (work: () => Promise<unknown>, done: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await work(); setMessage(done); reload(); }
    catch (reason) { if (needsSecondStep(reason)) { setBusy(false); throw reason; } setMessage(reason instanceof Error ? reason.message : "That could not be done."); }
    setBusy(false);
  });
  return { act, busy, note: <>{second.prompt}{message && <p className="notice" role="status">{message}</p>}</> };
}

type Choice = { name: string; title: string; label: string; options: { value: string; name: string; about: string }[] };
/** What every agency's calls run on (services/crm-core/platform_choices.go). */
const CHOICES: Choice[] = [
  { name: "captions", title: "Live captions", label: "Speed or accuracy", options: [
    { value: "", name: "Automatic (recommended)", about: "Starts with the fastest and becomes more accurate while the server has room." },
    { value: "light", name: "Fastest", about: "Words and finished lines come soonest, with a few more mistakes." },
    { value: "fast", name: "Balanced", about: "Fast words while people talk, and accurate finished lines." },
    { value: "best", name: "Most accurate", about: "The fewest mistakes while people talk. It is the most work for the server, so captions can come late when it is busy." },
  ] },
  { name: "voicemail", title: "Voicemail detection", label: "Who tells a voicemail from a person", options: [
    { value: "", name: "As the server is set", about: "Follows the phone service's own setting, which is Telnyx standard unless someone changed it." },
    { value: "standard", name: "Telnyx standard", about: "Telnyx's usual detection on each call." },
    { value: "premium", name: "Telnyx premium", about: "Telnyx's more accurate detection. Telnyx charges more for it on each call." },
    { value: "own", name: "Our own detector", about: "Our speech engine listens for what voicemails say and for the beep. When it is not sure, or cannot answer, the caller is put through." },
    { value: "off", name: "Off", about: "Nothing is detected: the caller is put through to voicemails too, and hangs up themselves." },
  ] },
];

/** The owner picks what every agency's calls run on; other staff see it. */
function Choices({ auth }: { auth: Auth }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, "/api/v1/platform/choices", again);
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  return <><p className="muted">One choice for every agency, from the next call on.{!data.can_change && " Only Caller Whale's owner changes it."}</p>
    {CHOICES.filter(choice => data.choices[choice.name]).map(choice => <OneChoice key={choice.name} auth={auth} choice={choice} now={data.choices[choice.name]} canChange={data.can_change} reload={() => setAgain(n => n + 1)} />)}</>;
}

function OneChoice({ auth, choice, now, canChange, reload }: { auth: Auth; choice: Choice; now: { value: string; changed_by: string; changed_at: string | null }; canChange: boolean; reload: () => void }) {
  const { act, busy, note } = useAct(auth, reload);
  const [picked, setPicked] = useState<string | null>(null);
  const value = picked ?? now.value;
  const option = choice.options.find(one => one.value === value);
  const save = (event: FormEvent) => { event.preventDefault(); void act(() => gatewayCall(auth, "PUT", `/api/v1/platform/choices/${choice.name}`, { value }), `Saved: ${option?.name.replace(" (recommended)", "")}. New calls in every agency follow it.`); };
  return <form className="staff-form" onSubmit={save} aria-label={choice.title}><h3>{choice.title}</h3>{note}
    <fieldset disabled={!canChange || busy} className="work-fields">
      <div className="staff-fields"><label>{choice.label}<select value={value} onChange={event => setPicked(event.target.value)}>{choice.options.map(one => <option key={one.value} value={one.value}>{one.name}</option>)}</select></label></div>
      <p className="muted">{option?.about}</p>
      {canChange && <button className="button primary" disabled={busy || value === now.value}>Save</button>}
    </fieldset>
    {now.changed_at && <p className="muted">Last changed by {now.changed_by || "the owner"}, {when(now.changed_at)}.</p>}
  </form>;
}

/** Each agency's email bounces and complaints over 30 days, its step (warned, limited, suspended), its appeal, and clearing a step (CRM-10, CRM-48). */
function EmailStanding({ auth, canManage, onAgency }: { auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, "/api/v1/platform/email", again);
  const { act, busy, note } = useAct(auth, () => setAgain(n => n + 1));
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  return <>{note}<p className="muted">Counted over 30 days, or since staff last cleared the agency. A permanent bounce or a complaint stops email to that address; the rates move the agency through warned, limited and suspended, and the owner is told at each step.</p>
    {data.agencies.length === 0 ? <p className="muted">No agency has sent email yet.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Standing</th><th>Sent</th><th>Bounces</th><th>Complaints</th><th>Their appeal</th><th>Review</th></tr></thead><tbody>
    {data.agencies.map((a: any) => <tr key={a.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.agency || "Unnamed agency"}</button></td>
      <td className={a.step === "ok" ? "" : "reviews-bad"}>{a.step}<small className="admin-member-email">{a.step === "ok" ? "" : `since ${when(a.since)}`}{a.reason ? ` · ${a.reason}` : ""}</small></td>
      <td>{Number(a.sent).toLocaleString()}</td><td>{a.bounces}<small className="admin-member-email">{percent(a.bounce_rate)}</small></td><td>{a.complaints}<small className="admin-member-email">{percent(a.complaint_rate)}</small></td>
      <td className="reviews-text">{a.appeal || "—"}{a.appeal_at && <small className="admin-member-email">{when(a.appeal_at)}</small>}</td>
      <td>{a.step !== "ok" && canManage ? <button type="button" className="staff-text-button" disabled={busy} onClick={() => { const text = prompt("What was reviewed? The agency's email goes back to good standing, counting starts again, and the owner is told.", ""); if (text?.trim()) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/email/${a.org_id}/clear`, { note: text.trim() }), "Cleared. The owner has been told."); }}>Clear</button> : a.cleared_at ? <span title={a.clear_note}>Cleared {when(a.cleared_at)}</span> : "—"}</td></tr>)}
  </tbody></table></div>}</>;
}

function Carrier({ auth, canManage, onAgency }: { auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, "/api/v1/platform/carrier", again);
  const { act, busy, note } = useAct(auth, () => setAgain(n => n + 1));
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  return <>{note}{data.agencies.length === 0 ? <p className="muted">No agency has registered with the carriers yet.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Registration</th><th>Texting</th><th>Opt-outs</th><th>Complaints</th><th>Their appeal</th><th>Review</th></tr></thead><tbody>
    {data.agencies.map((a: any) => <tr key={a.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.agency || "Unnamed agency"}</button></td>
      <td>{a.state || "—"}<small className="admin-member-email">{a.may_call ? "may call" : "may not call"} · {a.may_text ? "may text" : "may not text"}</small></td>
      <td className={a.step === "ok" ? "" : "reviews-bad"}>{a.step}<small className="admin-member-email">{a.reason}</small></td><td>{a.opt_outs} of {a.texts}<small className="admin-member-email">{percent(a.opt_out_rate)}</small></td><td>{a.complaints}<small className="admin-member-email">{percent(a.complaint_rate)}</small></td>
      <td className="reviews-text">{a.appeal || "—"}</td><td>{a.step !== "ok" && canManage ? <button type="button" className="staff-text-button" disabled={busy} onClick={() => { const text = prompt("What was reviewed? The agency's texting goes back to good standing.", ""); if (text?.trim()) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/carrier/${a.org_id}/clear`, { note: text.trim() }), "Cleared. The dialer applies it on its next report."); }}>Clear</button> : a.cleared_at ? <span title={a.clear_note}>Cleared {when(a.cleared_at)}</span> : "—"}</td></tr>)}
  </tbody></table></div>}</>;
}

function AllLimits({ auth, onAgency }: { auth: Auth; onAgency: (org: string) => void }) {
  const { data, error } = useCrm(auth, "/api/v1/platform/limits");
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  if (!data.agencies.length) return <p className="muted">No agency is stopped, capped or under a legal hold. Set one from the agency's page.</p>;
  return <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Stopped</th><th>Caps</th><th>Legal hold</th><th>Changed</th></tr></thead><tbody>
    {data.agencies.map((a: any) => <tr key={a.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.agency || "Unnamed agency"}</button></td>
      <td className={a.calls_stopped || a.texts_stopped ? "reviews-bad" : ""}>{[a.calls_stopped && "Calls", a.texts_stopped && "Texts"].filter(Boolean).join(" and ") || "—"}<small className="admin-member-email">{a.stop_reason}</small></td>
      <td>{[a.calls_per_lead && `${a.calls_per_lead} per lead`, a.calls_per_day && `${a.calls_per_day} a day`, a.calls_at_once && `${a.calls_at_once} at once`].filter(Boolean).join(", ") || "—"}</td><td>{a.legal_hold ? a.legal_hold_why || "Yes" : "—"}</td><td>{when(a.updated_at)}<small className="admin-member-email">{a.updated_by}</small></td></tr>)}
  </tbody></table></div>;
}

/** Stop calls or texts, cap them, or hold an agency's data: on the agency's own page. */
export function AgencyLimits({ auth, org, canManage }: { auth: Auth; org: string; canManage: boolean }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, `/api/v1/platform/agencies/${org}/limits`, again);
  const { act, busy, note } = useAct(auth, () => setAgain(n => n + 1));
  const [form, setForm] = useState<Limits | null>(null);
  const [why, setWhy] = useState("");
  useEffect(() => { if (data) { setForm(data.limits); setWhy(""); } }, [data]);
  if (error) return <><h3>Stops and limits</h3><p role="alert">{error}</p></>;
  if (!form) return <><h3>Stops and limits</h3><p className="muted" role="status">Loading…</p></>;
  const set = (change: Partial<Limits>) => setForm({ ...form, ...change });
  const save = (event: FormEvent) => { event.preventDefault(); void act(() => gatewayCall(auth, "PUT", `/api/v1/platform/agencies/${org}/limits`, { ...form, why: why.trim() }), "Saved. It works from the next call or text."); };
  return <form className="staff-form" onSubmit={save}>
    <h3>Stops and limits</h3>
    {note}
    {data.limits.stop_reason && <p className="notice bad" role="alert"><strong>Stopped:</strong> {data.limits.stop_reason}</p>}
    {data.limits.legal_hold && <p className="notice" role="note"><strong>Legal hold:</strong> {data.limits.legal_hold_why}. No lead of this agency can be deleted.</p>}
    <fieldset disabled={!canManage || busy} className="work-fields">
      <label className="invite-approval"><input type="checkbox" checked={form.calls_stopped} onChange={event => set({ calls_stopped: event.target.checked })} /> Stop their calls</label>
      <label className="invite-approval"><input type="checkbox" checked={form.texts_stopped} onChange={event => set({ texts_stopped: event.target.checked })} /> Stop their texts</label>
      <label className="invite-approval"><input type="checkbox" checked={form.legal_hold} onChange={event => set({ legal_hold: event.target.checked })} /> Legal hold: nothing is deleted</label>
      <div className="staff-fields">{([["calls_per_lead", "Calls to one lead or its number in 24 hours"], ["calls_per_day", "Calls in 24 hours"], ["calls_at_once", "Calls at once"]] as const).map(([key, label]) => <label key={key}>{label} (0: no cap)<input type="number" min={0} max={1000000} value={form[key]} onChange={event => set({ [key]: Math.max(0, Number(event.target.value) || 0) } as Partial<Limits>)} /></label>)}</div>
      {canManage && <><label>Why (the owner reads this when calls or texts are stopped)<input required minLength={5} maxLength={1000} value={why} onChange={event => setWhy(event.target.value)} /></label><button className="button primary" disabled={busy || why.trim().length < 5}>Save</button></>}
    </fieldset>
    {data.changes.length > 0 && <details><summary>Changes ({data.changes.length})</summary><ol className="access-history-list">{data.changes.map((change: any, index: number) => <li key={index}><time>{when(change.at)}</time><span>{change.by}: {change.why}<small className="muted"> {[change.limits.calls_stopped && "calls stopped", change.limits.texts_stopped && "texts stopped", change.limits.legal_hold && "legal hold", change.limits.calls_per_lead && `${change.limits.calls_per_lead} per lead`, change.limits.calls_per_day && `${change.limits.calls_per_day} a day`, change.limits.calls_at_once && `${change.limits.calls_at_once} at once`].filter(Boolean).join(", ") || "nothing stopped or capped"}</small></span></li>)}</ol></details>}
  </form>;
}

const deletionWords: Record<string, string> = { dry_run: "Counted only", deleted: "Deleted", refused: "Refused: legal hold", failed: "Not deleted yet" };
const day = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");

/** Closed agencies past their 30 days to reopen, what each holds, and the switch that deletes them (CRM-05). */
function Deletions({ request, canManage, onAgency }: { request: Api; canManage: boolean; onAgency: (org: string) => void }) {
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const load = () => request("GET", "/v1/admin/agency-deletions").then(setData, reason => setError(reason instanceof Error ? reason.message : "The list could not be loaded."));
  useEffect(() => { void load(); }, []);
  const flip = async (on: boolean) => {
    if (on && !confirm("Turn deleting on? Every closed agency past its 30 days is deleted for good: its leads, calls, texts, notes and chats. This cannot be undone. Invoices, the workspace record and its phone numbers are kept. An agency under a legal hold is refused.")) return;
    setBusy(true); setMessage("");
    try { await request("PUT", "/v1/admin/agency-deletion-switch", { on }); setMessage(on ? "Deleting is on. Agencies already due are deleted now; refresh in a minute." : "Deleting is off. Agencies are counted only."); await load(); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "That could not be changed."); }
    setBusy(false);
  };
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  return <>{message && <p className="notice" role="status">{message}</p>}
    <div className={data.on ? "notice bad" : "notice"} role="note"><strong>Deleting is {data.on ? "on" : "off"}.</strong> {data.on ? "Closed agencies past their 30 days to reopen are deleted once a day." : "Closed agencies past their 30 days are counted, and nothing is deleted."}{data.changed_by && <small className="admin-member-email"> Turned {data.on ? "on" : "off"} by {data.changed_by}, {day(data.changed_at)}.</small>}
      {canManage && <> <button type="button" className="staff-text-button" disabled={busy} onClick={() => void flip(!data.on)}>{data.on ? "Turn off" : "Turn on"}</button></>}</div>
    <p className="muted">Deleted: leads, calls, texts, recordings' records, notes, imports and agency chats. Kept: invoices, the workspace record, people's sign-in accounts, and phone numbers until released with the carrier.</p>
    {data.agencies.length === 0 ? <p className="muted">No closed agency is past its 30 days.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Due</th><th>State</th><th>Rows</th><th>Checked</th></tr></thead><tbody>
      {data.agencies.map((a: any) => <tr key={a.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.name}</button></td><td>{day(a.due_at)}</td>
        <td className={a.mode === "refused" || a.mode === "failed" ? "reviews-bad" : ""}>{deletionWords[a.mode] || a.mode}<small className="admin-member-email">{a.mode === "deleted" ? day(a.deleted_at) : a.report?.why || (a.report?.complete === false ? "Not every service answered." : "")}</small></td>
        <td>{Number(a.report?.would_delete_rows || 0).toLocaleString()}<small className="admin-member-email">{(a.report?.services || []).map((s: any) => `${s.service}: ${s.error || Number(s.would_delete_rows || 0).toLocaleString()}`).join(" · ")}</small></td><td>{day(a.checked_at)}</td></tr>)}
    </tbody></table></div>}</>;
}

const restoreWords: Record<string, string> = { waiting_owner: "Waiting for the owner", confirmed: "The owner agreed", done: "Done", failed: "Failed", cancelled: "Cancelled" };
function Restores({ auth, canManage, onAgency }: { auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, "/api/v1/platform/restores", again);
  const { act, busy, note } = useAct(auth, () => setAgain(n => n + 1));
  const [org, setOrg] = useState("");
  const [day, setDay] = useState("");
  const [reason, setReason] = useState("");
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  const ask = (event: FormEvent) => { event.preventDefault(); void act(() => gatewayCall(auth, "POST", "/api/v1/platform/restores", { org_id: org.trim(), backup_date: day, reason: reason.trim() }), "Asked. The owner must agree before it can run.").then(() => { setOrg(""); setReason(""); }); };
  return <>{note}
    {data.restores.length === 0 ? <p className="muted">No restore was ever asked for.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Backup of</th><th>Why</th><th>State</th><th>Action</th></tr></thead><tbody>
      {data.restores.map((r: any) => <tr key={r.id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(r.org_id)}>{r.agency || "Unnamed agency"}</button></td><td>{r.backup_date}</td><td className="reviews-text">{r.reason}</td><td>{restoreWords[r.status] || r.status}<small className="admin-member-email">{r.report?.error || when(r.ran_at || r.confirmed_at || r.requested_at)}</small></td>
        <td>{canManage ? <span className="invitation-row-actions">{r.status === "confirmed" && <button type="button" className="staff-text-button" disabled={busy} onClick={() => { if (confirm(`Replace everything ${r.agency || "this agency"} has now with the backup of ${r.backup_date}? This cannot be undone. The backup must already be restored into the copy database.`)) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/restores/${r.id}/run`), "Restored."); }}>Run</button>}{["waiting_owner", "confirmed"].includes(r.status) && <button type="button" className="staff-text-button" disabled={busy} onClick={() => void act(() => gatewayCall(auth, "POST", `/api/v1/platform/restores/${r.id}/cancel`), "Cancelled.")}>Cancel</button>}</span> : "—"}</td></tr>)}
    </tbody></table></div>}
    {canManage && <form className="staff-form" onSubmit={ask}><h3>Ask an owner to agree to a restore</h3><div className="staff-fields"><label>Agency id<input required value={org} onChange={event => setOrg(event.target.value)} /></label><label>Day of the backup<input type="date" required value={day} onChange={event => setDay(event.target.value)} /></label></div><label>Why (the owner reads this)<textarea required minLength={5} maxLength={1000} rows={2} value={reason} onChange={event => setReason(event.target.value)} /></label><button className="button primary" disabled={busy}>Ask the owner</button></form>}
  </>;
}

function Learning({ auth, canManage, onAgency }: { auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [again, setAgain] = useState(0);
  const { data, error } = useCrm(auth, "/api/v1/platform/learning", again);
  const { act, busy, note } = useAct(auth, () => setAgain(n => n + 1));
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  const answer = (a: any, ok: boolean) => { const text = prompt(ok ? "What was checked? (with the lawyer's guidance)" : "What must the agency change? The owner reads this.", ""); if (text?.trim()) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/learning/${a.org_id}/notice-checked`, { ok, note: text.trim() }), ok ? "Marked as covered." : "The owner was told."); };
  return <>{note}{data.agreements.length === 0 ? <p className="muted">No agency agreed to shared learning.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Agreed</th><th>Their notice to leads</th><th>Last run</th><th>Check</th></tr></thead><tbody>
    {data.agreements.map((a: any) => <tr key={a.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.agency || "Unnamed agency"}</button></td><td>{when(a.signed_at)}<small className="admin-member-email">version {a.version}{a.withdrawn_at ? ` · withdrawn ${when(a.withdrawn_at)}` : ""}</small></td>
      <td>{/^https:\/\//.test(a.notice_url || "") ? <a href={a.notice_url} target="_blank" rel="noopener noreferrer">Open</a> : "—"}<small className="admin-member-email">{a.notice_check_note}</small></td><td>{a.last_run ? `${when(a.last_run.at)}: ${a.last_run.passed ? "passed" : a.last_run.problem}` : "—"}</td>
      <td>{a.withdrawn_at ? "—" : a.notice_checked_at ? `Covered, ${when(a.notice_checked_at)}` : canManage ? <span className="invitation-row-actions"><button type="button" className="staff-text-button" disabled={busy} onClick={() => answer(a, true)}>Covered</button><button type="button" className="staff-text-button" disabled={busy} onClick={() => answer(a, false)}>Needs a change</button></span> : "Waiting"}</td></tr>)}
  </tbody></table></div>}</>;
}
