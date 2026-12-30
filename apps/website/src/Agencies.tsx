import { useEffect, useMemo, useState } from "react";
import { AgencyPhoneNumbers } from "./AgencyPhoneNumbers.tsx";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { describeEntry, type HistoryEntry } from "./AccessHistory.tsx";
import { paymentNames, planText, usePlanNames } from "./plan-names.ts";
import { prettyRole, workspaceRoleName } from "./roles.ts";
import { AgencyLimits } from "./PlatformOps.tsx";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { SavedViews } from "./StaffTools.tsx";
import { WorkList } from "./StaffWork.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { Loading } from "./ui.tsx";

type Agency = { org_id: string; owner_id: string; name: string; features: string[]; members: number; paused: boolean; unpaid_since: number | null; closed_at: number | null;
  owner_name: string; owner_email: string; owner_last_active: number; plan: string; plan_status: string; period_end: number; created_at: number };
const DAY = 24 * 60 * 60;
const date = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleDateString([], { dateStyle: "medium" }) : "—");
const ago = (seconds?: number) => { if (!seconds) return "Never"; const days = Math.floor((Date.now() / 1000 - seconds) / DAY); return days <= 0 ? "Today" : days === 1 ? "Yesterday" : `${days} days ago`; };
export const FEATURES: Record<string, string> = { teams_v2: "New team rules (several leads, deputies, admins)" };

/** Why an agency may need a call from Caller Whale: the owner stopped signing in, nobody joined, its plan is about to end or ended,
 * it is unpaid or paused. Newest problems first. */
export function riskOf(a: Agency): string[] {
  const now = Date.now() / 1000;
  const out: string[] = [];
  if (a.closed_at) return ["Closed by its owner"];
  if (a.paused) out.push("Paused");
  if (a.unpaid_since) out.push(`Unpaid since ${date(a.unpaid_since)}`);
  if (a.period_end && a.period_end < now) out.push("Plan ended");
  else if (a.period_end && a.period_end - now < 7 * DAY) out.push(`Plan ends ${date(a.period_end)}`);
  if (!a.owner_last_active || now - a.owner_last_active > 14 * DAY) out.push(`Owner last active ${ago(a.owner_last_active).toLowerCase()}`);
  if (a.members <= 1 && a.created_at && now - a.created_at > 7 * DAY) out.push("Nobody joined after a week");
  return out;
}

