import { PutIn } from "./DashboardBars.tsx";
import { useEffect, useMemo, useState, type FormEvent } from "react";
import { workspaceRoleName } from "./roles.ts";
import { CurrencySelect } from "./CurrencySelect.tsx";
import { convertMinor, formatMinor, type Rates } from "./currency.ts";
import { useMainCurrency } from "./MainCurrency.tsx";
import type { Auth } from "@callerwhale/auth-client";
import { SecondStep, needsSecondStep, useSecondStep } from "./SecondStep.tsx";

/** The dashboard's authed request to the auth service (it adds the token and turns refusals into messages). */
export type Api = (method: string, path: string, body?: object) => Promise<any>;

export const moneyDigits = (currency: string) => new Intl.NumberFormat(undefined, { style: "currency", currency }).resolvedOptions().maximumFractionDigits ?? 2;
export const money = (minor: number, currency: string) => new Intl.NumberFormat(undefined, { style: "currency", currency, maximumFractionDigits: moneyDigits(currency) }).format(minor / 10 ** moneyDigits(currency));
const when = (seconds: number) => seconds ? new Date(seconds * 1000).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" }) : "Never";
const pct = (part: number, whole: number) => whole ? `${Math.round(part / whole * 100)}%` : "0%";
const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

export function useLoad<T>(request: Api, path: string, again = 0) {
  const [state, setState] = useState<{ data: T | null; error: string; loading: boolean }>({ data: null, error: "", loading: true });
  useEffect(() => {
    let live = true;
    setState(current => ({ ...current, loading: true, error: "" }));
    request("GET", path).then(
      data => live && setState({ data, error: "", loading: false }),
      error => live && setState({ data: null, error: error instanceof Error ? error.message : "Could not load this.", loading: false }),
    );
    return () => { live = false; };
  }, [path, again]);
  return state;
}

/** Bars drawn as plain SVG: no chart library, readable by a screen reader through the title and the list below. */
function Bars({ title, data, format }: { title: string; data: { label: string; value: number }[]; format: (value: number) => string }) {
  const top = Math.max(1, ...data.map(point => point.value));
  const width = 100 / Math.max(1, data.length);
  return <figure className="owner-chart">
    <svg viewBox="0 0 100 40" preserveAspectRatio="none" role="img" aria-label={title}>
      {data.map((point, index) => {
        const height = point.value / top * 36;
        return <rect key={point.label} x={index * width + width * 0.12} y={38 - height} width={width * 0.76} height={Math.max(height, point.value ? 0.6 : 0)} rx="0.6"><title>{`${point.label}: ${format(point.value)}`}</title></rect>;
      })}
    </svg>
    <figcaption><span>{data[0]?.label}</span><span>{data[data.length - 1]?.label}</span></figcaption>
  </figure>;
}

type Plan = { plan: string; name: string; workspaces: number; paying: number; trialing: number; mrr_minor: number; currency: string };
type Overview = {
  people: { accounts: number; staff: number; members: number; new_7_days: number; new_30_days: number; email_verified: number; two_step: number; active_7_days: number; active_30_days: number; signups_by_day: { day: string; count: number }[] };
  plans: Plan[]; most_requested_plan?: Plan; billing_connected: boolean; memberships_kept_here?: boolean;
  usage: { connected: boolean; minutes_this_month: number; credits_this_month: number; top: { kind: string; label: string; total: number }[] };
  finance?: { currency: string; mrr_minor: number; revenue_this_month_minor: number; revenue_last_month_minor: number; revenue_12_months_minor: number; monthly_costs_minor: number; one_off_costs_minor: number; profit_month_minor: number; roi_percent: number | null; revenue_by_month: { month: string; amount_minor: number }[]; costs_by_category: Record<string, number>; other_currency_costs: number; converted_entries: number; fx_as_of?: string; requested_currency?: string;
    variable_costs: { voip_minor: number; storage_minor: number; fees_minor: number; total_minor: number }; gross_profit_month_minor: number; gross_margin_percent: number | null;
    variable_costs_estimate_month_minor: number; total_monthly_costs_minor: number; other_income_month_minor?: number; rates_entered: number;
    quota: { near_limit: { workspace: string; plan: string; used: number; allowed: number; percent: number }[]; over_allowance_minutes: number; over_allowance_cost_minor: number; workspaces_over_allowance: number } };
};

const categoryNames: Record<string, string> = { hosting: "Hosting", tools: "Tools", marketing: "Marketing", staff_pay: "Staff pay", other: "Other" };

