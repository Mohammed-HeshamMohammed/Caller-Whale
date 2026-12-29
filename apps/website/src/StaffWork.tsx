import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { SavedViews } from "./StaffTools.tsx";
import { WORK_KINDS, dueWords, kindOfWork, stepName, type WorkKind } from "./staff-work.ts";
import { Loading } from "./ui.tsx";

type Work = { id: string; kind: string; org_id: string; org_name?: string; title: string; body: string; status: string; closed: boolean; fields: Record<string, string>; assignee_id: string; assignee_name: string; due_at: number; created_name: string; created_at: number; updated_at: number };
type Person = { user_id?: string; name: string; email?: string };
type Agency = { org_id: string; name: string; owner_name?: string };
const when = (seconds: number) => new Date(seconds * 1000).toLocaleString([], { dateStyle: "medium", timeStyle: "short" });
const dayOf = (seconds: number) => { if (!seconds) return ""; const d = new Date(seconds * 1000); return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10); };
const fromDay = (day: string) => (day ? Math.floor(new Date(`${day}T17:00`).getTime() / 1000) : 0);

/** The staff's work: today's list across every kind, or one kind with its form. */
export function StaffWork({ request, auth, canManage, canAct, onAgency, start }: { start?: { tab: string; query: string }; request: Api; auth: Auth; canManage: boolean; canAct: boolean; onAgency: (org: string) => void }) {
  const [tab, setTab] = useState(start?.tab || "today");
  const [filters, setFilters] = useState<{ query: string; closed: boolean } | undefined>(start?.query ? { query: start.query, closed: false } : undefined);
  const kinds = WORK_KINDS.filter(kind => canManage || !kind.manage);
  const kind = kindOfWork(tab);
  return <section className="admin-manage card" aria-label="Staff work">
    <div><h2>{kind ? kind.name : "Today"}</h2><p className="muted">{kind ? kind.about : "Everything open that has a date, soonest first."}</p></div>
    <div className="access-history-tools"><label>Show<select value={tab} onChange={event => { setFilters(undefined); setTab(event.target.value); }}><option value="today">Today, every kind</option>{kinds.map(item => <option key={item.key} value={item.key}>{item.name}</option>)}</select></label></div>
    {tab === "traceback" && <Traceback auth={auth} onAgency={onAgency} />}
    <WorkList key={tab} request={request} kind={kind} canAct={canAct} canManage={canManage} onAgency={onAgency} start={filters} onView={view => { if (view.tab === "today" || kinds.some(item => item.key === view.tab)) { setFilters({ query: view.query || "", closed: view.state === "closed" }); setTab(view.tab); } }} />
  </section>;
}

