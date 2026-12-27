import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { ApiError, needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { Link } from "./nav.tsx";
import type { Plan } from "./workspace-data.ts";
import { cameBack, minutesWords, order, priceWords, seatWarning, startPeople, whoFor, type Billing } from "./pay.ts";

// Paying for the agency's plan. Its owner chooses a plan here and pays on Stripe's own page; no card is ever typed on this site. The plan
// changes when Stripe tells the billing service, not when the person comes back.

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
    const response = await fetch(`${authBase}/v1/orgs/${orgId}/${path}`, { method: body ? "POST" : "GET", headers: { Authorization: `Bearer ${token}`, ...(body ? { "Content-Type": "application/json" } : {}) }, body: body && JSON.stringify(body) });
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
  const waiting = back === "done" && !paid && looks < LOOKS;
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
  const said = back === "cancelled" ? "You left the payment page. Nothing was charged."
    : back !== "done" ? ""
    : paid ? `Your ${plan?.plan_name || plan?.plan} plan is on.`
    : waiting ? "Thank you. Your plan changes here as soon as Stripe confirms the payment, usually within a minute."
    : "Stripe has not confirmed the payment yet. If you were charged and this does not change soon, contact us.";
  return { billing, busy, problem, prompt, said, dismiss: () => setBack(""), manage: () => open("billing-portal", {}), buy: (key: string, people?: number) => open("checkout", { plan: key, ...(people ? { people } : {}) }) };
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

/** Under the owner's plan: Stripe's page when they pay there, the way to the plans when they can buy one, or that it is not open. */
export function PlanActions({ payment, choosing, onChoose }: { payment: Payment; choosing: boolean; onChoose: () => void }) {
  const { billing, busy } = payment;
  if (!billing) return null;
  if (!billing.open && !billing.manage) return <p className="muted">Paying online is not open yet. To change your plan, <Link to="/contact">contact us</Link>.</p>;
  return <>
    {billing.manage && <><button type="button" className="button raised" disabled={busy} onClick={() => void payment.manage()}>{busy ? "Opening…" : "Manage payment"}</button><small className="muted">Change your card, see invoices or cancel, on Stripe's page.</small></>}
    {billing.buy && billing.open && !choosing && <button type="button" className="staff-text-button" onClick={onChoose}>Choose a plan and pay →</button>}
  </>;
}

/** The plans on sale. The owner picks one, and how many people when it is sold per person, sees the month's total, and goes on to pay.
 * `asked`: they pressed the button in the plan's card, so the plans are brought into view. */
export function ChoosePlan({ payment, plan, working, asked }: { payment: Payment; plan: Plan | null; working: number; asked: boolean }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { if (asked) { heading.current?.focus({ preventScroll: true }); heading.current?.scrollIntoView({ block: "center" }); } }, [asked]);
  const plans = payment.billing?.plans || [];
  const [picked, setPicked] = useState("");
  const [typed, setTyped] = useState<string | null>(null);
  // The plan they have, otherwise the first that covers everyone working now.
  const chosen = plans.find(item => item.key === picked) || plans.find(item => item.key === plan?.plan) || plans.find(item => item.per_person || item.people >= working) || plans[0];
  if (!chosen) return null;
  const people = typed ?? String(startPeople(chosen, working));
  const sum = order(chosen, people);
  const warning = sum.problem ? "" : seatWarning(sum.people, working);
  const given = Boolean(plan?.plan && !plan.payment_required && !payment.billing?.manage);
  const submit = (event: FormEvent) => { event.preventDefault(); if (!sum.problem) void payment.buy(chosen.key, chosen.per_person ? sum.people : undefined); };
  return <section className="card pay-plans" aria-labelledby="ws-pay">
    <h2 id="ws-pay" ref={heading} tabIndex={-1}>Choose a plan</h2>
    <form onSubmit={submit}>
      <fieldset className="pay-options"><legend className="sr-only">Plan</legend>
        {plans.map(item => <label key={item.key} className={item === chosen ? "is-picked" : ""}>
          <input type="radio" name="plan" value={item.key} checked={item === chosen} onChange={() => setPicked(item.key)} />
          <span><strong>{item.name}</strong><small>{whoFor(item)}{minutesWords(item) ? ` · ${minutesWords(item)}` : ""}</small></span>
          <span className="pay-price">{priceWords(item)}</span>
        </label>)}
      </fieldset>
      {chosen.per_person && <label className="pay-people">How many people?
        <input type="number" inputMode="numeric" min={chosen.people} step={1} required value={people} aria-invalid={Boolean(sum.problem)} aria-describedby="pay-people-note" onChange={event => setTyped(event.target.value)} />
        <small id="pay-people-note" className={sum.problem ? "pay-problem" : "muted"} role={sum.problem ? "alert" : undefined}>{sum.problem || "Clients are free and not counted."}</small>
      </label>}
      {warning && <p className="notice">{warning}</p>}
      {given && <p className="notice">This replaces the plan Caller Whale gave you, and the first month is charged today.</p>}
      <div className="pay-total"><p><strong>{sum.total}</strong> a month{chosen.per_person ? ` for ${sum.people.toLocaleString()} people` : ""}<small className="muted">Renews every month until you cancel. Any tax is shown before you pay.</small></p>
        <button className="button primary" disabled={payment.busy || Boolean(sum.problem)}>{payment.busy ? "Opening…" : "Continue to payment"}</button></div>
      <p className="muted">You pay on Stripe's secure page. Caller Whale never sees your card.</p>
    </form>
  </section>;
}