export function PlatformOverview({ request, openCosts, waiting = 0, openReviews }: { request: Api; openCosts?: () => void; waiting?: number; openReviews?: () => void }) {
  const { data, error, loading } = useLoad<Overview>(request, "/v1/admin/overview");
  if (loading && !data) return <p role="status" className="muted">Loading the overview…</p>;
  if (error || !data) return <div className="admin-feedback card" role="alert"><h2>The overview is unavailable</h2><p>{error || "Try again in a moment."}</p></div>;
  const { people, plans, usage, finance } = data;
  const best = data.most_requested_plan;
  const near = finance?.quota.near_limit || [];
  const noCosts = finance?.total_monthly_costs_minor === 0;
  const costs = finance ? Object.entries(finance.costs_by_category).sort((a, b) => b[1] - a[1]) : [];
  return <div className="owner-overview">
    {(waiting > 0 || near.length > 0 || (noCosts && openCosts)) && <PutIn place="overview-todo"><section className="owner-todo" aria-label="Needs you">
      {waiting > 0 && <button type="button" onClick={openReviews}><strong>{waiting}</strong> waiting for a decision</button>}
      {near.length > 0 && <a href="#owner-quota-title" onClick={event => { event.preventDefault(); document.getElementById("owner-quota-title")?.scrollIntoView({ block: "center" }); }}><strong>{near.length}</strong> close to their minutes</a>}
      {noCosts && openCosts && <button type="button" onClick={openCosts}>Enter your costs to see profit</button>}
    </section></PutIn>}
    <div className="admin-metrics" role="group" aria-label="People">
      <div><span>Members</span><strong>{people.members}</strong><small>{people.new_7_days} new this week</small></div>
      <div><span>Active in 30 days</span><strong>{people.active_30_days}</strong><small>{pct(people.active_30_days, people.members)} of members</small></div>
      <div><span>Two-step on</span><strong>{pct(people.two_step, people.members)}</strong><small>{people.two_step} members</small></div>
      <div><span>Email confirmed</span><strong>{pct(people.email_verified, people.members)}</strong><small>{people.email_verified} members</small></div>
    </div>
    {finance && <div className="admin-metrics" role="group" aria-label="Money">
      <div><span>Monthly recurring revenue</span><strong>{money(finance.mrr_minor, finance.currency)}</strong><small>From paying workspaces</small></div>
      <div><span>Revenue this month</span><strong>{money(finance.revenue_this_month_minor, finance.currency)}</strong><small>Last month {money(finance.revenue_last_month_minor, finance.currency)}</small></div>
      <div><span>Monthly profit</span><strong className={finance.profit_month_minor < 0 ? "owner-negative" : undefined}>{money(finance.profit_month_minor, finance.currency)}</strong><small>{finance.other_income_month_minor ? `With ${money(finance.other_income_month_minor, finance.currency)} other income, ` : ""}{noCosts ? (finance.other_income_month_minor ? "no costs entered yet" : "No costs entered yet") : `${finance.other_income_month_minor ? "after" : "After"} ${money(finance.total_monthly_costs_minor, finance.currency)} costs`}</small></div>
      <div><span>Return on costs</span><strong className={finance.roi_percent !== null && finance.roi_percent < 0 ? "owner-negative" : undefined}>{finance.roi_percent === null ? "—" : `${Math.round(finance.roi_percent)}%`}</strong><small>{finance.roi_percent === null ? "Enter your costs to see it" : "Profit divided by costs"}</small></div>
    </div>}
    <section className="admin-overview-panels" aria-label="Trends">
      {finance && <div className="card"><h2>Revenue by month</h2><p className="muted">{money(finance.revenue_12_months_minor, finance.currency)} in the last 12 months</p>{finance.revenue_by_month.length ? <Bars title="Revenue per month" data={finance.revenue_by_month.map(row => ({ label: row.month, value: row.amount_minor }))} format={value => money(value, finance.currency)} /> : <p className="muted">No payments yet.</p>}</div>}
      <div className="card"><h2>New members</h2><p className="muted">{people.new_30_days} in the last 30 days</p><Bars title="New members per day" data={people.signups_by_day.map(day => ({ label: day.day, value: day.count }))} format={value => plural(value, "member")} /></div>
    </section>
    <section className="card owner-plans" aria-labelledby="owner-plans-title">
      <div className="admin-section-heading"><div><h2 id="owner-plans-title">Plans</h2>{!best && <p className="muted">Nobody has picked a plan yet.</p>}</div></div>
      {!data.billing_connected && <p className="notice" role="note">{data.memberships_kept_here ? "No payment provider is connected yet. Plans you give in Members work already; payments and call usage show here once it is." : "Billing did not answer, so plans, revenue and usage are empty for now."}</p>}
      {plans.length > 0 && <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Plan</th><th scope="col">Workspaces</th><th scope="col">Paying</th><th scope="col">On trial</th><th scope="col">Monthly revenue</th></tr></thead><tbody>{plans.map(plan => <tr key={plan.plan}><td data-label="Plan"><strong>{plan.name}</strong></td><td data-label="Workspaces">{plan.workspaces}</td><td data-label="Paying">{plan.paying}</td><td data-label="On trial">{plan.trialing}</td><td data-label="Monthly revenue">{money(plan.mrr_minor, plan.currency)}</td></tr>)}</tbody></table></div>}
    </section>
    <section className="admin-overview-panels" aria-label="Costs and usage">
      {finance && (near.length > 0 || finance.quota.over_allowance_minutes > 0) && <div className="card"><h2 id="owner-quota-title">Close to their minutes</h2>
        {finance.quota.over_allowance_minutes > 0 && <p className="muted">{finance.quota.over_allowance_minutes.toLocaleString()} minutes used past the plans{finance.quota.over_allowance_cost_minor > 0 ? `, about ${money(finance.quota.over_allowance_cost_minor, finance.currency)}` : ""}. Buy these for customers.</p>}
        {near.length > 0 && <ul className="owner-list">{near.map(row => <li key={row.workspace}><span>Workspace {row.workspace}<small>{row.plan} plan</small></span><strong>{row.used.toLocaleString()} of {row.allowed.toLocaleString()}<small>{Math.round(row.percent)}%</small></strong></li>)}</ul>}</div>}
      {finance && <div className="card"><h2>Customer costs this month</h2>
        {finance.rates_entered === 0 ? <p className="muted">Enter your price per call minute, storage and the payment fee to see them. {openCosts && <button type="button" className="staff-text-button" onClick={openCosts}>Enter rates</button>}</p> : <ul className="owner-list">
          <li><span>Call minutes</span><strong>{money(finance.variable_costs.voip_minor, finance.currency)}</strong></li>
          <li><span>Storage and data</span><strong>{money(finance.variable_costs.storage_minor, finance.currency)}</strong></li>
          <li><span>Payment fees</span><strong>{money(finance.variable_costs.fees_minor, finance.currency)}</strong></li>
          <li><span>Left after these{finance.gross_margin_percent !== null && <small>{Math.round(finance.gross_margin_percent)}% of every payment</small>}</span><strong className={finance.gross_profit_month_minor < 0 ? "owner-negative" : undefined}>{money(finance.gross_profit_month_minor, finance.currency)}</strong></li>
        </ul>}</div>}
      {finance && costs.length > 0 && <div className="card"><h2>Running costs each month</h2><ul className="owner-list">{costs.map(([category, amount]) => <li key={category}><span>{categoryNames[category] || category}</span><strong>{money(amount, finance.currency)}</strong></li>)}</ul></div>}
      <div className="card"><h2>Usage this month</h2><p className="muted">{usage.minutes_this_month.toLocaleString()} call minutes · {usage.credits_this_month.toLocaleString()} credits</p>{usage.top.length > 0 && <ul className="owner-list">{usage.top.slice(0, 5).map((row, index) => <li key={`${row.kind}-${row.label}-${index}`}><span>{row.label}</span><strong>{row.total.toLocaleString()}<small>{row.kind === "minutes" ? "minutes" : "credits"}</small></strong></li>)}</ul>}</div>
    </section>
    {finance?.requested_currency && <p className="fine" role="note">No exchange rate for {finance.requested_currency} right now, so figures are in {finance.currency}. They switch back by themselves.</p>}
    {finance && finance.converted_entries > 0 && <p className="fine" role="note">{plural(finance.converted_entries, "cost or rate", "costs or rates")} converted to {finance.currency} at the rate of {finance.fx_as_of}.</p>}
    {finance && finance.other_currency_costs > 0 && <p className="notice" role="note">{plural(finance.other_currency_costs, "cost or rate", "costs or rates")} in another currency could not be converted and {finance.other_currency_costs === 1 ? "is" : "are"} not counted.</p>}
  </div>;
}