/** The records of one kind, one agency, or (neither) everything with a date. */
export function WorkList({ request, kind, org = "", canAct, canManage, onAgency, start, onView }: { request: Api; kind?: WorkKind; org?: string; canAct: boolean; canManage: boolean; onAgency?: (org: string) => void; start?: { query: string; closed: boolean }; onView?: (view: Record<string, string>) => void }) {
  const [list, setList] = useState<Work[] | null>(null);
  const [closed, setClosed] = useState(start?.closed || false);
  const [chosen, setChosen] = useState<string[]>([]);
  useEffect(() => { if (start) { setQuery(start.query); setClosed(start.closed); } }, [start]);
  const [again, setAgain] = useState(0);
  const [open, setOpen] = useState<Work | null>(null);
  const [adding, setAdding] = useState("");
  const [error, setError] = useState("");
  const [query, setQuery] = useState(start?.query || "");
  const [staff, setStaff] = useState<Person[]>([]);
  const [agencies, setAgencies] = useState<Agency[]>([]);
  useEffect(() => {
    let live = true;
    setError("");
    const path = `/v1/admin/records?${new URLSearchParams({ ...(kind ? { kind: kind.key } : {}), ...(org ? { org } : {}), ...(closed ? { closed: "1" } : {}) })}`;
    request("GET", path).then(result => { if (live) { setList(result.records || []); setChosen([]); } }, reason => { if (live) { setList([]); setError(reason instanceof Error ? reason.message : "This could not be loaded."); } });
    return () => { live = false; };
  }, [kind?.key, org, closed, again]);
  useEffect(() => {
    request("GET", "/v1/admin/staff").then(result => setStaff((result.staff || []).filter((person: Person) => person.user_id)), () => setStaff([]));
    if (!org) request("GET", "/v1/admin/agencies").then(result => setAgencies(result.agencies || []), () => setAgencies([]));
  }, [org]);
  const done = () => { setOpen(null); setAdding(""); setAgain(n => n + 1); };
  const form = adding ? kindOfWork(adding) : undefined;
  if (open) return <WorkForm request={request} kind={kindOfWork(open.kind)!} record={open} org={org} staff={staff} agencies={agencies} canAct={canAct} onDone={done} onAgency={onAgency} />;
  if (form) return <WorkForm request={request} kind={form} org={org} staff={staff} agencies={agencies} canAct={canAct} onDone={done} />;
  const addable = kind ? [kind] : org ? WORK_KINDS.filter(item => ["note", "task", "renewal", "abuse", ...(canManage ? ["business_check", "contract", "offboarding"] : [])].includes(item.key)) : [];
  const shown = (list || []).filter(item => `${item.title} ${item.body} ${item.org_name || ""} ${Object.values(item.fields || {}).join(" ")}`.toLowerCase().includes(query.trim().toLowerCase()));
  // Only what is on the screen is ever changed: a search narrows what was ticked.
  const ticked = shown.filter(item => chosen.includes(item.id));
  const sameKind = ticked.length > 0 && ticked.every(item => item.kind === ticked[0].kind) ? kindOfWork(ticked[0].kind) : undefined;
  const changeAll = async (change: object) => {
    setError("");
    try { await request("POST", "/v1/admin/records/bulk", { ids: ticked.map(item => item.id), ...change }); setAgain(n => n + 1); }
    catch (reason) { setError(reason instanceof Error ? reason.message : "Nothing was changed."); }
  };
  return <>
    <div className="access-history-tools">
      <label>Search<input maxLength={200} type="search" value={query} onChange={event => setQuery(event.target.value)} /></label>
      <label>State<select value={closed ? "closed" : "open"} onChange={event => setClosed(event.target.value === "closed")}><option value="open">Open</option><option value="closed">Finished</option></select></label>
      {onView && <SavedViews name="work" value={{ tab: kind?.key || "today", query, state: closed ? "closed" : "open" }} onPick={onView} />}
      {canAct && addable.map(item => <button key={item.key} type="button" className="button raised" onClick={() => setAdding(item.key)}>{item.add}</button>)}
    </div>
    {error && <p role="alert">{error}</p>}
    {ticked.length > 0 && <div className="access-history-tools bulk-tools" role="group" aria-label="Change the ticked ones">
      <strong>{ticked.length} ticked</strong>
      {sameKind && <label>Step<select value="" onChange={event => event.target.value && void changeAll({ status: event.target.value })}><option value="">Leave</option>{sameKind.steps.map(step => <option key={step} value={step}>{stepName(step)}</option>)}</select></label>}
      <label>With<select value="" onChange={event => event.target.value && void changeAll({ assignee_id: event.target.value === "nobody" ? "" : event.target.value })}><option value="">Leave</option><option value="nobody">Nobody</option>{staff.map(person => <option key={person.user_id} value={person.user_id}>{person.name || person.email}</option>)}</select></label>
      <BulkDate onSet={due => void changeAll({ due_at: due })} />
      <button type="button" className="staff-text-button" onClick={() => setChosen([])}>Untick</button>
    </div>}
    {!list ? <Loading kind="table" /> : shown.length === 0 ? <p className="muted">{list.length ? "Nothing matches." : closed ? "Nothing finished yet." : "Nothing open."}</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr>{canAct && <th><input type="checkbox" aria-label="Tick all" checked={ticked.length > 0 && ticked.length === Math.min(shown.length, 200)} onChange={event => setChosen(event.target.checked ? shown.slice(0, 200).map(item => item.id) : [])} /></th>}<th>What</th>{!org && <th>Agency</th>}<th>Step</th><th>With</th><th>Due</th></tr></thead><tbody>
      {shown.map(item => { const due = dueWords(item.due_at); return <tr key={item.id}>
        {canAct && <td><input type="checkbox" aria-label={`Tick ${item.title}`} checked={chosen.includes(item.id)} onChange={event => setChosen(event.target.checked ? [...chosen, item.id] : chosen.filter(id => id !== item.id))} /></td>}
        <td><button type="button" className="staff-text-button" onClick={() => setOpen(item)}>{item.title}</button>{!kind && <small className="admin-member-email">{kindOfWork(item.kind)?.name || item.kind}</small>}</td>
        {!org && <td>{item.org_name || "—"}</td>}<td>{stepName(item.status)}</td><td>{item.assignee_name || "Nobody"}</td>
        <td className={due.late && !item.closed ? "reviews-bad" : ""}>{item.closed ? "" : due.text || "—"}</td></tr>; })}
    </tbody></table></div>}
  </>;
}