/** Every agency, searchable, with the ones that may need a call first; one opens on its own page. */
export function Agencies({ request, auth, canManage, canAct, openOrg, onOpen, onPerson }: { request: Api; auth: Auth; canManage: boolean; canAct: boolean; openOrg: string; onOpen: (org: string) => void; onPerson: (user: string) => void }) {
  const planNames = usePlanNames(request);
  const [list, setList] = useState<Agency[] | null>(null);
  const [plansMissing, setPlansMissing] = useState(false);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<"all" | "risk" | "trial" | "paused">("all");
  const [chosen, setChosen] = useState<string[]>([]);
  const [task, setTask] = useState("");
  const [kind, setKind] = useState("task");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { request("GET", "/v1/admin/agencies").then(result => { setList(result.agencies || []); setPlansMissing(Boolean(result.plans_missing)); }, reason => setError(reason instanceof Error ? reason.message : "Agencies could not be loaded.")); }, []);
  const shown = useMemo(() => (list || []).filter(a => {
    const text = `${a.name} ${a.owner_name} ${a.owner_email} ${a.org_id}`.toLowerCase();
    if (query.trim() && !text.includes(query.trim().toLowerCase())) return false;
    if (filter === "risk") return riskOf(a).length > 0;
    if (filter === "trial") return a.plan_status === "trialing";
    if (filter === "paused") return a.paused;
    return true;
  }).sort((a, b) => riskOf(b).length - riskOf(a).length || a.name.localeCompare(b.name)), [list, query, filter]);
  if (openOrg) return <AgencyPage request={request} auth={auth} planNames={planNames} canManage={canManage} canAct={canAct} org={openOrg} onBack={() => onOpen("")} onPerson={onPerson} />;
  // Only what is on the screen counts: a search narrows what was ticked.
  const ticked = shown.filter(a => chosen.includes(a.org_id)).map(a => a.org_id);
  const giveAll = async () => {
    setBusy(true); setMessage("");
    try { await request("POST", "/v1/admin/records", { kind, title: task.trim(), org_ids: ticked }); setMessage(`Added for ${ticked.length} ${ticked.length === 1 ? "agency" : "agencies"}. They are under Work.`); setChosen([]); setTask(""); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "Nothing was added."); }
    setBusy(false);
  };
  const risky = (list || []).filter(a => riskOf(a).length > 0).length;
  return <section className="admin-manage card" aria-label="Agencies">
    <div><h2 className="sr-only">Every agency</h2><p className="muted">{list ? `${list.length} agencies. ${risky} may need a call from you.` : "Loading…"}</p></div>
    {error && <p role="alert">{error}</p>}
    {plansMissing && <p className="notice bad" role="status">Billing did not answer, so the plans are missing here. Open this page again in a moment.</p>}
    <div className="access-history-tools">
      <label>Search<input maxLength={200} type="search" value={query} onChange={event => setQuery(event.target.value)} placeholder="Agency, owner or email" /></label>
      <label>Show<select value={filter} onChange={event => setFilter(event.target.value as typeof filter)}><option value="all">Every agency</option><option value="risk">May need a call</option><option value="trial">On a trial</option><option value="paused">Paused</option></select></label>
      <SavedViews name="agencies" value={{ query, filter }} onPick={view => { setQuery(view.query || ""); setFilter((["risk", "trial", "paused"].includes(view.filter) ? view.filter : "all") as typeof filter); }} />
    </div>
    {message && <p className="notice" role="status">{message}</p>}
    {ticked.length > 0 && <form className="access-history-tools bulk-tools" aria-label="Add work for the ticked agencies" onSubmit={event => { event.preventDefault(); void giveAll(); }}>
      <strong>{ticked.length} ticked</strong>
      <label>Add a<select value={kind} onChange={event => setKind(event.target.value)}><option value="task">Task</option><option value="note">Note</option><option value="renewal">Renewal</option></select></label>
      <label>Title<input required maxLength={200} value={task} onChange={event => setTask(event.target.value)} /></label>
      <button className="button raised" disabled={busy || !task.trim()}>Add for each</button>
    </form>}
    {list && <div className="admin-table-wrap"><table className="admin-table"><thead><tr>{canAct && <th><input type="checkbox" aria-label="Tick all" checked={ticked.length > 0 && ticked.length === Math.min(shown.length, 200)} onChange={event => setChosen(event.target.checked ? shown.slice(0, 200).map(a => a.org_id) : [])} /></th>}<th>Agency</th><th>Owner</th><th>People</th><th>Plan</th><th>Needs attention</th></tr></thead><tbody>
      {shown.map(a => <tr key={a.org_id}>
        {canAct && <td><input type="checkbox" aria-label={`Tick ${a.name || "this agency"}`} checked={chosen.includes(a.org_id)} onChange={event => setChosen(event.target.checked ? [...chosen, a.org_id] : chosen.filter(id => id !== a.org_id))} /></td>}
        <td><button type="button" className="staff-text-button" onClick={() => onOpen(a.org_id)}>{a.name || "Unnamed agency"}</button></td>
        <td>{a.owner_name || "—"}<small className="admin-member-email">{a.owner_email}</small></td>
        <td>{a.members}</td>
        <td>{planText(planNames, a.plan, a.plan_status) || "—"}{a.period_end ? <small className="admin-member-email">until {date(a.period_end)}</small> : null}</td>
        <td>{riskOf(a).length ? <ul className="agency-risks">{riskOf(a).map(why => <li key={why}>{why}</li>)}</ul> : <span className="muted">Fine</span>}</td>
      </tr>)}
    </tbody></table></div>}
  </section>;
}