type Member = { id: string; name: string; email: string; joined_at: number; last_active: number; email_verified: boolean; two_step: boolean; disabled: boolean; workspaces: number; roles: string[] };

export function MembersTable({ request, canGive = false, auth, find = "", onOpen }: { request: Api; canGive?: boolean; auth?: Auth; find?: string; onOpen?: (user: string) => void }) {
  const [reload, setReload] = useState(0);
  const [giving, setGiving] = useState<Member | null>(null);
  const [given, setGiven] = useState("");
  const { data, error, loading } = useLoad<{ members: Member[]; total: number; shown: number }>(request, "/v1/admin/members", reload);
  const [query, setQuery] = useState(find);
  useEffect(() => { if (find) setQuery(find); }, [find]);
  const [filter, setFilter] = useState("all");
  const rows = useMemo(() => (data?.members || []).filter(member => {
    if (!`${member.name} ${member.email}`.toLowerCase().includes(query.trim().toLowerCase())) return false;
    if (filter === "no_two_step") return !member.two_step;
    if (filter === "unconfirmed") return !member.email_verified;
    if (filter === "no_workspace") return member.workspaces === 0;
    if (filter === "inactive") return member.last_active < Date.now() / 1000 - 30 * 86400;
    return true;
  }), [data, query, filter]);
  if (loading && !data) return <p role="status" className="muted">Loading members…</p>;
  if (error || !data) return <div className="admin-feedback card" role="alert"><h2>Members are unavailable</h2><p>{error || "Try again in a moment."}</p></div>;
  return <section className="admin-team card" aria-labelledby="members-title">
    <div className="admin-section-heading"><div><h2 id="members-title" className="sr-only">Members</h2><p className="muted">Everyone with an account who is not staff.{data.total > data.shown ? ` Showing the newest ${data.shown} of ${data.total}.` : ""}</p></div><span className="admin-count">{query || filter !== "all" ? `${rows.length} of ${data.members.length}` : data.total} {data.total === 1 ? "member" : "members"}</span></div>
    <div className="admin-toolbar"><label>Search members<input type="search" placeholder="Name or email" value={query} onChange={event => setQuery(event.target.value)} /></label><label>Show<select value={filter} onChange={event => setFilter(event.target.value)}><option value="all">Everyone</option><option value="no_two_step">Without two-step</option><option value="unconfirmed">Email not confirmed</option><option value="no_workspace">Not in a workspace</option><option value="inactive">Not seen in 30 days</option></select></label></div>
    {data.members.length === 0 ? <div className="admin-empty"><h3>No members yet</h3><p>People who sign up will appear here.</p></div> : rows.length === 0 ? <div className="admin-empty"><h3>No matches</h3><p>Try a different name, email, or filter.</p><button type="button" className="button raised" onClick={() => { setQuery(""); setFilter("all"); }}>Clear filters</button></div> :
      <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Member</th><th scope="col">Workspaces</th><th scope="col">Security</th><th scope="col">Joined</th><th scope="col">Last seen</th>{canGive && <th scope="col"><span className="sr-only">Action</span></th>}</tr></thead><tbody>{rows.map(member => <tr key={member.id}>
        <td data-label="Member"><span className="admin-person"><span className="admin-person-avatar" aria-hidden="true">{(member.name || member.email || "?").charAt(0).toUpperCase()}</span><span><strong>{onOpen ? <button type="button" className="staff-text-button" onClick={() => onOpen(member.id)}>{member.name || member.email}</button> : member.name || member.email}</strong><small>{member.email}</small></span></span></td>
        <td data-label="Workspaces">{member.workspaces ? <>{plural(member.workspaces, "workspace")}<small className="owner-sub">{[...new Set(member.roles.map(role => workspaceRoleName(role)))].join(", ")}</small></> : <span className="muted">None</span>}</td>
        <td data-label="Security"><span className={`owner-badge ${member.two_step ? "good" : ""}`}>{member.two_step ? "Two-step on" : "No two-step"}</span> {!member.email_verified && <span className="owner-badge warn">Email not confirmed</span>} {member.disabled && <span className="owner-badge bad">Disabled</span>}</td>
        <td data-label="Joined">{when(member.joined_at)}</td><td data-label="Last seen">{when(member.last_active)}</td>{canGive && <td data-label="Action"><button type="button" className="staff-text-button" onClick={() => { setGiven(""); setGiving(member); }}>Give membership</button></td>}</tr>)}</tbody></table></div>}
    {given && <p className="notice" role="status">{given}</p>}
    {giving && auth && <GiveMembership request={request} auth={auth} member={giving} onClose={() => setGiving(null)} onGiven={text => { setGiving(null); setGiven(text); setReload(count => count + 1); }} />}
  </section>;
}

