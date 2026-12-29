import { Fragment, useMemo, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { CurrencySelect } from "./CurrencySelect.tsx";
import { convertMinor, formatMinor } from "./currency.ts";
import { useMainCurrency } from "./MainCurrency.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { CostsManager, dayText, inMain, money, moneyDigits, useLoad, type Api } from "./OwnerViews.tsx";
import { Loading } from "./ui.tsx";

type Payment = { id: string; amount_minor: number; day: string; note: string };
type Debt = {
  id: string; direction: "we_owe" | "owed_to_us"; person_id: string; party_name: string; amount_minor: number; currency: string; reason: string;
  started: string; due: string; note: string; payments: Payment[]; paid_minor: number; left_minor: number; status: "open" | "overdue" | "paid";
};
type StaffPerson = { user_id?: string; name: string; email?: string; role: string };

const today = () => new Date().toISOString().slice(0, 10);
const longDay = (day: string) => dayText(day, { day: "numeric", month: "short", year: "numeric" });
const toMinor = (text: string, currency: string) => Math.round(Number(text) * 10 ** moneyDigits(currency));
const statusNames = { open: "Open", overdue: "Overdue", paid: "Paid" } as const;
const roleNames: Record<string, string> = { owner: "Owner", cofounder: "Cofounder" };

/** "Costs and income" with its two tabs: the costs and income entered, and the debts. */
export function CostsPage(props: { request: Api; auth: Auth; saved?: string; openUsage: () => void }) {
  const [tab, setTab] = useState<"costs" | "debts">(() => sessionStorage.getItem("costs-tab") === "debts" ? "debts" : "costs");
  const pick = (next: "costs" | "debts") => { setTab(next); sessionStorage.setItem("costs-tab", next); };
  return <>
    <div className="settings-tabs" role="tablist" aria-label="Costs and income">{([["costs", "Costs and income"], ["debts", "Debts"]] as const).map(([key, name]) =>
      <button key={key} type="button" role="tab" aria-selected={tab === key} className={tab === key ? "is-current" : ""} onClick={() => pick(key)}>{name}</button>)}</div>
    {tab === "costs" ? <CostsManager {...props} /> : <DebtsManager request={props.request} auth={props.auth} saved={props.saved} />}
  </>;
}

/** Amounts in several currencies added up per currency, then said together: "$1,200.00 + €300.00". */
function totalText(rows: { minor: number; currency: string }[], main: { currency: string; rates: Parameters<typeof convertMinor>[3] }) {
  const by = new Map<string, number>();
  for (const row of rows) if (row.minor) by.set(row.currency, (by.get(row.currency) || 0) + row.minor);
  if (by.size === 0) return { text: money(0, main.currency), about: "" };
  let converted = 0, all = true;
  for (const [currency, minor] of by) {
    const value = convertMinor(minor, currency, main.currency, main.rates);
    if (value === null) all = false; else converted += value;
  }
  const text = [...by].map(([currency, minor]) => money(minor, currency)).join(" + ");
  return { text, about: by.size > 1 && all ? `≈ ${formatMinor(converted, main.currency)}` : "" };
}

/** Debts: what the company owes and what is owed to it, by the company or one person, and the payments made on each. */
export function DebtsManager({ request, auth, saved }: { request: Api; auth: Auth; saved?: string }) {
  const main = useMainCurrency(() => request("GET", "/v1/fx"), saved);
  const [again, setAgain] = useState(0);
  const { data, error, loading } = useLoad<{ debts: Debt[] }>(request, "/v1/admin/debts", again);
  const staff = useLoad<{ staff: StaffPerson[] }>(request, "/v1/admin/staff");
  const people = (staff.data?.staff || []).filter(person => person.user_id);
  const [direction, setDirection] = useState<Debt["direction"]>("we_owe");
  const [person, setPerson] = useState("");
  const [party, setParty] = useState("");
  const [reason, setReason] = useState("");
  const [amount, setAmount] = useState("");
  const [currency, setCurrency] = useState(saved && saved.length === 3 ? saved : "USD");
  const [started, setStarted] = useState(today);
  const [due, setDue] = useState("");
  const [note, setNote] = useState("");
  const [message, setMessage] = useState("");
  const [done, setDone] = useState("");
  const [busy, setBusy] = useState(false);
  const [show, setShow] = useState<"open" | "all">("open");
  const [paying, setPaying] = useState("");
  const [payAmount, setPayAmount] = useState("");
  const [payDay, setPayDay] = useState(today);
  const [payNote, setPayNote] = useState("");
  const [open, setOpen] = useState("");
  const second = useSecondStep(auth, "Changing debts needs a code entered just now.");
  const debts = data?.debts || [];

  const act = (work: () => Promise<unknown>, after: string) => second.guard(async () => {
    setBusy(true); setMessage(""); setDone("");
    try { await work(); setDone(after); setAgain(count => count + 1); }
    catch (problem) {
      if (needsSecondStep(problem)) { setBusy(false); throw problem; }
      setMessage(problem instanceof Error ? problem.message : "Could not save that.");
    } finally { setBusy(false); }
  });

  const add = (event: FormEvent) => {
    event.preventDefault();
    const code = currency.toUpperCase();
    const minor = toMinor(amount, code.length === 3 ? code : "USD");
    if (!Number.isFinite(minor) || minor <= 0) { setMessage("Enter an amount above zero."); return Promise.resolve(); }
    const outside = person === "";
    const name = outside ? party.trim() : people.find(p => p.user_id === person)?.name || "";
    return act(async () => {
      await request("POST", "/v1/admin/debts", { direction, person_id: person, party_name: outside ? party : "", reason, amount_minor: minor, currency: code, started, due, note });
      setReason(""); setAmount(""); setNote(""); setDue(""); setParty("");
    }, `Added: ${direction === "we_owe" ? `the company owes ${name}` : `${name} owes the company`} ${money(minor, code)}.`);
  };

  const pay = (debt: Debt) => (event: FormEvent) => {
    event.preventDefault();
    const minor = toMinor(payAmount, debt.currency);
    if (!Number.isFinite(minor) || minor <= 0) { setMessage("Enter a payment above zero."); return Promise.resolve(); }
    return act(async () => {
      await request("POST", `/v1/admin/debts/${debt.id}/payments`, { amount_minor: minor, day: payDay, note: payNote });
      setPaying(""); setPayAmount(""); setPayNote("");
    }, `Payment of ${money(minor, debt.currency)} added for ${debt.party_name}.`);
  };

  const startPaying = (debt: Debt) => {
    setPaying(paying === debt.id ? "" : debt.id);
    setPayAmount((debt.left_minor / 10 ** moneyDigits(debt.currency)).toFixed(moneyDigits(debt.currency)));
    setPayDay(today()); setPayNote(""); setMessage("");
  };

  const remove = (debt: Debt) => {
    if (!window.confirm(`Remove the debt with ${debt.party_name} for "${debt.reason}" and its ${debt.payments.length} payment(s)? This can't be undone.`)) return;
    void act(() => request("DELETE", `/v1/admin/debts/${debt.id}`), `Removed the debt with ${debt.party_name}.`);
  };
  const removePayment = (debt: Debt, payment: Payment) => {
    if (!window.confirm(`Remove the payment of ${money(payment.amount_minor, debt.currency)} on ${longDay(payment.day)}?`)) return;
    void act(() => request("DELETE", `/v1/admin/debts/${debt.id}/payments/${payment.id}`), "Payment removed.");
  };

  const owe = debts.filter(d => d.direction === "we_owe" && d.left_minor > 0);
  const owed = debts.filter(d => d.direction === "owed_to_us" && d.left_minor > 0);
  const overdue = debts.filter(d => d.status === "overdue");
  const weOwe = totalText(owe.map(d => ({ minor: d.left_minor, currency: d.currency })), main);
  const owedToUs = totalText(owed.map(d => ({ minor: d.left_minor, currency: d.currency })), main);

  const roleOf = (d: Debt) => d.person_id ? roleNames[people.find(p => p.user_id === d.person_id)?.role || ""] || "Staff" : "Outside";

  // Per person or outside party: what is left both ways, so each one's position shows at a glance.
  const byParty = useMemo(() => {
    const rows = new Map<string, { name: string; role: string; owe: Debt[]; owed: Debt[] }>();
    for (const d of debts) {
      if (d.left_minor === 0) continue;
      const key = d.person_id || `outside:${d.party_name.toLowerCase()}`;
      const role = roleOf(d);
      const row = rows.get(key) || { name: d.party_name, role, owe: [], owed: [] };
      (d.direction === "we_owe" ? row.owe : row.owed).push(d);
      rows.set(key, row);
    }
    return [...rows.values()].sort((a, b) => a.name.localeCompare(b.name));
  }, [debts, people]);

  const shown = show === "open" ? debts.filter(d => d.status !== "paid") : debts;
  const paidCount = debts.length - debts.filter(d => d.status !== "paid").length;

  return <div className="owner-costs owner-debts">
    <div className="admin-metrics" role="group" aria-label="Debts now">
      <div><span>The company owes</span><strong>{weOwe.text}</strong><small>{weOwe.about || `${owe.length} open debt${owe.length === 1 ? "" : "s"}`}</small></div>
      <div><span>Owed to the company</span><strong>{owedToUs.text}</strong><small>{owedToUs.about || `${owed.length} open debt${owed.length === 1 ? "" : "s"}`}</small></div>
      <div><span>Overdue</span><strong className={overdue.length ? "owner-negative" : undefined}>{overdue.length}</strong><small>Past their due day with something left</small></div>
    </div>

    <section className="admin-manage card" aria-labelledby="debt-add-title">
      <div className="admin-section-heading"><div><h2 id="debt-add-title">Add a debt</h2><p className="muted">Borrowing isn't income and lending isn't a cost: only the payments show in every month, on their own line.</p></div></div>
      <div className="settings-tabs" role="group" aria-label="Which way">{([["we_owe", "The company owes"], ["owed_to_us", "Owed to the company"]] as const).map(([key, name]) =>
        <button key={key} type="button" aria-pressed={direction === key} className={direction === key ? "is-current" : ""} onClick={() => setDirection(key)}>{name}</button>)}</div>
      {second.prompt}<form className="staff-form" onSubmit={add}>
        <div className="staff-fields">
          <label>{direction === "we_owe" ? "Owed to" : "Owed by"}<select value={person} onChange={event => setPerson(event.target.value)}>
            <option value="">Someone outside (a bank, a lender, a customer)</option>
            {people.map(p => <option key={p.user_id} value={p.user_id}>{p.name} · {roleNames[p.role] || "Staff"}</option>)}
          </select></label>
          {person === "" && <label>Name<input required maxLength={80} value={party} onChange={event => setParty(event.target.value)} placeholder="City Bank, supplier…" autoComplete="off" /></label>}
          <label>Reason<input required maxLength={120} value={reason} onChange={event => setReason(event.target.value)} placeholder={direction === "we_owe" ? "Loan, unpaid bill, paid from own pocket…" : "Pay advance, unpaid invoice…"} autoComplete="off" /></label>
          <label>Amount<input maxLength={15} required inputMode="decimal" value={amount} onChange={event => setAmount(event.target.value.replace(/[^0-9.]/g, ""))} placeholder="0.00" /></label>
          <CurrencySelect label="Currency" value={currency} onChange={setCurrency} required />
          <label>Started<input type="date" required max={today()} value={started} onChange={event => setStarted(event.target.value)} /></label>
          <label>Due (optional)<input type="date" min={started} value={due} onChange={event => setDue(event.target.value)} /></label>
          <label>Note (optional)<input maxLength={200} value={note} onChange={event => setNote(event.target.value)} autoComplete="off" /></label>
          <button type="submit" className="button primary" disabled={busy}>{busy ? "Saving…" : "Add debt"}</button>
        </div>
      </form>
      {staff.error && <p className="muted" role="note">The staff list didn't load, so only someone outside can be chosen right now.</p>}
    </section>

    {message && <p className="notice bad" role="alert">{message}</p>}
    {done && !message && <p className="notice good" role="status">{done}</p>}

    {byParty.length > 0 && <section className="admin-team card" aria-labelledby="debt-people-title">
      <div className="admin-section-heading"><div><h2 id="debt-people-title">By person</h2><p className="muted">What is still left, each way.</p></div></div>
      <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Who</th><th scope="col">The company owes them</th><th scope="col">They owe the company</th></tr></thead><tbody>{byParty.map(row => {
        const a = totalText(row.owe.map(d => ({ minor: d.left_minor, currency: d.currency })), main);
        const b = totalText(row.owed.map(d => ({ minor: d.left_minor, currency: d.currency })), main);
        return <tr key={row.name + row.role}><td data-label="Who"><strong>{row.name}</strong><small className="owner-sub">{row.role}</small></td>
          <td data-label="The company owes them">{row.owe.length ? a.text : "—"}</td><td data-label="They owe the company">{row.owed.length ? b.text : "—"}</td></tr>;
      })}</tbody></table></div>
    </section>}

    <section className="admin-team card" aria-labelledby="debt-list-title">
      <div className="admin-section-heading"><div><h2 id="debt-list-title">Debts</h2></div>
        {paidCount > 0 && <div className="settings-tabs" role="group" aria-label="Show">{([["open", "Still open"], ["all", `All (${paidCount} paid)`]] as const).map(([key, name]) =>
          <button key={key} type="button" aria-pressed={show === key} className={show === key ? "is-current" : ""} onClick={() => setShow(key)}>{name}</button>)}</div>}
      </div>
      {main.ratesUnavailable && new Set(debts.map(d => d.currency)).size > 1 && <p className="notice" role="note">Exchange rates are not available right now, so totals in more than one currency are listed per currency.</p>}
      {loading && !data ? <Loading kind="table" /> : error ? <p className="notice bad" role="alert">{error}</p> : shown.length === 0 ?
        <div className="admin-empty"><h3>{debts.length ? "Nothing left open" : "No debts yet"}</h3><p>{debts.length ? "Every debt is paid. Choose All to see them." : "Add what the company owes or is owed, by the company or by one person."}</p></div> :
        <div className="admin-table-wrap"><table className="admin-table debts-table"><thead><tr><th scope="col">Who</th><th scope="col">Which way</th><th scope="col">Reason</th><th scope="col">Amount</th><th scope="col">Left</th><th scope="col">Due</th><th scope="col"><span className="sr-only">Actions</span></th></tr></thead>
          <tbody>{shown.map(debt => <Fragment key={debt.id}>
            <tr className={debt.status === "overdue" ? "debt-overdue" : debt.status === "paid" ? "debt-paid" : undefined}>
              <td data-label="Who"><strong>{debt.party_name}</strong><small className="owner-sub">{roleOf(debt)}</small></td>
              <td data-label="Which way">{debt.direction === "we_owe" ? "The company owes" : "Owed to the company"}</td>
              <td data-label="Reason">{debt.reason}{debt.note && <small className="owner-sub">{debt.note}</small>}<small className="owner-sub">Since {longDay(debt.started)}</small></td>
              <td data-label="Amount">{money(debt.amount_minor, debt.currency)}{inMain(debt.amount_minor, debt.currency, main)}</td>
              <td data-label="Left"><strong>{money(debt.left_minor, debt.currency)}</strong>{debt.paid_minor > 0 && <small className="owner-sub">{money(debt.paid_minor, debt.currency)} paid</small>}</td>
              <td data-label="Due">{debt.due ? longDay(debt.due) : "—"}<small className={`debt-status debt-${debt.status}`}>{statusNames[debt.status]}</small></td>
              <td data-label="Actions" className="debt-actions">
                {debt.status !== "paid" && <button type="button" className="staff-text-button" disabled={busy} aria-expanded={paying === debt.id} onClick={() => startPaying(debt)}>Add payment</button>}
                {debt.payments.length > 0 && <button type="button" className="staff-text-button" aria-expanded={open === debt.id} onClick={() => setOpen(open === debt.id ? "" : debt.id)}>{open === debt.id ? "Hide payments" : `Payments (${debt.payments.length})`}</button>}
                <button type="button" className="staff-text-button" disabled={busy} onClick={() => remove(debt)}>Remove</button>
              </td>
            </tr>
            {paying === debt.id && <tr className="row-detail"><td colSpan={7}>
              <form className="staff-form debt-pay" onSubmit={pay(debt)}><div className="staff-fields">
                <label>Payment ({debt.currency})<input maxLength={15} required inputMode="decimal" autoFocus value={payAmount} onChange={event => setPayAmount(event.target.value.replace(/[^0-9.]/g, ""))} /></label>
                <label>Paid on<input type="date" required min={debt.started} max={today()} value={payDay} onChange={event => setPayDay(event.target.value)} /></label>
                <label>Note (optional)<input maxLength={200} value={payNote} onChange={event => setPayNote(event.target.value)} autoComplete="off" /></label>
                <button type="submit" className="button primary" disabled={busy}>{busy ? "Saving…" : "Save payment"}</button>
                <button type="button" className="button" onClick={() => setPaying("")}>Cancel</button>
              </div><p className="muted">{money(debt.left_minor, debt.currency)} is left on this debt.</p></form>
            </td></tr>}
            {open === debt.id && <tr className="row-detail"><td colSpan={7}>
              <ul className="owner-list debt-payments">{debt.payments.map(payment => <li key={payment.id}>
                <span><strong>{money(payment.amount_minor, debt.currency)}</strong> on {longDay(payment.day)}{payment.note && ` · ${payment.note}`}</span>
                <button type="button" className="staff-text-button" disabled={busy} onClick={() => removePayment(debt, payment)}>Remove</button>
              </li>)}</ul>
            </td></tr>}
          </Fragment>)}</tbody></table></div>}
    </section>
  </div>;
}