function BulkDate({ onSet }: { onSet: (due: number) => void }) {
  const [day, setDay] = useState("");
  return <><label>Due<input type="date" value={day} onChange={event => setDay(event.target.value)} /></label><button type="button" className="staff-text-button" disabled={!day} onClick={() => onSet(fromDay(day))}>Set the date</button></>;
}

function WorkForm({ request, kind, record, org = "", staff, agencies, canAct, onDone, onAgency }: { request: Api; kind: WorkKind; record?: Work; org?: string; staff: Person[]; agencies: Agency[]; canAct: boolean; onDone: () => void; onAgency?: (org: string) => void }) {
  const [title, setTitle] = useState(record?.title || "");
  const [body, setBody] = useState(record?.body || "");
  const [status, setStatus] = useState(record?.status || kind.steps[0]);
  const [fields, setFields] = useState<Record<string, string>>(record?.fields || {});
  const [assignee, setAssignee] = useState(record?.assignee_id || "");
  const [due, setDue] = useState(dayOf(record?.due_at || 0));
  const [agency, setAgency] = useState(record?.org_id || org);
  const [notes, setNotes] = useState<{ at: number; by: string; note: string }[] | null>(null);
  const [note, setNote] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (record) request("GET", `/v1/admin/records/${record.id}/notes`).then(result => setNotes(result.notes || []), () => setNotes([])); }, [record?.id]);
  const run = async (work: () => Promise<unknown>) => { setBusy(true); setMessage(""); try { await work(); setBusy(false); return true; } catch (reason) { setMessage(reason instanceof Error ? reason.message : "That could not be saved."); setBusy(false); return false; } };
  const save = async (event: FormEvent) => {
    event.preventDefault();
    // A date left as it was keeps its exact time.
    const dueAt = record && due === dayOf(record.due_at) ? record.due_at : fromDay(due);
    const value = { kind: kind.key, org_id: agency, title, body, status, fields: Object.fromEntries(Object.entries(fields).filter(([, text]) => text.trim())), assignee_id: assignee, due_at: dueAt };
    if (await run(() => record ? request("PUT", `/v1/admin/records/${record.id}`, value) : request("POST", "/v1/admin/records", value))) onDone();
  };
  const say = async () => { if (note.trim() && await run(async () => { const result = await request("POST", `/v1/admin/records/${record!.id}/notes`, { note: note.trim() }); setNotes(result.notes || []); })) setNote(""); };
  return <form className="staff-form" onSubmit={save}>
    <button type="button" className="staff-text-button" onClick={onDone}>← Back</button>
    <fieldset disabled={!canAct || busy} className="work-fields">
      <div className="staff-fields">
        <label>{kind.name}: title<input required maxLength={200} value={title} onChange={event => setTitle(event.target.value)} /></label>
        <label>Step<select value={status} onChange={event => setStatus(event.target.value)}>{kind.steps.map(step => <option key={step} value={step}>{stepName(step)}</option>)}</select></label>
        <label>With<select value={assignee} onChange={event => setAssignee(event.target.value)}><option value="">Nobody</option>{staff.map(person => <option key={person.user_id} value={person.user_id}>{person.name || person.email}</option>)}</select></label>
        <label>Due<input type="date" value={due} onChange={event => setDue(event.target.value)} /></label>
        {!record && !org && <label>Agency<select required={Boolean(kind.org)} value={agency} onChange={event => setAgency(event.target.value)}><option value="">{kind.org ? "Choose an agency" : "None"}</option>{agencies.map(item => <option key={item.org_id} value={item.org_id}>{item.name || item.owner_name || item.org_id}</option>)}</select></label>}
        {kind.fields.filter(field => !field.long).map(field => <label key={field.key}>{field.label}<input maxLength={1000} value={fields[field.key] || ""} onChange={event => setFields({ ...fields, [field.key]: event.target.value })} /></label>)}
      </div>
      {kind.fields.filter(field => field.long).map(field => <label key={field.key}>{field.label}<textarea rows={3} maxLength={1000} value={fields[field.key] || ""} onChange={event => setFields({ ...fields, [field.key]: event.target.value })} /></label>)}
      <label>Details<textarea rows={4} maxLength={8000} value={body} onChange={event => setBody(event.target.value)} /></label>
      {canAct && <button className="button primary" disabled={busy || !title.trim()}>{busy ? "Saving…" : "Save"}</button>}
    </fieldset>
    {message && <p className="notice bad" role="alert">{message}</p>}
    {record && <>
      <p className="muted">Added {when(record.created_at)}{record.created_name ? ` by ${record.created_name}` : ""}.{record.org_id && onAgency ? <> About <button type="button" className="staff-text-button" onClick={() => onAgency(record.org_id)}>{record.org_name || "an agency"}</button>.</> : null}</p>
      <h3>Notes</h3>
      {notes === null ? <Loading /> : notes.length === 0 ? <p className="muted">None yet.</p> : <ol className="access-history-list">{notes.map((item, index) => <li key={index}><time>{when(item.at)}</time><span>{item.by ? `${item.by}: ` : ""}{item.note}</span></li>)}</ol>}
      {canAct && <div className="access-history-tools"><label>Add a note<textarea rows={2} maxLength={4000} value={note} onChange={event => setNote(event.target.value)} /></label><button type="button" className="button raised" disabled={busy || !note.trim()} onClick={() => void say()}>Add</button></div>}
    </>}
  </form>;
}