const incomeNames: Record<string, string> = { services: "Services", sales: "Sales", partner: "Partners", other: "Other" };
type Cost = { id: string; direction?: string; label: string; category: string; amount_minor: number; currency: string; interval: string; day?: string; note: string; created_at: number };
type MonthMoney = { month: string; customers_minor: number; other_income_minor: number; customer_costs_minor: number; running_costs_minor: number; left_minor: number; debt_paid_minor?: number; debt_received_minor?: number };
export type Money = { currency: string; months: MonthMoney[]; billing_set: boolean; customers_counted: boolean; minutes_counted: boolean; ai_counted: boolean; other_currency_costs: number };
export const dayText = (day: string, style: Intl.DateTimeFormatOptions) => new Date(`${day}T00:00:00Z`).toLocaleDateString(undefined, { ...style, timeZone: "UTC" });

/** What is not in the figures, said once under them. */
function MoneyNotes({ data }: { data: Money }) {
  const missing = [
    !data.customers_counted && (data.billing_set ? "what customers paid (billing did not answer)" : "what customers paid (no payment provider is connected yet)"),
    data.customers_counted && !data.minutes_counted && "call minutes (enter their price under Costs per customer)",
    !data.ai_counted && "the AI's cost (the CRM did not answer)",
    data.other_currency_costs > 0 && `${plural(data.other_currency_costs, "entry", "entries")} in a currency with no exchange rate today`,
  ].filter(Boolean);
  return missing.length ? <p className="fine" role="note">Not counted: {missing.join("; ")}.</p> : null;
}

/** This month in four figures: what came in, what went out, what is left. The same on "Costs and income" and "Usage and money". */
function MoneyNow({ data }: { data: Money }) {
  const now = data.months[data.months.length - 1];
  const show = (minor: number) => money(minor, data.currency);
  return <div className="admin-metrics" role="group" aria-label="This month">
    <div><span>Money in this month</span><strong>{show(now.customers_minor + now.other_income_minor)}</strong><small>{show(now.customers_minor)} customers, {show(now.other_income_minor)} other income</small></div>
    <div><span>Customer costs</span><strong>{show(now.customer_costs_minor)}</strong><small>Minutes, storage, fees and AI</small></div>
    <div><span>Running costs</span><strong>{show(now.running_costs_minor)}</strong><small>Costs you entered</small></div>
    <div><span>Left this month</span><strong className={now.left_minor < 0 ? "owner-negative" : undefined}>{show(now.left_minor)}</strong><small>Money in, less both costs</small></div>
  </div>;
}

/** The money tab of "Usage and money": every month's income and costs side by side. It works before a payment provider is connected. */
export function MoneyByMonth({ request, openCosts }: { request: Api; openCosts: () => void }) {
  const { data, error } = useLoad<{ money?: Money }>(request, "/v1/admin/costs");
  if (error) return <p className="notice bad" role="alert">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  if (!data.money) return <p className="muted">The figures are being updated. Try again in a few minutes.</p>;
  const { months, currency } = data.money;
  const show = (minor: number) => money(minor, currency);
  const debts = months.some(row => row.debt_paid_minor || row.debt_received_minor);
  const debtText = (row: MonthMoney) => [row.debt_paid_minor ? `${show(row.debt_paid_minor)} paid` : "", row.debt_received_minor ? `${show(row.debt_received_minor)} received` : ""].filter(Boolean).join(", ") || "—";
  return <>
    <MoneyNow data={data.money} />
    <div className="admin-section-heading"><h3>Every month</h3><button type="button" className="button raised" onClick={openCosts}>Add a cost or income</button></div>
    <div className="admin-table-wrap"><table className="admin-table money-months"><thead><tr><th scope="col">Month</th><th scope="col">Customers paid</th><th scope="col">Other income</th><th scope="col">Customer costs</th><th scope="col">Running costs</th><th scope="col">Left</th>{debts && <th scope="col">Debt payments</th>}</tr></thead><tbody>{[...months].reverse().map(row => <tr key={row.month}>
      <td data-label="Month"><strong>{dayText(`${row.month}-01`, { month: "short", year: "numeric" })}</strong></td><td data-label="Customers paid">{show(row.customers_minor)}</td><td data-label="Other income">{show(row.other_income_minor)}</td><td data-label="Customer costs">{show(row.customer_costs_minor)}</td><td data-label="Running costs">{show(row.running_costs_minor)}</td><td data-label="Left" className={row.left_minor < 0 ? "reviews-bad" : ""}><strong>{show(row.left_minor)}</strong></td>{debts && <td data-label="Debt payments">{debtText(row)}</td>}</tr>)}</tbody></table></div>
    <p className="muted">Something paid by the year is spread over its months. Customer costs use today's rates.{debts && " Debt payments are shown on their own and do not change what is left: borrowing is not income and lending is not a cost."}</p>
    <MoneyNotes data={data.money} />
  </>;
}

