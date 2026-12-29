// Tools in the staff dashboard (saved views, tips, help articles, calling rules, practice agencies, settings) and the question owners are asked.
import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { helpArticles, type WrittenArticle } from "./content/help.ts";
import { areaCodes, parseViews, toClock, toMinutes, withView, type SavedView } from "./staff-tools.ts";
import { Loading } from "./ui.tsx";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

const errorText = (reason: unknown, other: string) => (reason instanceof Error ? reason.message : other);

/** Named sets of filters, kept in this browser. */
export function SavedViews({ name, value, onPick }: { name: string; value: Record<string, string>; onPick: (value: Record<string, string>) => void }) {
  const key = `cw-staff-views:${name}`;
  const [list, setList] = useState<SavedView[]>([]);
  useEffect(() => { try { setList(parseViews(localStorage.getItem(key))); } catch { setList([]); } }, [key]);
  const keep = (next: SavedView[]) => { setList(next); try { localStorage.setItem(key, JSON.stringify(next)); } catch { /* private window: kept until the page closes */ } };
  const same = list.find(item => JSON.stringify(item.value) === JSON.stringify(value));
  return <>
    {list.length > 0 && <label>Saved view<select value={same?.name || ""} onChange={event => { const found = list.find(item => item.name === event.target.value); if (found) onPick(found.value); }}><option value="">Choose</option>{list.map(item => <option key={item.name} value={item.name}>{item.name}</option>)}</select></label>}
    {same ? <button type="button" className="staff-text-button" onClick={() => keep(list.filter(item => item !== same))}>Forget this view</button>
      : <button type="button" className="staff-text-button" onClick={() => { const label = prompt("Name this view. It is kept in this browser.", "")?.trim().slice(0, 40); if (label) keep(withView(list, { name: label, value })); }}>Save this view</button>}
  </>;
}