/** Who called a number around a time, across every agency: for a traceback request. */
function Traceback({ auth, onAgency }: { auth: Auth; onAgency: (org: string) => void }) {
  const [phone, setPhone] = useState("");
  const [at, setAt] = useState("");
  const [found, setFound] = useState<any[] | null>(null);
  const [message, setMessage] = useState("");
  const look = async (event: FormEvent) => {
    event.preventDefault(); setMessage(""); setFound(null);
    try { setFound((await gatewayCall(auth, "GET", `/api/v1/platform/traceback?phone=${encodeURIComponent(phone)}&at=${encodeURIComponent(new Date(at).toISOString())}`)).calls || []); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "The search did not work."); }
  };
  return <form className="staff-form" onSubmit={look}>
    <h3>Look a call up</h3>
    <div className="staff-fields"><label>Number called<input maxLength={40} required value={phone} onChange={event => setPhone(event.target.value)} placeholder="(512) 555-0100" /></label><label>Around<input required type="datetime-local" value={at} onChange={event => setAt(event.target.value)} /></label><button className="button raised">Look up</button></div>
    {message && <p className="notice bad" role="alert">{message}</p>}
    {found && (found.length === 0 ? <p className="muted">No call to that number within a day of then.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>When</th><th>Agency</th><th>Caller</th><th>Outcome</th><th>How it was made</th></tr></thead><tbody>{found.map((call, index) => <tr key={index}><td>{new Date(call.at).toLocaleString()}</td><td><button type="button" className="staff-text-button" onClick={() => onAgency(call.org_id)}>{call.agency || call.org_id}</button></td><td>{call.caller || "—"}</td><td>{call.outcome}</td><td>{call.source}</td></tr>)}</tbody></table></div>)}
    <p className="muted">Each search is recorded.</p>
  </form>;
}