export function CostsManager({ request, auth, saved, openUsage }: { request: Api; auth: Auth; saved?: string; openUsage: () => void }) {
  const main = useMainCurrency(() => request("GET", "/v1/fx"), saved);
  const [again, setAgain] = useState(0);
  const { data, error, loading } = useLoad<{ costs: Cost[]; money?: Money }>(request, "/v1/admin/costs", again);
  const [label, setLabel] = useState("");
  const [direction, setDirection] = useState<"cost" | "income">("cost");
  const [category, setCategory] = useState("hosting");
  const [day, setDay] = useState(() => new Date().toISOString().slice(0, 10));
  const [amount, setAmount] = useState("");
  const [currency, setCurrency] = useState("USD");
  const [interval, setInterval] = useState("monthly");
  const [note, setNote] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const second = useSecondStep(auth, "Changing your costs and income needs a code entered just now.");
  const add = (event: FormEvent) => {
    event.preventDefault();
    const digits = moneyDigits(currency.toUpperCase().length === 3 ? currency.toUpperCase() : "USD");
    const minor = Math.round(Number(amount) * 10 ** digits);
    if (!Number.isFinite(minor) || minor <= 0) { setMessage("Enter an amount above zero."); return Promise.resolve(); }
    return second.guard(async () => {
      setBusy(true); setMessage("");
      try {
        await request("POST", "/v1/admin/costs", { ...(direction === "income" ? { direction } : {}), label, category, amount_minor: minor, currency: currency.toUpperCase(), interval, note, day });
        setLabel(""); setAmount(""); setNote(""); setAgain(count => count + 1);
      } catch (problem) {
        if (needsSecondStep(problem)) { setBusy(false); throw problem; }
        setMessage(problem instanceof Error ? problem.message : "Could not save that.");
      }
      setBusy(false);
    });
  };
  const remove = (id: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await request("DELETE", `/v1/admin/costs/${id}`); setAgain(count => count + 1); }
    catch (problem) {
      if (needsSecondStep(problem)) { setBusy(false); throw problem; }
      setMessage(problem instanceof Error ? problem.message : "Could not remove that.");
    }
    setBusy(false);
  });
  const costs = data?.costs || [];
  const income = direction === "income";
  const pick = (next: "cost" | "income") => { setDirection(next); setCategory(next === "income" ? "services" : "hosting"); setInterval(next === "income" ? "once" : "monthly"); };
  return <div className="owner-costs">
    {data?.money && <><MoneyNow data={data.money} /><MoneyNotes data={data.money} /></>}
    <section className="admin-manage card" aria-labelledby="costs-title">
      <div className="admin-section-heading"><div><h2 id="costs-title">Add a cost or income</h2><p className="muted">Customers' payments are counted by themselves: don't add them here.</p></div><button type="button" className="button raised" onClick={openUsage}>See every month</button></div>
      <div className="settings-tabs" role="group" aria-label="Cost or income">{([["cost", "Cost"], ["income", "Income"]] as const).map(([key, name]) => <button key={key} type="button" aria-pressed={direction === key} className={direction === key ? "is-current" : ""} onClick={() => pick(key)}>{name}</button>)}</div>
      {second.prompt}<form className="staff-form" onSubmit={add}>
        <div className="staff-fields">
          <label>Name<input required maxLength={80} value={label} onChange={event => setLabel(event.target.value)} placeholder={income ? "Setup work, sponsor…" : "Server, ads, designer…"} /></label>
          <label>Type<select value={category} onChange={event => setCategory(event.target.value)}>{Object.entries(income ? incomeNames : categoryNames).map(([key, name]) => <option key={key} value={key}>{name}</option>)}</select></label>
          <label>Amount<input required inputMode="decimal" value={amount} onChange={event => setAmount(event.target.value.replace(/[^0-9.]/g, ""))} placeholder="0.00" /></label>
          <CurrencySelect label="Currency" value={currency} onChange={setCurrency} required />
          <label>{income ? "Received" : "Paid"}<select value={interval} onChange={event => setInterval(event.target.value)}><option value="monthly">Every month</option><option value="yearly">Every year</option><option value="once">Once</option></select></label>
          <label>{interval === "once" ? "On" : "Starting"}<input type="date" required value={day} onChange={event => setDay(event.target.value)} /></label>
          <label>Note (optional)<input maxLength={200} value={note} onChange={event => setNote(event.target.value)} /></label>
          <button className="button primary" disabled={busy}>{busy ? "Saving…" : income ? "Add income" : "Add cost"}</button>
        </div>
        {message && <p className="notice bad" role="alert">{message}</p>}
      </form>
    </section>
    <RatesManager request={request} auth={auth} main={main} changed={() => setAgain(count => count + 1)} />
    <section className="admin-team card" aria-labelledby="costs-list-title">
      {main.ratesUnavailable && <p className="notice" role="note">Exchange rates are not available right now, so each amount shows in the currency it was entered in, and the overview in the currency it was taken in, until they are.</p>}
      <div className="admin-section-heading"><div><h2 id="costs-list-title">Costs and income entered</h2></div></div>
      {loading && !data ? <p role="status" className="muted">Loading…</p> : error ? <p className="notice bad" role="alert">{error}</p> : costs.length === 0 ? <div className="admin-empty"><h3>Nothing yet</h3><p>Add what you pay for and what you earn besides customers' payments.</p></div> :
        <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Name</th><th scope="col">What</th><th scope="col">Type</th><th scope="col">Amount</th><th scope="col">When</th><th scope="col"><span className="sr-only">Action</span></th></tr></thead><tbody>{costs.map(cost => <tr key={cost.id}>
          <td data-label="Name"><strong>{cost.label}</strong>{cost.note && <small className="owner-sub">{cost.note}</small>}</td><td data-label="What">{cost.direction === "income" ? "Income" : "Cost"}</td><td data-label="Type">{(cost.direction === "income" ? incomeNames : categoryNames)[cost.category] || cost.category}</td><td data-label="Amount">{money(cost.amount_minor, cost.currency)}{inMain(cost.amount_minor, cost.currency, main)}</td><td data-label="When">{cost.interval === "monthly" ? "Every month" : cost.interval === "yearly" ? "Every year" : "Once"}<small className="owner-sub">{cost.interval === "once" ? "" : "from "}{dayText(cost.day || new Date(cost.created_at * 1000).toISOString().slice(0, 10), { day: "numeric", month: "short", year: "numeric" })}</small></td>
          <td data-label="Action"><button type="button" className="staff-text-button" disabled={busy} onClick={() => void remove(cost.id)}>Remove</button></td></tr>)}</tbody></table></div>}
    </section>
  </div>;
}