/** Help articles: the built-in ones and those the staff wrote. Changing a built-in one replaces it on the public page. */
export function HelpEditor({ request, canAct }: { request: (path: string, method?: string, body?: unknown) => Promise<any>; canAct: boolean }) {
  const [written, setWritten] = useState<WrittenArticle[] | null>(null);
  const [form, setForm] = useState<(WrittenArticle & { fresh: boolean }) | null>(null);
  const [message, setMessage] = useState("");
  const load = () => request("/v1/admin/help-articles").catch(() => request("/v1/help-articles")).then(result => setWritten(result.articles || []), reason => { setWritten([]); setMessage(errorText(reason, "The articles could not be loaded.")); });
  useEffect(() => { void load(); }, [request]);
  if (!written) return <Loading />;
  const own = new Map(written.map(article => [article.slug, article]));
  const all = [...written, ...helpArticles.filter(article => !own.has(article.slug)).map(article => ({ slug: article.slug, topic: article.topic, title: article.title, body: article.body.join("\n\n"), hidden: false }))].sort((a, b) => a.topic.localeCompare(b.topic) || a.title.localeCompare(b.title));
  const builtIn = (slug: string) => helpArticles.some(article => article.slug === slug);
  const run = async (work: () => Promise<unknown>, done: string) => { setMessage(""); try { await work(); setForm(null); setMessage(done); await load(); } catch (reason) { setMessage(errorText(reason, "That could not be saved.")); } };
  const save = (event: FormEvent) => { event.preventDefault(); if (form) void run(() => request(`/v1/admin/help-articles/${form.slug}`, "PUT", { topic: form.topic, title: form.title, body: form.body, hidden: form.hidden }), "Saved. It shows on the help page now."); };
  return <>
    {message && <p className="notice" role="status">{message}</p>}
    {form ? <form className="staff-form" onSubmit={save}>
      <div className="staff-fields">
        <label>Topic<input required maxLength={60} value={form.topic} onChange={event => setForm({ ...form, topic: event.target.value })} /></label>
        <label>Title<input required maxLength={150} value={form.title} onChange={event => setForm({ ...form, title: event.target.value })} /></label>
        <label>Address (/help#…)<input maxLength={60} required pattern="[a-z0-9][a-z0-9-]{1,59}" title="Small letters, digits and dashes" disabled={!form.fresh} value={form.slug} onChange={event => setForm({ ...form, slug: event.target.value })} /></label>
      </div>
      <label>Text (an empty line starts a new paragraph)<textarea required rows={8} maxLength={10000} value={form.body} onChange={event => setForm({ ...form, body: event.target.value })} /></label>
      <label className="invite-approval"><input type="checkbox" checked={form.hidden} onChange={event => setForm({ ...form, hidden: event.target.checked })} /> Hidden from the help page</label>
      <div className="invitation-row-actions"><button className="button primary">Save</button><button type="button" className="staff-text-button" onClick={() => setForm(null)}>Cancel</button>
        {own.has(form.slug) && !form.fresh && <button type="button" className="staff-text-button" onClick={() => { if (confirm(builtIn(form.slug) ? "Go back to the built-in text?" : "Remove this article?")) void run(() => request(`/v1/admin/help-articles/${form.slug}`, "DELETE"), builtIn(form.slug) ? "The built-in text is back." : "Removed."); }}>{builtIn(form.slug) ? "Use the built-in text" : "Remove"}</button>}</div>
    </form> : <>
      {canAct && <button type="button" className="button raised" onClick={() => setForm({ slug: "", topic: "", title: "", body: "", hidden: false, fresh: true })}>Write an article</button>}
      <ul className="membership-list">{all.map(article => <li key={article.slug}><strong>{article.title}</strong> <span className="muted">{article.topic}{own.has(article.slug) ? (builtIn(article.slug) ? " · changed" : " · written here") : ""}{article.hidden ? " · hidden" : ""}</span> {canAct && <button type="button" className="staff-text-button" onClick={() => setForm({ ...article, fresh: false })}>Change</button>}</li>)}</ul>
    </>}
  </>;
}

type Rule = { id: string; name: string; area_codes: string[]; zones: string[]; days: number[]; from_min: number; until_min: number; per_day: number; texts: boolean; source: string; on: boolean; updated_at?: string; updated_by?: string };
const DAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const US_ZONES = ["America/New_York", "America/Chicago", "America/Denver", "America/Phoenix", "America/Los_Angeles", "America/Anchorage", "Pacific/Honolulu", "America/Puerto_Rico"];
const NEW_RULE: Rule = { id: "", name: "", area_codes: [], zones: [], days: [1, 2, 3, 4, 5, 6], from_min: 8 * 60, until_min: 20 * 60, per_day: 0, texts: false, source: "", on: true };

/** Hours, days and calls in a day for a group of area codes, like one state. Empty until someone enters one. */
export function CallingRules({ auth, canManage }: { auth: Auth; canManage: boolean }) {
  const [list, setList] = useState<Rule[] | null>(null);
  const [form, setForm] = useState<Rule | null>(null);
  const [codes, setCodes] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const load = () => gatewayCall(auth, "GET", "/api/v1/platform/calling-rules").then(result => setList(result.rules || []), reason => { setList([]); setMessage(errorText(reason, "The CRM cannot be reached.")); });
  useEffect(() => { void load(); }, [auth]);
  if (!list) return <Loading />;
  const open = (rule: Rule) => { setForm(rule); setCodes(rule.area_codes.join(" ")); setMessage(""); };
  const run = async (work: () => Promise<unknown>, done: string) => { setBusy(true); setMessage(""); try { await work(); setForm(null); setMessage(done); await load(); } catch (reason) { setMessage(errorText(reason, "That could not be saved.")); } setBusy(false); };
  const save = (event: FormEvent) => { event.preventDefault(); if (form) void run(() => gatewayCall(auth, form.id ? "PUT" : "POST", `/api/v1/platform/calling-rules${form.id ? `/${form.id}` : ""}`, { ...form, area_codes: areaCodes(codes) }), "Saved. It works from the next call."); };
  const toggle = <T,>(items: T[], item: T) => (items.includes(item) ? items.filter(x => x !== item) : [...items, item]);
  return <>
    <p className="muted">On top of 8:00 to 21:00 where the person lives, which always applies. Enter only what your lawyer gave you: nothing here is legal advice, and a number's area code may not be where its owner lives.</p>
    {message && <p className="notice" role="status">{message}</p>}
    {form ? <form className="staff-form" onSubmit={save}>
      <fieldset disabled={busy} className="work-fields">
        <div className="staff-fields">
          <label>Name<input required maxLength={100} value={form.name} onChange={event => setForm({ ...form, name: event.target.value })} placeholder="Florida" /></label>
          <label>From<input type="time" required value={toClock(form.from_min)} onChange={event => event.target.value && setForm({ ...form, from_min: toMinutes(event.target.value) })} /></label>
          <label>Until<input type="time" required value={toClock(form.until_min)} onChange={event => event.target.value && setForm({ ...form, until_min: toMinutes(event.target.value) })} /></label>
          <label>Calls to one number in 24 hours (0: no cap)<input type="number" min={0} max={1000} value={form.per_day} onChange={event => setForm({ ...form, per_day: Number(event.target.value) })} /></label>
        </div>
        <label>Area codes<textarea maxLength={4000} required rows={2} value={codes} onChange={event => setCodes(event.target.value)} placeholder="305 786 954" /></label>
        <div role="group" aria-label="Days calls are allowed" className="rule-checks"><strong>Days</strong>{DAYS.map((name, index) => <label key={name} className="invite-approval"><input type="checkbox" checked={form.days.includes(index)} onChange={() => setForm({ ...form, days: toggle(form.days, index) })} /> {name}</label>)}</div>
        <div role="group" aria-label="Time zones" className="rule-checks"><strong>Time zones (a call must fit in all of them)</strong>{[...new Set([...US_ZONES, ...form.zones])].map(zone => <label key={zone} className="invite-approval"><input type="checkbox" checked={form.zones.includes(zone)} onChange={() => setForm({ ...form, zones: toggle(form.zones, zone) })} /> {zone}</label>)}</div>
        <label className="invite-approval"><input type="checkbox" checked={form.texts} onChange={event => setForm({ ...form, texts: event.target.checked })} /> The hours and days count for texts too</label>
        <label className="invite-approval"><input type="checkbox" checked={form.on} onChange={event => setForm({ ...form, on: event.target.checked })} /> On</label>
        <label>Where this comes from<input required minLength={5} maxLength={1000} value={form.source} onChange={event => setForm({ ...form, source: event.target.value })} placeholder="Lawyer's letter of 3 December 2026" /></label>
        <div className="invitation-row-actions"><button className="button primary" disabled={!form.zones.length || !form.days.length}>Save</button><button type="button" className="staff-text-button" onClick={() => setForm(null)}>Cancel</button>
          {form.id && <button type="button" className="staff-text-button" onClick={() => { if (confirm(`Remove the rule ${form.name}? Its area codes go back to the ordinary hours.`)) void run(() => gatewayCall(auth, "DELETE", `/api/v1/platform/calling-rules/${form.id}`), "Removed."); }}>Remove</button>}</div>
      </fieldset>
    </form> : <>
      {canManage && <button type="button" className="button raised" onClick={() => open(NEW_RULE)}>Add a rule</button>}
      {list.length === 0 ? <p className="muted">No rules yet.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Rule</th><th>Area codes</th><th>Allowed</th><th>Calls a day</th><th>Where it comes from</th></tr></thead><tbody>
        {list.map(rule => <tr key={rule.id}><td>{canManage ? <button type="button" className="staff-text-button" onClick={() => open(rule)}>{rule.name}</button> : rule.name}<small className="admin-member-email">{rule.on ? (rule.texts ? "Calls and texts" : "Calls") : "Off"}</small></td>
          <td>{rule.area_codes.slice(0, 6).join(", ")}{rule.area_codes.length > 6 ? ` and ${rule.area_codes.length - 6} more` : ""}</td><td>{toClock(rule.from_min)} to {toClock(rule.until_min)}<small className="admin-member-email">{rule.days.map(day => DAYS[day]).join(", ")}</small></td><td>{rule.per_day || "No cap"}</td><td className="reviews-text">{rule.source}<small className="admin-member-email">{rule.updated_by}</small></td></tr>)}
      </tbody></table></div>}
    </>}
  </>;
}

/** Agencies with made-up leads, for learning the CRM. Their calls and texts stay stopped. */
export function Practice({ request, auth, canManage, onAgency }: { request: Api; auth: Auth; canManage: boolean; onAgency: (org: string) => void }) {
  const [list, setList] = useState<{ org_id: string; agency: string; by: string }[] | null>(null);
  const [agencies, setAgencies] = useState<{ org_id: string; name: string; owner_name: string }[]>([]);
  const [org, setOrg] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const load = () => gatewayCall(auth, "GET", "/api/v1/platform/practice").then(result => setList(result.agencies || []), reason => { setList([]); setMessage(errorText(reason, "The CRM cannot be reached.")); });
  useEffect(() => { void load(); request("GET", "/v1/admin/agencies").then(result => setAgencies(result.agencies || []), () => setAgencies([])); }, [auth]);
  if (!list) return <Loading />;
  const set = async (id: string, on: boolean) => { setBusy(true); setMessage(""); try { await gatewayCall(auth, "PUT", `/api/v1/platform/agencies/${id}/practice`, { on }); setOrg(""); setMessage(on ? "It has made-up leads now, and cannot call or text." : "The made-up leads are gone. Its calls and texts stay stopped until you lift that on its page."); await load(); } catch (reason) { setMessage(errorText(reason, "That could not be done.")); } setBusy(false); };
  return <>
    <p className="muted">For showing and learning the CRM. Choose an agency without leads of its own: it gets 24 made-up leads, and its calls and texts are stopped.</p>
    {message && <p className="notice" role="status">{message}</p>}
    {list.length === 0 ? <p className="muted">None yet.</p> : <ul className="membership-list">{list.map(item => <li key={item.org_id}><button type="button" className="staff-text-button" onClick={() => onAgency(item.org_id)}>{item.agency || "Unnamed agency"}</button> <span className="muted">by {item.by}</span> {canManage && <button type="button" className="staff-text-button" disabled={busy} onClick={() => { if (confirm("Take the made-up leads out? Anything else in the agency stays.")) void set(item.org_id, false); }}>Stop practising here</button>}</li>)}</ul>}
    {canManage && <form className="staff-form" onSubmit={event => { event.preventDefault(); const chosen = agencies.find(item => item.org_id === org); if (confirm(`Make ${chosen?.name || "this agency"} a practice agency? Its calls and texts stop at once.`)) void set(org, true); }}><div className="staff-fields"><label>Agency<select required value={org} onChange={event => setOrg(event.target.value)}><option value="">Choose an agency</option>{agencies.filter(item => !list.some(x => x.org_id === item.org_id)).map(item => <option key={item.org_id} value={item.org_id}>{item.name || item.owner_name || item.org_id}</option>)}</select></label><button className="button raised" disabled={busy || !org}>Make it a practice agency</button></div></form>}
  </>;
}

/** Which of the sign-in service's optional settings are missing, by name. */
type ServiceSettings = { service: string; settings?: { names: string[]; set: boolean; without: string; by_choice?: boolean }[]; error?: string };

/** Every service's missing optional settings, named by service, and any service that could not be asked (CRM-48). Names only, never a value. */
export function SettingsCheck({ request }: { request: Api }) {
  const [list, setList] = useState<ServiceSettings[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => { request("GET", "/v1/admin/settings-check").then(result => setList(result.services || [{ service: "auth", settings: result.settings || [] }]), reason => setError(errorText(reason, "The settings could not be checked."))); }, []);
  if (error) return <p role="alert">{error}</p>;
  if (!list) return <Loading />;
  const open = list.map(item => ({ ...item, missing: (item.settings || []).filter(setting => !setting.set && !setting.by_choice) })).filter(item => item.error || item.missing.length > 0);
  const byChoice = list.flatMap(item => (item.settings || []).filter(setting => !setting.set && setting.by_choice));
  return <>{open.map(item => <div key={item.service}>
    <h3>{item.service}</h3>
    {item.error ? <p className="notice bad">Not checked: {item.error}</p> : <ul className="goals-set">{item.missing.map(setting => <li key={setting.names[0]}><code>{setting.names.join(", ")}</code> <span className="muted">{setting.without}</span></li>)}</ul>}
  </div>)}{open.length === 0 && <p className="muted">Nothing is missing.</p>}
    {byChoice.length > 0 && <><h3>Off by choice</h3><p className="muted">Nothing to fix here: these stay off until you decide otherwise.</p><ul className="goals-set">{byChoice.map(setting => <li key={setting.names[0]}><code>{setting.names.join(", ")}</code> <span className="muted">{setting.without}</span></li>)}</ul></>}
    <p className="muted">Checked: {list.map(item => item.service).join(", ")}.</p></>;
}

/** Asked of an agency's owner and admins every three months: would you recommend us? */
export function SurveyCard({ auth, authBase, orgId }: { auth: Auth; authBase: string; orgId: string }) {
  const [state, setState] = useState<"" | "due" | "thanks">("");
  const [score, setScore] = useState<number | null>(null);
  const [why, setWhy] = useState("");
  const [error, setError] = useState("");
  const call = async (method: string, body?: object) => {
    const token = await auth.accessToken();
    if (!token) throw new Error("Sign in again.");
    const response = await steadyFetch(`${authBase}/v1/orgs/${orgId}/survey`, { method, headers: { Authorization: `Bearer ${token}`, ...(body ? { "Content-Type": "application/json" } : {}) }, body: body ? JSON.stringify(body) : undefined });
    const result = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(result.error || "That did not send. Try again in a moment.");
    return result;
  };
  useEffect(() => { let live = true; setState(""); setScore(null); call("GET").then(result => live && result.due && setState("due"), () => undefined); return () => { live = false; }; }, [auth, authBase, orgId]);
  if (!state) return null;
  if (state === "thanks") return <section className="card" aria-label="Survey"><p role="status">Thank you. We read every answer.</p></section>;
  const answer = async (body: object, next: "" | "thanks") => { setError(""); try { await call("POST", body); setState(next); } catch (reason) { setError(errorText(reason, "That did not send.")); } };
  return <section className="card" aria-labelledby={`survey-${orgId}`}>
    <h2 id={`survey-${orgId}`}>Would you recommend Caller Whale to another agency?</h2>
    <div className="survey-scores" role="group" aria-label="0, not at all, to 10, certainly">{Array.from({ length: 11 }, (_, n) => <button key={n} type="button" aria-pressed={score === n} className={score === n ? "is-current" : ""} onClick={() => setScore(n)}>{n}</button>)}</div>
    <p className="muted">0: not at all. 10: certainly.</p>
    {score !== null && <label>Why? (optional)<textarea rows={3} maxLength={900} value={why} onChange={event => setWhy(event.target.value)} /></label>}
    {error && <p className="notice bad" role="alert">{error}</p>}
    <div className="invitation-row-actions">{score !== null && <button type="button" className="button primary" onClick={() => void answer({ score, why }, "thanks")}>Send</button>}<button type="button" className="staff-text-button" onClick={() => void answer({ later: true }, "")}>Not now</button></div>
  </section>;
}
