import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { ApiError, needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { Link } from "./nav.tsx";
import type { Plan } from "./workspace-data.ts";
import { cameBack, minutesWords, order, priceWords, seatWarning, startPeople, upgrades, whoFor, type Billing } from "./pay.ts";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

// Paying for the agency's plan. Its owner chooses a plan here, or a bigger one later, and pays on Stripe's own page; no card is ever typed
// on this site. The plan changes when Stripe tells the billing service, not when the person comes back.

const LOOK_AGAIN_MS = 3000;
const LOOKS = 20;

/** What the owner can pay for, their way to Stripe's pages, and what to say when they come back from one. */
export function usePayment(auth: Auth, authBase: string, orgId: string, owner: boolean, plan: Plan | null, reloadPlan: () => void) {
  const [billing, setBilling] = useState<Billing | null>(null);
  const [back, setBack] = useState(() => (typeof window === "undefined" ? "" : cameBack(window.location.search)));
  const [looks, setLooks] = useState(0);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  const { guard, prompt } = useSecondStep(auth, "Paying needs a code entered just now.");

  const ask = useCallback(async (path: string, body?: object) => {
    const token = await auth.accessToken();
    if (!token) throw new Error("Sign in again to continue.");
    const response = await steadyFetch(`${authBase}/v1/orgs/${orgId}/${path}`, { method: body ? "POST" : "GET", headers: { Authorization: `Bearer ${token}`, ...(body ? { "Content-Type": "application/json" } : {}) }, body: body && JSON.stringify(body) });
    const result = await response.json().catch(() => null);
    if (!response.ok) throw new ApiError(result?.error || "That did not work. Try again in a moment.", result?.code || "");
    return result;
  }, [auth, authBase, orgId]);

  const load = useCallback(() => { if (owner) ask("billing").then(setBilling, () => undefined); }, [ask, owner]);
  useEffect(load, [load]);

  // The address says it once: a refresh or a shared link does not say it again.
  useEffect(() => { if (back) window.history.replaceState(null, "", window.location.pathname + window.location.hash); }, [back]);

  // Stripe tells billing about the payment on its own, usually within seconds: look again until it has.
  const paid = Boolean(billing?.manage && plan?.plan && !plan.payment_required);
  // After an upgrade the old plan is still a paid one, so there is nothing to wait for but the time it usually takes.
  const waiting = (back === "changed" || (back === "done" && !paid)) && looks < LOOKS;
  useEffect(() => {
    if (!waiting) return;
    const timer = setTimeout(() => { setLooks(looks + 1); load(); reloadPlan(); }, LOOK_AGAIN_MS);
    return () => clearTimeout(timer);
  }, [waiting, looks, load, reloadPlan]);

  // The refusals are caught in here: after the code box this runs again by itself, and nobody else would hear of them.
  const open = (path: string, body: object) => guard(async () => {
    setBusy(true); setProblem("");
    try { window.location.assign((await ask(path, body)).url); }
    catch (error) {
      if (needsSecondStep(error)) throw error;
      setProblem(error instanceof Error ? error.message : "That did not work. Try again in a moment.");
    } finally { setBusy(false); }
  });
  const chosen = (key: string, people?: number) => ({ plan: key, ...(people ? { people } : {}) });
  const said = back === "cancelled" ? "You left the payment page. Nothing was charged."
    : back === "changed" ? "Thank you. Your new plan shows here as soon as Stripe confirms it, usually within a minute."
    : back !== "done" ? ""
    : paid ? `Your ${plan?.plan_name || plan?.plan} plan is on.`
    : waiting ? "Thank you. Your plan changes here as soon as Stripe confirms the payment, usually within a minute."
    : "Stripe has not confirmed the payment yet. If you were charged and this does not change soon, contact us.";
  return { billing, busy, problem, prompt, said, dismiss: () => setBack(""), manage: () => open("billing-portal", {}), buy: (key: string, people?: number) => open("checkout", chosen(key, people)), upgrade: (key: string, people?: number) => open("plan-upgrade", chosen(key, people)) };
}

export type Payment = ReturnType<typeof usePayment>;

/** What came of paying, what went wrong, and the code box: above the plans, and brought into view when something went wrong. */
export function PaymentNotes({ payment }: { payment: Payment }) {
  const bad = useRef<HTMLParagraphElement>(null);
  useEffect(() => { if (payment.problem) bad.current?.scrollIntoView({ block: "center" }); }, [payment.problem]);
  return <>
    {payment.said && <p className="notice" role="status">{payment.said} <button type="button" className="staff-text-button" onClick={payment.dismiss}>Close</button></p>}
    {payment.problem && <p ref={bad} className="notice bad" role="alert">{payment.problem}</p>}
    {payment.prompt && <section className="card">{payment.prompt}</section>}
  </>;
}

/** The plans the owner can choose from now: every plan on sale, or the bigger ones when they pay for one already. */
export const plansToChoose = ({ billing }: Payment) => (!billing ? [] : billing.has ? upgrades(billing.plans, billing.has) : billing.buy ? billing.plans : []);

/** Under the owner's plan: the way to the plans they can buy or move up to, Stripe's page when they pay there, or that it is not open. */
export function PlanActions({ payment, choosing, onChoose }: { payment: Payment; choosing: boolean; onChoose: () => void }) {
  const { billing, busy } = payment;
  if (!billing) return null;
  if (!billing.open && !billing.manage) return <p className="muted">Paying online is not open yet. To change your plan, <Link to="/contact">contact us</Link>.</p>;
  const canChoose = !choosing && plansToChoose(payment).length > 0;
  return <>
    {canChoose && billing.has && <button type="button" className="button primary" onClick={onChoose}>Upgrade</button>}
    {billing.manage && <><button type="button" className="button raised" disabled={busy} onClick={() => void payment.manage()}>{busy ? "Opening…" : "Manage payment"}</button><small className="muted">Change your card, see invoices or cancel, on Stripe's page.</small></>}
    {canChoose && !billing.has && <button type="button" className="staff-text-button" onClick={onChoose}>Choose a plan and pay →</button>}
  </>;
}

/** The plans on sale, or the bigger ones for an agency that pays for a plan. The owner picks one, and how many people call when it is sold
 * per person, sees the month's total, and goes on to pay. `calling`: the people using a seat now. `asked`: they pressed the button in the
 * plan's card, so the plans are brought into view. */
export function ChoosePlan({ payment, plan, calling, asked }: { payment: Payment; plan: Plan | null; calling: number; asked: boolean }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { if (asked) { heading.current?.focus({ preventScroll: true }); heading.current?.scrollIntoView({ block: "center" }); } }, [asked]);
  const plans = plansToChoose(payment);
  const has = payment.billing?.has;
  const [picked, setPicked] = useState("");
  const [typed, setTyped] = useState<string | null>(null);
  // The plan they have, otherwise the first that covers everyone who calls now. An upgrade starts at the next one up.
  const chosen = plans.find(item => item.key === picked) || (has ? undefined : plans.find(item => item.key === plan?.plan)) || plans.find(item => item.per_person || item.people >= calling) || plans[0];
  if (!chosen) return null;
  const people = typed ?? String(startPeople(chosen, calling));
  const sum = order(chosen, people, Boolean(has));
  const warning = sum.problem ? "" : seatWarning(sum.people, calling);
  const given = Boolean(plan?.plan && !plan.payment_required && !payment.billing?.manage);
  const submit = (event: FormEvent) => { event.preventDefault(); if (!sum.problem) void (has ? payment.upgrade : payment.buy)(chosen.key, chosen.per_person ? sum.people : undefined); };
  return <section className="card pay-plans" aria-labelledby="ws-pay">
    <h2 id="ws-pay" ref={heading} tabIndex={-1}>{has ? "Upgrade your plan" : "Choose a plan"}</h2>
    <p className="muted">Pay only for people who make calls. The owner, admins and team leads who don't are free on every plan, and so are clients.</p>
    <form onSubmit={submit}>
      <fieldset className="pay-options"><legend className="sr-only">Plan</legend>
        {plans.map(item => <label key={item.key} className={item === chosen ? "is-picked" : ""}>
          <input type="radio" name="plan" value={item.key} checked={item === chosen} onChange={() => { setPicked(item.key); setTyped(null); }} />
          <span><strong>{item.name}{item.key === has?.plan ? ", with more people" : ""}</strong><small>{whoFor(item)}{minutesWords(item) ? ` · ${minutesWords(item)}` : ""}</small></span>
          <span className="pay-price">{priceWords(item)}</span>
        </label>)}
      </fieldset>
      {chosen.per_person && <label className="pay-people">How many people make calls?
        <input max={10000} type="number" inputMode="numeric" min={chosen.people} step={1} required value={people} aria-invalid={Boolean(sum.problem)} aria-describedby="pay-people-note" onChange={event => setTyped(event.target.value)} />
        <small id="pay-people-note" className={sum.problem ? "pay-problem" : "muted"} role={sum.problem ? "alert" : undefined}>{sum.problem || (has ? `You pay for ${has.people.toLocaleString()} now.` : "You can add more later.")}</small>
      </label>}
      {warning && <p className="notice">{warning}</p>}
      {given && <p className="notice">This replaces the plan Caller Whale gave you, and the first month is charged today.</p>}
      <div className="pay-total"><p><strong>{sum.total}</strong> a month{chosen.per_person ? ` for ${sum.people.toLocaleString()} people` : ""}<small className="muted">{has ? "Today you pay only the difference for the rest of this month. Stripe shows the exact amount before you agree." : "Renews every month until you cancel. Any tax is shown before you pay."}</small></p>
        <button className="button primary" disabled={payment.busy || Boolean(sum.problem)}>{payment.busy ? "Opening…" : has ? "Continue to upgrade" : "Continue to payment"}</button></div>
      <p className="muted">You pay on Stripe's secure page. Caller Whale never sees your card.</p>
    </form>
  </section>;
}