type Rate = { id: string; label: string; kind: string; rate_micros: number; quantity: number; percent_bp: number; fixed_micros: number; currency: string; note: string };
const kindNames: Record<string, string> = { minute: "Per call minute", gb: "Per GB of storage or data", payment_fee: "Payment provider fee" };
const toMicros = (text: string) => Math.round(Number(text) * 1_000_000);
const fromMicros = (micros: number, currency: string) => new Intl.NumberFormat(undefined, { style: "currency", currency, minimumFractionDigits: 2, maximumFractionDigits: 6 }).format(micros / 1_000_000);

/** The costs that follow customers: what the provider charges per call minute and per GB, and the payment provider's cut of each payment. */
function RatesManager({ request, auth, main, changed }: { changed: () => void; request: Api; auth: Auth; main: { currency: string; rates: Rates | null } }) {
  const [again, setAgain] = useState(0);
  const { data, error, loading } = useLoad<{ rates: Rate[] }>(request, "/v1/admin/rates", again);
  const [kind, setKind] = useState("minute");
  const [label, setLabel] = useState("");
  const [price, setPrice] = useState("");
  const [quantity, setQuantity] = useState("");
  const [percent, setPercent] = useState("");
  const [fixed, setFixed] = useState("");
  const [currency, setCurrency] = useState("USD");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const second = useSecondStep(auth, "Changing your rates needs a code entered just now.");
  const add = (event: FormEvent) => {
    event.preventDefault();
    return second.guard(async () => {
    setBusy(true); setMessage("");
    try {
      await request("POST", "/v1/admin/rates", {
        label, kind, currency: currency.toUpperCase(),
        ...(kind === "payment_fee" ? { percent_bp: Math.round(Number(percent || 0) * 100), fixed_micros: toMicros(fixed || "0") } : { rate_micros: toMicros(price), ...(kind === "gb" ? { quantity: Math.round(Number(quantity || 0)) } : {}) }),
      });
      setLabel(""); setPrice(""); setQuantity(""); setPercent(""); setFixed(""); setAgain(count => count + 1); changed();
    } catch (problem) {
      if (needsSecondStep(problem)) { setBusy(false); throw problem; }
      setMessage(problem instanceof Error ? problem.message : "Could not save that rate.");
    }
    setBusy(false);
    });
  };
  const remove = (id: string) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await request("DELETE", `/v1/admin/rates/${id}`); setAgain(count => count + 1); changed(); }
    catch (problem) {
      if (needsSecondStep(problem)) { setBusy(false); throw problem; }
      setMessage(problem instanceof Error ? problem.message : "Could not remove that rate.");
    }
    setBusy(false);
  });
  const rates = data?.rates || [];
  return <section className="admin-manage card" aria-labelledby="rates-title">
    <div><h2 id="rates-title">Costs per customer</h2><p className="muted">Your price per call minute, per GB and per payment. The overview multiplies them by what customers used and paid this month.</p></div>
    {second.prompt}<form className="staff-form" onSubmit={add}>
      <div className="staff-fields">
        <label>What for<select value={kind} onChange={event => setKind(event.target.value)}>{Object.entries(kindNames).map(([key, name]) => <option key={key} value={key}>{name}</option>)}</select></label>
        <label>Name<input required maxLength={80} value={label} onChange={event => setLabel(event.target.value)} placeholder={kind === "minute" ? "VOIP provider" : kind === "gb" ? "Storage" : "Paddle fee"} /></label>
        {kind === "payment_fee" ? <>
          <label>Percent of each payment<input inputMode="decimal" value={percent} onChange={event => setPercent(event.target.value.replace(/[^0-9.]/g, ""))} placeholder="5" /></label>
          <label>Plus a fixed amount per payment<input inputMode="decimal" value={fixed} onChange={event => setFixed(event.target.value.replace(/[^0-9.]/g, ""))} placeholder="0.50" /></label>
        </> : <>
          <label>{kind === "minute" ? "Price of one minute" : "Price of one GB"}<input required inputMode="decimal" value={price} onChange={event => setPrice(event.target.value.replace(/[^0-9.]/g, ""))} placeholder={kind === "minute" ? "0.0085" : "0.02"} /></label>
          {kind === "gb" && <label>GB used each month<input required inputMode="numeric" value={quantity} onChange={event => setQuantity(event.target.value.replace(/\D/g, ""))} placeholder="50" /></label>}
        </>}
        <CurrencySelect label="Currency" value={currency} onChange={setCurrency} required />
        <button className="button primary" disabled={busy}>{busy ? "Saving…" : "Add rate"}</button>
      </div>
      {message && <p className="notice bad" role="alert">{message}</p>}
    </form>
    {loading && !data ? <p role="status" className="muted">Loading…</p> : error ? <p className="notice bad" role="alert">{error}</p> : rates.length > 0 && <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Rate</th><th scope="col">For</th><th scope="col">Price</th><th scope="col"><span className="sr-only">Action</span></th></tr></thead><tbody>{rates.map(rate => <tr key={rate.id}>
      <td data-label="Rate"><strong>{rate.label}</strong></td><td data-label="For">{kindNames[rate.kind] || rate.kind}</td>
      <td data-label="Price">{rate.kind === "payment_fee" ? `${rate.percent_bp / 100}%${rate.fixed_micros ? ` + ${fromMicros(rate.fixed_micros, rate.currency)}` : ""} per payment` : rate.kind === "gb" ? `${fromMicros(rate.rate_micros, rate.currency)} × ${rate.quantity.toLocaleString()} GB a month` : `${fromMicros(rate.rate_micros, rate.currency)} a minute`}{rate.kind !== "payment_fee" && main.rates && rate.currency !== main.currency && main.rates.rates[rate.currency] && main.rates.rates[main.currency] ? <small className="owner-sub">≈ {fromMicros(Math.round(rate.rate_micros * main.rates.rates[main.currency] / main.rates.rates[rate.currency]), main.currency)}{rate.kind === "gb" ? " per GB" : " a minute"}</small> : null}</td>
      <td data-label="Action"><button type="button" className="staff-text-button" disabled={busy} onClick={() => void remove(rate.id)}>Remove</button></td></tr>)}</tbody></table></div>}
  </section>;
}