type AgencyCalls = { calls: number; reached: number; phone: { calls: number; answered: number; callers: number; minutes: number } | null };

/** One agency on one page: owner, plan, standing, people and when they were last active, teams, support, invitations and history. */
function AgencyPage({ request, auth, planNames, canManage, canAct, org, onBack, onPerson }: { request: Api; auth: Auth; planNames: Record<string, string>; canManage: boolean; canAct: boolean; org: string; onBack: () => void; onPerson: (user: string) => void }) {
  const [data, setData] = useState<any>(null);
  // The CRM keeps these: undefined while they load, null when the CRM cannot be reached.
  const [numbers, setNumbers] = useState<AgencyCalls | null | undefined>();
  useEffect(() => { let live = true; setNumbers(undefined); gatewayCall(auth, "GET", `/api/v1/platform/agencies/${org}/numbers`).then(result => live && setNumbers(result), () => live && setNumbers(null)); return () => { live = false; }; }, [auth, org]);
  const phone = numbers?.phone; // every call the phone service made or took; the others are the calls kept on leads
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [again, setAgain] = useState(0);
  const second = useSecondStep(auth, "This change needs a code entered just now.");
  useEffect(() => { setData(null); request("GET", `/v1/admin/agencies/${org}`).then(setData, reason => setError(reason instanceof Error ? reason.message : "This agency could not be loaded.")); }, [org, again]);
  const act = (work: () => Promise<unknown>, done: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await work(); setAgain(n => n + 1); setMessage(done); }
    catch (reason) { if (needsSecondStep(reason)) { setBusy(false); throw reason; } setMessage(reason instanceof Error ? reason.message : "That could not be done."); }
    setBusy(false);
  });
  const teamName = (id: string) => (data?.teams || []).find((team: any) => team.team_id === id)?.name || "";
  return <section className="admin-manage card agency-page" aria-label="Agency">
    <button type="button" className="staff-text-button" onClick={onBack}>← Every agency</button>
    {error ? <p role="alert">{error}</p> : !data ? <Loading>Loading the agency…</Loading> : <>
      <div><h2>{data.name || "Unnamed agency"}</h2><p className="muted">Owner: {data.owner?.name || "—"} · {data.owner?.email} · <code>{data.org_id}</code></p></div>
      {second.prompt}
      {message && <p className="notice" role="status">{message}</p>}
      <div className="agency-facts">
        <div><span className="muted">Plan</span><strong>{data.plan ? planText(planNames, data.plan.plan) || "None" : "Unknown"}</strong><small>{!data.plan ? "Billing did not answer" : data.plan.status === "trialing" ? "Trial" : paymentNames[data.plan.payment] || prettyRole(data.plan.payment || "")}{data.plan?.period_end ? ` · until ${date(data.plan.period_end)}` : ""}</small></div>
        <div><span className="muted">People</span><strong>{(data.people || []).length}</strong><small>{data.seats?.seats ? `${data.seats.used ?? ""} of ${data.seats.seats} seats` : ""}</small></div>
        <div><span className="muted">Standing</span><strong>{data.standing?.paused ? "Paused" : data.standing?.stage || "Working"}</strong><small>{data.standing?.unpaid_since ? `Unpaid since ${date(data.standing.unpaid_since)}` : ""}</small></div>
        <div><span className="muted">Support access</span><strong>{data.support?.until && data.support.until * 1000 > Date.now() ? "Open" : "Closed"}</strong><small>{data.support?.until && data.support.until * 1000 > Date.now() ? `until ${new Date(data.support.until * 1000).toLocaleString()}` : "The owner grants it"}</small></div>
        <div><span className="muted">Invitations waiting</span><strong>{data.invitations_waiting}</strong></div>
        <div><span className="muted">Calls, last 30 days</span><strong>{phone ? phone.calls.toLocaleString() : "—"}</strong><small>{phone ? `${phone.answered.toLocaleString()} answered · ${phone.callers} ${phone.callers === 1 ? "caller" : "callers"}` : numbers === undefined ? "Loading…" : "The phone service cannot be reached"}</small></div>
        <div><span className="muted">Minutes, last 30 days</span><strong>{phone ? phone.minutes.toLocaleString() : "—"}</strong></div>
        <div><span className="muted">Calls kept on leads</span><strong>{numbers ? numbers.calls.toLocaleString() : "—"}</strong><small>{numbers ? `${numbers.reached.toLocaleString()} reached · last 30 days` : numbers === null ? "The CRM cannot be reached" : "Loading…"}</small></div>
      </div>
      {canManage && <div className="agency-actions">
        <button type="button" className="button raised" disabled={busy} onClick={() => { const on = !data.standing?.paused; if (confirm(on ? "Pause this agency? Nobody in it can work until it is unpaused." : "Unpause this agency?")) void act(() => request("PUT", `/v1/admin/workspaces/${org}/paused`, { on }), on ? "The agency is paused." : "The agency works again."); }}>{data.standing?.paused ? "Unpause" : "Pause"}</button>
        {Object.entries(FEATURES).map(([key, label]) => <label key={key} className="invite-approval"><input type="checkbox" checked={(data.features || []).includes(key)} disabled={busy} onChange={event => void act(() => request("PUT", `/v1/admin/workspaces/${org}/features/${key}`, { on: event.target.checked }), `${label}: ${event.target.checked ? "on" : "off"}.`)} /> {label}</label>)}
      </div>}
      <AgencyPhoneNumbers auth={auth} org={org} canManage={canManage} owner={data.owner?.user_id || ""} people={data.people || []} teams={data.teams || []} plan={data.plan?.plan} seats={data.seats?.seats} agencies={() => request("GET", "/v1/admin/agencies").then(result => result.agencies || [])} />
      <AgencyLimits auth={auth} org={org} canManage={canManage} />
      <h3>Staff work on this agency</h3>
      <WorkList request={request} org={org} canAct={canAct} canManage={canManage} />
      <h3>People</h3>
      <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Person</th><th>Role</th><th>Team</th><th>Last active</th></tr></thead><tbody>
        {(data.people || []).map((person: any) => <tr key={person.user_id}><td><button type="button" className="staff-text-button" onClick={() => onPerson(person.user_id)}>{person.name || person.email}</button><small className="admin-member-email">{person.email}</small></td><td>{(person.roles || []).map((role: string) => workspaceRoleName(role)).join(", ")}{person.suspended_at ? " · suspended" : ""}</td><td>{(person.team_ids || []).map(teamName).filter(Boolean).join(", ") || "—"}</td><td className={!person.last_active_at || Date.now() / 1000 - person.last_active_at > 30 * DAY ? "reviews-bad" : ""}>{ago(person.last_active_at)}</td></tr>)}
      </tbody></table></div>
      {(data.support_threads || []).length > 0 && <><h3>Support conversations</h3><ul className="goals-set">{data.support_threads.map((thread: any) => <li key={thread.id}><strong>{thread.subject}</strong> <span className="muted">{thread.status}{thread.waiting_on ? ` · waiting on ${thread.waiting_on}` : ""} · {new Date(thread.updated_at).toLocaleString()}</span></li>)}</ul></>}
      <h3>History, last 90 days</h3>
      {(data.history || []).length === 0 ? <p className="muted">Nothing changed.</p> : <ol className="access-history-list">{(data.history as HistoryEntry[]).map(entry => <li key={String(entry.id)}><time>{new Date(entry.at * 1000).toLocaleString()}</time><span>{describeEntry(entry, "workspace")}</span></li>)}</ol>}
      <p className="muted">Opening this page is recorded in the management's access history.</p>
    </>}
  </section>;
}
