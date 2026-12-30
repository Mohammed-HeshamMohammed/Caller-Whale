import { useEffect, useMemo, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { money, MoneyByMonth, type Api } from "./OwnerViews.tsx";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { planText, usePlanNames } from "./plan-names.ts";
import { platformRoleName } from "./roles.ts";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { SettingsCheck } from "./StaffTools.tsx";
import { downloadCsv, firstSteps, healthOf, type Activity, type HealthAgency } from "./staff-health.ts";
import { Loading } from "./ui.tsx";

const when = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const day = (seconds?: number | null) => (seconds ? new Date(seconds * 1000).toLocaleDateString([], { dateStyle: "medium" }) : "—");
const errorText = (reason: unknown, other: string) => (reason instanceof Error ? reason.message : other);

/** How each agency is doing: health, first steps of the new ones, and whose plan ends soon. */
export function Health({ request, auth, canAct, onAgency }: { request: Api; auth: Auth; canAct: boolean; onAgency: (org: string) => void }) {
  const planNames = usePlanNames(request);
  const [agencies, setAgencies] = useState<HealthAgency[] | null>(null);
  const [activity, setActivity] = useState<Map<string, Activity> | null>(null);
  const [problem, setProblem] = useState("");
  const [tab, setTab] = useState<"health" | "new" | "renewals">("health");
  const [message, setMessage] = useState("");
  useEffect(() => {
    request("GET", "/v1/admin/agencies").then(result => { setAgencies((result.agencies || []).filter((a: HealthAgency) => !a.closed_at)); if (result.plans_missing) setProblem("Billing did not answer, so plans are not counted here."); }, reason => { setAgencies([]); setProblem(errorText(reason, "Agencies could not be loaded.")); });
    gatewayCall(auth, "GET", "/api/v1/platform/activity").then(result => setActivity(new Map((result.agencies || []).map((a: Activity) => [a.org_id, a]))), () => { setActivity(new Map()); setProblem("The CRM cannot be reached, so calls are not counted here."); });
  }, []);
  const rows = useMemo(() => (agencies || []).map(a => ({ a, activity: activity?.get(a.org_id), health: healthOf(a, activity?.get(a.org_id)) })).sort((x, y) => x.health.score - y.health.score || x.a.name.localeCompare(y.a.name)), [agencies, activity]);
  if (!agencies || !activity) return <Loading kind="table" />;
  const soon = rows.filter(({ a }) => a.period_end && a.period_end * 1000 < Date.now() + 60 * 86400_000).sort((x, y) => x.a.period_end - y.a.period_end);
  const fresh = rows.filter(({ a }) => a.created_at && Date.now() / 1000 - a.created_at < 90 * 86400).sort((x, y) => y.a.created_at - x.a.created_at);
  const name = (a: HealthAgency) => <><button type="button" className="staff-text-button" onClick={() => onAgency(a.org_id)}>{a.name || "Unnamed agency"}</button><small className="admin-member-email">{a.owner_name || a.owner_email}</small></>;
  const follow = async (a: HealthAgency, why: string) => {
    try { await request("POST", "/v1/admin/records", { kind: "task", org_id: a.org_id, title: `Call ${a.name || a.owner_name || "the agency"}`, body: why, due_at: Math.floor(Date.now() / 1000) + 86400 }); setMessage(`A task to call ${a.name || "them"} is in Work, for tomorrow.`); }
    catch (reason) { setMessage(errorText(reason, "The task could not be added.")); }
  };
  const count = (level: string) => rows.filter(row => row.health.level === level).length;
  return <section className="admin-manage card" aria-label="Health">
    <div><h2 className="sr-only">How agencies are doing</h2><p className="muted">{count("green")} well, {count("yellow")} to watch, {count("red")} at risk. The score is a start, to be tuned against who really leaves.</p></div>
    <div className="settings-tabs" role="tablist" aria-label="Health">{([["health", "Health"], ["new", `First 90 days (${fresh.length})`], ["renewals", `Plans ending (${soon.length})`]] as const).map(([key, label]) => <button key={key} type="button" role="tab" aria-selected={tab === key} onClick={() => setTab(key)}>{label}</button>)}</div>
    {problem && <p className="notice bad" role="alert">{problem}</p>}
    {message && <p className="notice" role="status">{message}</p>}
    {tab === "health" && <><button type="button" className="button raised" onClick={() => downloadCsv("agency-health", [["Agency", "Owner", "Email", "Score", "Why", "Calls 30 days", "Calls before", "Plan", "Plan ends"], ...rows.map(({ a, activity: c, health }) => [a.name, a.owner_name, a.owner_email, health.score, health.why.join("; "), c?.calls, c?.calls_before, planText(planNames, a.plan, a.plan_status), a.period_end ? new Date(a.period_end * 1000).toISOString().slice(0, 10) : ""])])}>Download CSV</button>
      <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Health</th><th>Why</th><th>Calls, 30 days</th><th>Action</th></tr></thead><tbody>
        {rows.map(({ a, activity: c, health }) => <tr key={a.org_id}><td>{name(a)}</td><td><span className={`health-dot health-${health.level}`}>{health.score}</span></td><td>{health.why.length ? <ul className="agency-risks">{health.why.map(text => <li key={text}>{text}</li>)}</ul> : <span className="muted">Fine</span>}</td><td>{c ? c.calls.toLocaleString() : "—"}<small className="admin-member-email">{c ? `${c.calls_before.toLocaleString()} before` : ""}</small></td><td>{health.why.length > 0 && canAct ? <button type="button" className="staff-text-button" onClick={() => void follow(a, health.why.join(". "))}>Follow up</button> : "—"}</td></tr>)}
      </tbody></table></div></>}
    {tab === "new" && (fresh.length === 0 ? <p className="muted">No agency is in its first 90 days.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Since</th>{firstSteps(fresh[0].a, undefined).map(step => <th key={step.key}>{step.name}</th>)}</tr></thead><tbody>{fresh.map(({ a, activity: c }) => <tr key={a.org_id}><td>{name(a)}</td><td>{day(a.created_at)}</td>{firstSteps(a, c).map(step => <td key={step.key} className={step.done ? "" : "muted"}>{step.done ? "Yes" : "Not yet"}</td>)}</tr>)}</tbody></table></div>)}
    {tab === "renewals" && (soon.length === 0 ? <p className="muted">No plan ends in the next 60 days.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Plan</th><th>Ends</th><th>Health</th></tr></thead><tbody>{soon.map(({ a, health }) => <tr key={a.org_id}><td>{name(a)}</td><td>{planText(planNames, a.plan, a.plan_status)}</td><td className={a.period_end * 1000 < Date.now() ? "reviews-bad" : ""}>{day(a.period_end)}</td><td><span className={`health-dot health-${health.level}`}>{health.score}</span></td></tr>)}</tbody></table></div>)}
  </section>;
}

const kindWords: Record<string, string> = { minutes: "Minutes", phone_cost: "Cost of calls and texts", texts: "Texts", ai: "AI uses" };
/** Usage and money by agency and month: who uses what, what it costs, failed payments, how revenue moves and who stays. */
const noAgency = "00000000-0000-0000-0000-000000000000"; // charges that name no call or number of ours
const noUsage = { agencies: [], usage: [], payments: [], past_due: [], moves: [], cohorts: [], months: [], currency: "USD", minute_micros: 0 };
export function Usage({ request, onAgency, openCosts }: { request: Api; onAgency: (org: string) => void; openCosts: () => void }) {
  const [answer, setData] = useState<any>(null);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<"months" | "usage" | "profit" | "payments" | "growth">("months");
  const [kind, setKind] = useState("minutes");
  useEffect(() => { request("GET", "/v1/admin/usage").then(setData, reason => setError(errorText(reason, "Usage could not be loaded."))); }, []);
  const data = answer?.connected ? answer : noUsage;
  const names = new Map<string, any>(data.agencies.map((a: any) => [a.org_id, a]));
  const nameOf = (org: string) => names.get(org)?.name || `Workspace ${org.slice(0, 8)}`;
  const link = (org: string) => <button type="button" className="staff-text-button" onClick={() => onAgency(org)}>{nameOf(org)}</button>;
  const months: string[] = data.months.slice(-6);
  const now = data.months[data.months.length - 1];
  // What the phone company charged (D435), in US cents; the rest is counted by billing.
  const charged = (org: string, month: string) => Math.round((data.phone_costs || []).filter((c: any) => c.org_id === org && c.month === month).reduce((sum: number, c: any) => sum + c.cost_micros, 0) / 1e4);
  const used = (org: string, month: string, what: string): number => what === "phone_cost" ? charged(org, month) : data.usage.filter((u: any) => u.org_id === org && u.month === month && u.kind === what).reduce((sum: number, u: any) => sum + u.amount, 0);
  const whose = (org: string) => (org === noAgency ? "Not tied to one agency" : nameOf(org));
  const priced = new Set((data.phone_costs || []).map((c: any) => c.month)); // before the first of these the cost is not known: it is not nothing
  const amount = (n: number, month: string) => (kind !== "phone_cost" ? n.toLocaleString() : priced.has(month) ? money(n, "USD") : "—");
  const orgs: string[] = [...new Set<string>([...data.usage.map((u: any) => u.org_id), ...data.payments.map((p: any) => p.org_id)])];
  const paid = (org: string, month: string) => data.payments.filter((p: any) => p.org_id === org && p.currency === data.currency && p.at.startsWith(month) && ["completed", "paid", "billed"].includes(p.status)).reduce((sum: number, p: any) => sum + p.amount_minor, 0);
  const digits = new Intl.NumberFormat(undefined, { style: "currency", currency: data.currency }).resolvedOptions().maximumFractionDigits ?? 2;
  const cost = (minutes: number) => Math.round(minutes * data.minute_micros / 1e6 * 10 ** digits);
  // What the AI really cost each agency (CRM-48), in US dollars as OpenRouter charges; taken off what is left only when the figures are in dollars too.
  const aiCost = (org: string, month: string) => Math.round((data.ai_costs || []).filter((c: any) => c.org_id === org && c.month === month).reduce((sum: number, c: any) => sum + c.cost_micros, 0) / 1e4);
  const aiOff = data.currency === "USD";
  // Calls and texts, as the phone company charged them (D435), when it is known for this month and the figures are in its dollars; else minutes at the owner's price.
  const phoneReal = aiOff && (data.phone_costs || []).some((c: any) => c.month === now);
  const callCost = (org: string) => (phoneReal ? charged(org, now) : cost(used(org, now, "minutes")));
  const numberCost = (org: string) => Math.round((data.phone_numbers || []).filter((n: any) => n.org_id === org && n.since <= now).reduce((sum: number, n: any) => sum + n.count, 0) * (data.number_micros || 0) / 1e6 * 10 ** digits);
  const usageRows = [...new Set<string>([...orgs, ...(kind === "phone_cost" ? (data.phone_costs || []).map((c: any) => c.org_id) : [])])].map(org => ({ org, rows: months.map(month => used(org, month, kind)) })).filter(row => row.rows.some(Boolean)).sort((x, y) => y.rows[y.rows.length - 1] - x.rows[x.rows.length - 1]);
  const profitRows = [...new Set<string>([...orgs, ...[data.ai_costs, data.phone_costs, data.phone_numbers].flatMap((list: any[]) => (list || []).map(row => row.org_id))])].map(org => { const minutes = used(org, now, "minutes"), income = paid(org, now), ai = aiCost(org, now), calls = callCost(org), numbers = numberCost(org); return { org, minutes, income, ai, calls, numbers, left: income - calls - numbers - (aiOff ? ai : 0) }; }).filter(row => row.minutes || row.income || row.ai || row.calls || row.numbers).sort((x, y) => x.left - y.left);
  const profitCells = (row: Omit<(typeof profitRows)[number], "org">) => <><td>{money(row.income, data.currency)}</td><td>{row.minutes.toLocaleString()}</td><td>{money(row.calls, data.currency)}</td><td>{money(row.numbers, data.currency)}</td>{data.ai_counted && <td>{money(row.ai, "USD")}</td>}<td className={row.left < 0 ? "reviews-bad" : ""}>{money(row.left, data.currency)}</td></>;
  const profitTotal = (key: "minutes" | "income" | "ai" | "calls" | "numbers" | "left") => profitRows.reduce((sum, row) => sum + row[key], 0);
  const failed = data.payments.filter((p: any) => !["completed", "paid", "billed", "refunded", "test"].includes(p.status));
  return <section className="admin-manage card" aria-label="Usage">
    <div><h2 className="sr-only">Usage and money</h2><p className="muted">By month (UTC).</p></div>
    <div className="settings-tabs" role="tablist" aria-label="Usage">{([["months", "Money by month"], ["usage", "Usage"], ["profit", "Profit by agency"], ["payments", `Payments${failed.length || data.past_due.length ? ` (${failed.length + data.past_due.length} to look at)` : ""}`], ["growth", "Growth"]] as const).map(([key, label]) => <button key={key} type="button" role="tab" aria-selected={tab === key} onClick={() => setTab(key)}>{label}</button>)}</div>
    {tab === "months" && <MoneyByMonth request={request} openCosts={openCosts} />}
    {tab !== "months" && !answer?.connected && (error ? <p className="notice bad" role="alert">{error}</p> : <p className="muted" role={answer ? undefined : "status"}>{answer ? "Billing is not connected, so there is no usage or payment to show." : "Loading…"}</p>)}
    {answer?.connected && <>
    {tab === "usage" && <><div className="access-history-tools"><label>What<select value={kind} onChange={event => setKind(event.target.value)}>{Object.entries(kindWords).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label><button type="button" className="button raised" onClick={() => downloadCsv("usage", [["Agency", "Month", "What", "Amount"], ...data.usage.map((u: any) => [nameOf(u.org_id), u.month, kindWords[u.kind] || u.kind, u.amount]), ...(data.phone_costs || []).map((c: any) => [whose(c.org_id), c.month, `${kindWords.phone_cost}, USD`, (c.cost_micros / 1e6).toFixed(2)])])}>Download CSV</button></div>
      {kind === "phone_cost" && !data.phone_counted ? <p className="muted">The phone service did not say what calls and texts cost. Try again in a moment.</p> : <><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th>{months.map(month => <th key={month}>{month}</th>)}<th>Change</th></tr></thead><tbody>
        {usageRows.length > 0 && <tr className="total-row"><td>Every agency</td>{months.map((month, index) => <td key={month}>{amount(usageRows.reduce((sum, row) => sum + row.rows[index], 0), month)}</td>)}<td /></tr>}
        {usageRows.map(({ org, rows }) => { const [before, last] = rows.slice(-2); const spike = last >= (kind === "phone_cost" ? 1000 : 100) && last > before * 2; return <tr key={org}><td>{org === noAgency ? whose(org) : link(org)}</td>{rows.map((n, index) => <td key={months[index]}>{amount(n, months[index])}</td>)}<td className={spike ? "reviews-bad" : ""}>{spike ? "More than doubled" : before ? `${Math.round((last - before) / before * 100)}%` : "—"}</td></tr>; })}
      </tbody></table></div><p className="muted">{kind === "phone_cost" ? "In US dollars, as the phone company charged them; the numbers' own monthly price is not in it. " : ""}This month is not over, so it is usually lower. "More than doubled" may be growth or fraud: look at it.</p></>}</>}
    {tab === "profit" && (data.minute_micros || phoneReal ? <><p className="muted">{now}, in {data.currency}: what each agency paid, less its phone numbers and {phoneReal ? "what the phone company charged for its calls and texts" : "call minutes at your price"}{data.ai_counted ? (aiOff ? " and what its AI really cost" : ". The AI's real cost is in US dollars and not taken off") : ""}. Storage and fees are not split by agency{data.ai_counted ? "" : ", and the AI is not counted: the CRM is not connected to the sign-in service"}.</p><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Paid</th><th>Minutes</th><th>{phoneReal ? "Calls and texts" : "Minutes cost"}</th><th>Numbers</th>{data.ai_counted && <th>AI (USD)</th>}<th>Left</th></tr></thead><tbody>
      {profitRows.length > 0 && <tr className="total-row"><td>Every agency</td>{profitCells({ minutes: profitTotal("minutes"), income: profitTotal("income"), ai: profitTotal("ai"), calls: profitTotal("calls"), numbers: profitTotal("numbers"), left: profitTotal("left") })}</tr>}
      {profitRows.map(row => <tr key={row.org}><td>{row.org === noAgency ? whose(row.org) : link(row.org)}</td>{profitCells(row)}</tr>)}
    </tbody></table></div></> : <p className="muted"><button type="button" className="staff-text-button" onClick={openCosts}>Enter what a call minute costs in {data.currency}</button> and this shows what each agency leaves you.</p>)}
    {tab === "payments" && <>
      {data.past_due.length > 0 && <><h3>Past due</h3><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Plan</th><th>State</th><th>Since</th></tr></thead><tbody>{data.past_due.map((row: any) => <tr key={row.org_id}><td>{link(row.org_id)}</td><td>{row.plan_key}</td><td className="reviews-bad">{row.status}</td><td>{new Date(row.period_end).toLocaleDateString()}</td></tr>)}</tbody></table></div></>}
      <h3>Every payment, last year</h3><button type="button" className="button raised" onClick={() => downloadCsv("payments", [["Agency", "Date", "Amount", "Currency", "State", "How"], ...data.payments.map((p: any) => [nameOf(p.org_id), p.at, p.amount_minor / 10 ** (new Intl.NumberFormat(undefined, { style: "currency", currency: p.currency }).resolvedOptions().maximumFractionDigits ?? 2), p.currency, p.status, p.provider])])}>Download CSV</button>
      <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Date</th><th>Amount</th><th>State</th><th>How</th></tr></thead><tbody>{data.payments.slice(0, 200).map((p: any, index: number) => <tr key={index}><td>{link(p.org_id)}</td><td>{p.at}</td><td>{money(p.amount_minor, p.currency)}</td><td className={failed.includes(p) ? "reviews-bad" : ""}>{p.status === "test" ? "Test, no money" : p.status}</td><td>{p.provider}</td></tr>)}</tbody></table></div>{data.payments.length > 200 && <p className="muted">The newest 200 of {data.payments.length}. The CSV has all of them.</p>}</>}
    {tab === "growth" && <><h3>How revenue moves ({data.currency})</h3><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Month</th><th>New</th><th>Grown</th><th>Came back</th><th>Shrunk</th><th>Lost</th><th>Total</th><th>Paying agencies</th></tr></thead><tbody>{[...data.moves].reverse().map((m: any) => <tr key={m.month}><td>{m.month}</td><td>{money(m.new_minor, data.currency)}</td><td>{money(m.grown_minor, data.currency)}</td><td>{money(m.returning_minor, data.currency)}</td><td>{money(m.shrunk_minor, data.currency)}</td><td>{money(m.lost_minor, data.currency)}</td><td>{money(m.total_minor, data.currency)}</td><td>{m.agencies}</td></tr>)}</tbody></table></div>
      <p className="muted">Counted from payments: an agency that pays by the year shows as lost in the months between.</p>
      <h3>Who stays, by month of the first payment</h3>{data.cohorts.length === 0 ? <p className="muted">No first payments in the last year.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>First paid</th><th>Agencies</th>{data.months.map((_: string, index: number) => <th key={index}>{index === 0 ? "Month 1" : index + 1}</th>)}</tr></thead><tbody>{data.cohorts.map((c: any) => <tr key={c.month}><td>{c.month}</td><td>{c.agencies}</td>{data.months.map((_: string, index: number) => <td key={index}>{index < c.paid.length ? `${Math.round(c.paid[index] / c.agencies * 100)}%` : ""}</td>)}</tr>)}</tbody></table></div>}</>}
    </>}
  </section>;
}

/** Keys, connected apps, shared devices, terms, and the things that should report in. */
export function Signals({ request, auth, onAgency, onPerson }: { request: Api; auth: Auth; onAgency: (org: string) => void; onPerson: (user: string) => void }) {
  const [data, setData] = useState<any>(null);
  const [keys, setKeys] = useState<any>(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [again, setAgain] = useState(0);
  const second = useSecondStep(auth, "This change needs a code entered just now.");
  useEffect(() => {
    request("GET", "/v1/admin/signals").then(setData, reason => setError(errorText(reason, "This could not be loaded.")));
    gatewayCall(auth, "GET", "/api/v1/platform/keys").then(setKeys, () => setKeys({ keys: [], hooks: [], error: true }));
  }, [again]);
  const act = (work: () => Promise<unknown>, done: string) => second.guard(async () => { setMessage(""); try { await work(); setMessage(done); setAgain(n => n + 1); } catch (reason) { if (needsSecondStep(reason)) throw reason; setMessage(errorText(reason, "That could not be done.")); } });
  if (error) return <p role="alert">{error}</p>;
  if (!data || !keys) return <Loading kind="table" />;
  const off = (item: any) => { const why = prompt("Why is it switched off? The owner reads this.", ""); if (why?.trim()) void act(() => gatewayCall(auth, "POST", `/api/v1/platform/agencies/${item.org_id}/${item.what}/${item.id}/off`, { why: why.trim() }), "Switched off."); };
  const iso = (value?: string | null) => (value ? new Date(value).toLocaleDateString([], { dateStyle: "medium" }) : "Never");
  return <section className="admin-manage card" aria-label="Signals">
    <div><h2 className="sr-only">Connections and checks</h2></div>
    {second.prompt}{message && <p className="notice" role="status">{message}</p>}
    <h3>What should report in</h3>
    {data.heartbeats.length === 0 ? <p className="muted">{data.heartbeats_on ? "Nothing has reported in yet." : "Off: set AUTH_HEARTBEAT_TOKEN on the sign-in service, then put it in Coolify's webhook notification so each backup reports in."}</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>What</th><th>Last</th><th>Result</th><th>Expected</th></tr></thead><tbody>{data.heartbeats.map((beat: any) => <tr key={beat.name}><td>{beat.name}</td><td className={beat.silent ? "reviews-bad" : ""}>{when(beat.at)}{beat.silent ? " · silent" : ""}</td><td className={beat.ok ? "" : "reviews-bad"}>{beat.ok ? "Worked" : "Failed"}<small className="admin-member-email">{beat.note}</small></td><td>every {beat.every_hours} h</td></tr>)}</tbody></table></div>}
    <h3>Settings that are missing</h3>
    <SettingsCheck request={request} />
    <h3>Agency keys</h3>
    {keys.error ? <p role="alert">The CRM cannot be reached.</p> : keys.keys.length === 0 ? <p className="muted">No agency has a key.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Key</th><th>May</th><th>Last used</th><th>Action</th></tr></thead><tbody>{keys.keys.map((key: any) => <tr key={key.id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(key.org_id)}>{key.agency || "Unnamed agency"}</button></td><td>{key.name}<small className="admin-member-email">{key.made_by} · {iso(key.created_at)}</small></td><td>{key.scopes.join(", ")}</td><td>{iso(key.last_used_at)}<small className="admin-member-email">{key.uses} uses</small></td><td><button type="button" className="staff-text-button" onClick={() => off(key)}>Switch off</button></td></tr>)}</tbody></table></div>}
    <h3>Messages to other tools (webhooks)</h3>
    {keys.hooks.length === 0 ? <p className="muted">None.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Goes to</th><th>On</th><th>Not delivered yet</th><th>Action</th></tr></thead><tbody>{keys.hooks.map((hook: any) => <tr key={hook.id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(hook.org_id)}>{hook.agency || "Unnamed agency"}</button></td><td>{hook.host}</td><td>{hook.events.join(", ")}</td><td className={hook.tried_and_waiting ? "reviews-bad" : ""}>{hook.tried_and_waiting}</td><td><button type="button" className="staff-text-button" onClick={() => off(hook)}>Switch off</button></td></tr>)}</tbody></table></div>}
    <h3>Connected apps (AI assistants)</h3>
    {data.apps.length === 0 ? <p className="muted">None.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>App</th><th>Person</th><th>May</th><th>Last used</th><th>Action</th></tr></thead><tbody>{data.apps.map((app: any) => <tr key={app.id}><td>{app.app}</td><td><button type="button" className="staff-text-button" onClick={() => onPerson(app.user_id)}>{app.name || app.email}</button></td><td>{app.scope}</td><td>{when(app.last_used_at)}</td><td><button type="button" className="staff-text-button" onClick={() => { if (confirm(`Disconnect ${app.app} from ${app.name || app.email}?`)) void act(() => request("DELETE", `/v1/admin/connections/${app.id}`), "Disconnected."); }}>Disconnect</button></td></tr>)}</tbody></table></div>}
    <h3>One device, several accounts (90 days)</h3>
    {data.devices.length === 0 ? <p className="muted">None.</p> : <ul className="goals-set">{data.devices.map((device: any, index: number) => <li key={index}><strong>{device.device || "A device"}</strong> <span className="muted">last used {when(device.last_seen_at)}: </span>{device.people.map((person: any) => <button key={person.user_id} type="button" className="staff-text-button" onClick={() => onPerson(person.user_id)}>{person.name || person.email} (joined {day(person.joined_at)})</button>)}</li>)}</ul>}
    <p className="muted">An office shares a computer innocently; someone taking one trial after another shares one too.</p>
    <h3>Terms accepted</h3>
    <ul className="goals-set">{data.terms.map((row: any) => <li key={row.version}><strong>{row.version || "Never accepted"}</strong> <span className="muted">{row.people} people{row.version === data.terms_current ? " · current" : ""}</span></li>)}</ul>
  </section>;
}

/** The staff access review: decide for everyone whose role can be taken away, and sign it. */
export function AccessReview({ request, auth }: { request: Api; auth: Auth }) {
  const [staff, setStaff] = useState<any[] | null>(null);
  const [reviews, setReviews] = useState<any[]>([]);
  const [choice, setChoice] = useState<Record<string, { keep?: boolean; note: string }>>({});
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [again, setAgain] = useState(0);
  const second = useSecondStep(auth, "Signing the review needs a code entered just now.");
  useEffect(() => {
    request("GET", "/v1/admin/staff").then(result => setStaff((result.staff || []).filter((person: any) => person.user_id && !["owner", "cofounder"].includes(person.role))), reason => { setStaff([]); setMessage(errorText(reason, "The staff could not be loaded.")); });
    request("GET", "/v1/admin/access-reviews").then(result => setReviews(result.reviews || []), () => setReviews([]));
  }, [again]);
  if (!staff) return <Loading />;
  const last = reviews[0];
  const due = !last || Date.now() / 1000 - last.at > 90 * 86400;
  const ready = staff.every(person => choice[person.user_id]?.keep !== undefined);
  const sign = (event: FormEvent) => {
    event.preventDefault();
    const leaving = staff.filter(person => choice[person.user_id].keep === false);
    if (leaving.length && !confirm(`${leaving.map(person => person.name || person.email).join(", ")} will lose their staff role now. Sign the review?`)) return;
    void second.guard(async () => {
      setBusy(true); setMessage("");
      try { const result = await request("POST", "/v1/admin/access-reviews", { decisions: staff.map(person => ({ user_id: person.user_id, keep: choice[person.user_id].keep, note: choice[person.user_id].note })) }); setMessage(`Signed: ${result.people} people looked at, ${result.removed} removed.${result.failed?.length ? ` Not removed, try again in the staff directory: ${result.failed.join(", ")}.` : ""}`); setChoice({}); setAgain(n => n + 1); }
      catch (reason) { if (needsSecondStep(reason)) { setBusy(false); throw reason; } setMessage(errorText(reason, "The review could not be signed.")); }
      setBusy(false);
    });
  };
  return <section className="admin-manage card" aria-label="Access review">
    <div><h2>Staff access review</h2><p className="muted">Every three months. {last ? `Last signed ${day(last.at)} by ${last.by}.` : "Never signed."}{due ? " It is due." : ""}</p></div>
    {second.prompt}{message && <p className="notice" role="status">{message}</p>}
    {staff.length === 0 ? <p className="muted">Nobody has a role that can be taken away.</p> : <form className="staff-form" onSubmit={sign}><div className="admin-table-wrap"><table className="admin-table access-review-table"><thead><tr><th>Person</th><th>Role</th><th>Last active</th><th>Decision</th><th>Why</th></tr></thead><tbody>
      {staff.map(person => { const mine = choice[person.user_id] || { note: "" }; return <tr key={person.user_id}><td>{person.name || person.email}</td><td>{platformRoleName(person.role)}</td><td>{day(person.last_active_at)}</td><td><select aria-label={`Decision for ${person.name || person.email}`} value={mine.keep === undefined ? "" : mine.keep ? "keep" : "remove"} onChange={event => setChoice({ ...choice, [person.user_id]: { ...mine, keep: event.target.value === "" ? undefined : event.target.value === "keep" } })}><option value="">Decide</option><option value="keep">Keep</option><option value="remove">Remove</option></select></td><td><input aria-label={`Why, for ${person.name || person.email}`} placeholder={mine.keep === false ? "e.g. Left the company" : "e.g. Still answers support"} maxLength={500} value={mine.note} onChange={event => setChoice({ ...choice, [person.user_id]: { ...mine, note: event.target.value } })} /></td></tr>; })}
    </tbody></table></div><div className="access-review-end"><button className="button primary" disabled={busy || !ready}>{busy ? "Signing…" : "Sign the review"}</button><span className="muted" role="status">{staff.filter(person => choice[person.user_id]?.keep !== undefined).length} of {staff.length} decided</span><button type="button" className="staff-text-button" onClick={() => setChoice(Object.fromEntries(staff.map(person => [person.user_id, { ...choice[person.user_id], note: choice[person.user_id]?.note ?? "", keep: choice[person.user_id]?.keep ?? true }])))}>Keep everyone undecided</button></div></form>}
    {reviews.length > 0 && <details><summary>Past reviews ({reviews.length})</summary><ul className="goals-set">{reviews.map(review => <li key={review.id}><strong>{day(review.at)}</strong> <span className="muted">by {review.by}: {review.decisions.map((d: any) => `${d.name || d.email} (${platformRoleName(d.role)}) ${d.keep ? "kept" : d.failure ? `not removed (${d.failure})` : "removed"}${d.note ? `, ${d.note}` : ""}`).join("; ")}</span></li>)}</ul></details>}
  </section>;
}