type PlanOption = { key: string; name: string; price_minor: number; currency: string; price: string; limits?: Record<string, number | null> };
const paymentNames: Record<string, string> = { trial: "Trial", free: "Free", manual: "Paid manually" };
/** The limits staff can set with a membership, in the order the form shows them. Empty means unlimited. */
const limitFields: { key: string; label: string }[] = [
  { key: "seats", label: "Seats (clients not counted)" },
  { key: "clients", label: "Clients" },
  { key: "active_leads", label: "Active leads stored" },
  { key: "imports_monthly", label: "Imports per month" },
  { key: "monthly_minutes", label: "Calling minutes per month" },
  { key: "skiptrace_credits", label: "Skip-trace credits per month" },
  { key: "file_storage_mb", label: "File storage on leads (MB)" },
];
const limitText = (value: number | null | undefined) => (value === null || value === undefined ? "" : String(value));

/** An owner or cofounder gives a person a plan they arranged with them: it opens their own workspace and starts the plan (kept by
 * Caller Whale itself until a payment provider is connected, then by billing). */
function GiveMembership({ request, auth, member, onClose, onGiven }: { request: Api; auth: Auth; member: Member; onClose: () => void; onGiven: (text: string) => void }) {
  const { data, error } = useLoad<{ plans: PlanOption[] }>(request, "/v1/admin/plans");
  const { data: catalog } = useLoad<{ workspace: { key: string; name: string; assignable: boolean }[] }>(request, "/v1/roles");
  const [plan, setPlan] = useState("");
  const [payment, setPayment] = useState("trial");
  const [role, setRole] = useState("owner");
  const [days, setDays] = useState("14");
  const [months, setMonths] = useState("12");
  const [amount, setAmount] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const plans = data?.plans || [];
  const chosen = plans.find(option => option.key === (plan || plans[0]?.key));
  // The limits start from the chosen plan's and are filled in again whenever another plan is chosen.
  const [limits, setLimits] = useState<Record<string, string>>({});
  useEffect(() => {
    if (chosen?.limits) setLimits(Object.fromEntries(limitFields.map(field => [field.key, limitText(chosen.limits?.[field.key])])));
  }, [chosen?.key, chosen?.limits]);
  const changed = limitFields.filter(field => chosen?.limits && limits[field.key] !== undefined && limits[field.key] !== limitText(chosen.limits[field.key]));
  // The roles that open a workspace are the ones a membership can give; the catalog says which, so nothing is listed twice or invented here.
  const roles = (catalog?.workspace || []).filter(entry => !entry.assignable);
  const submit = async (event?: FormEvent) => {
    event?.preventDefault();
    if (!chosen) return;
    setBusy(true); setMessage(""); setConfirming(false);
    try {
      const digits = moneyDigits(chosen.currency);
      const answer = await request("POST", "/v1/admin/memberships", {
        user_id: member.id, plan: chosen.key, payment, role,
        ...(payment === "trial" ? { days: Number(days) } : { months: Number(months) }),
        ...(payment === "manual" && amount.trim() ? { amount_minor: Math.round(Number(amount) * 10 ** digits) } : {}),
        ...(chosen.limits ? { limits: Object.fromEntries(limitFields.map(field => [field.key, (limits[field.key] ?? "") === "" ? null : Number(limits[field.key])])) } : {}),
      });
      const who = member.name || member.email;
      onGiven(`${who} now has the ${answer.plan_name || chosen.name} plan (${paymentNames[payment].toLowerCase()})${answer.workspace_created ? " in a new workspace" : " in their workspace"}.`);
    } catch (problem) {
      // Giving a membership needs a second step done just now: ask for the code here, and give it as soon as it is accepted.
      if (needsSecondStep(problem)) setConfirming(true);
      else setMessage(problem instanceof Error ? problem.message : "Could not give that membership.");
    }
    setBusy(false);
  };
  if (confirming) return <section className="admin-manage card" aria-labelledby="give-title">
    <div><h2 id="give-title">Give {member.name || member.email} a plan</h2></div>
    <SecondStep auth={auth} reason="Giving a plan needs a code entered just now." onDone={() => void submit()} onCancel={onClose} />
  </section>;
  return <section className="admin-manage card" aria-labelledby="give-title">
    <div><h2 id="give-title">Give {member.name || member.email} a plan</h2><p className="muted">This opens their own workspace (or uses the one they have) and starts the plan. Their role is the one they hold in that workspace. Everyone else on their team is invited into it afterwards.</p></div>
    {error ? <p className="notice bad" role="alert">{error}</p> : <form className="staff-form" onSubmit={submit}>
      <div className="staff-fields">
        <label>Plan<select value={plan || plans[0]?.key || ""} onChange={event => setPlan(event.target.value)} required>{plans.map(option => <option key={option.key} value={option.key}>{option.name}{option.price ? ` · ${money(option.price_minor, option.currency)} a month` : ""}</option>)}</select></label>
        <label>How it is paid<select value={payment} onChange={event => setPayment(event.target.value)}>{Object.entries(paymentNames).map(([key, name]) => <option key={key} value={key}>{name}</option>)}</select></label>
        <label>Their role<select value={role} onChange={event => setRole(event.target.value)}>{(roles.length ? roles : [{ key: "owner", name: "Agency owner" }, { key: "solo", name: "Solo operator" }]).map(entry => <option key={entry.key} value={entry.key}>{entry.name}</option>)}</select></label>
        {payment === "trial" ? <label>Trial length (days)<input inputMode="numeric" required value={days} onChange={event => setDays(event.target.value.replace(/\D/g, ""))} /></label> : <label>For how many months<input inputMode="numeric" required value={months} onChange={event => setMonths(event.target.value.replace(/\D/g, ""))} /></label>}
        {payment === "manual" && chosen && <label>Amount they paid ({chosen.currency})<input inputMode="decimal" value={amount} onChange={event => setAmount(event.target.value.replace(/[^0-9.]/g, ""))} placeholder={`${(chosen.price_minor * Number(months || 1) / 10 ** moneyDigits(chosen.currency)).toFixed(moneyDigits(chosen.currency))}`} /></label>}
        <button className="button primary" disabled={busy || !chosen}>{busy ? "Giving…" : "Give membership"}</button>
        <button type="button" className="button raised" disabled={busy} onClick={onClose}>Cancel</button>
      </div>
      {chosen?.limits && <fieldset className="staff-fields" aria-describedby="limits-note">
        <legend>Limits for this workspace</legend>
        {limitFields.map(field => <label key={field.key}>{field.label}<input inputMode="numeric" value={limits[field.key] ?? ""} placeholder="Unlimited" onChange={event => setLimits(current => ({ ...current, [field.key]: event.target.value.replace(/\D/g, "") }))} /></label>)}
        <button type="button" className="button raised" disabled={busy || changed.length === 0} onClick={() => setLimits(Object.fromEntries(limitFields.map(field => [field.key, limitText(chosen.limits?.[field.key])])))}>Use the plan's limits</button>
      </fieldset>}
      {chosen?.limits && <p className="muted" id="limits-note">These start from the {chosen.name} plan. Leave a box empty for unlimited.{changed.length > 0 ? ` Changed from the plan: ${changed.map(field => field.label.replace(/ \(.*\)/, "").toLowerCase()).join(", ")}.` : ""}</p>}
      {payment === "manual" && <p className="muted">Leave the amount empty to record the plan's price for those months. The payment counts as revenue in the overview.</p>}
      {message && <p className="notice bad" role="alert">{message}</p>}
    </form>}
  </section>;
}

/** A cost in another currency also read in the person's main currency, at today's rate, under the amount. */
export function inMain(minor: number, currency: string, main: { currency: string; rates: Rates | null }) {
  if (currency === main.currency) return null;
  const converted = convertMinor(minor, currency, main.currency, main.rates);
  if (converted !== null) return <small className="owner-sub">≈ {formatMinor(converted, main.currency)}</small>;
  // No rate for the main currency right now: the main price is in US dollars, so show that, and say why.
  const dollars = main.currency === "USD" ? null : convertMinor(minor, currency, "USD", main.rates);
  return dollars === null ? null : <small className="owner-sub" title={`No exchange rate for ${main.currency} right now`}>≈ {formatMinor(dollars, "USD")} (US dollars)</small>;
}
