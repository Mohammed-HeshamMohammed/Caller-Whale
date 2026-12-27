import { useState } from "react";
import { Link } from "./nav.tsx";
import { faqs } from "./pricing/content.ts";
import { CREDIT_USES, EXTRAS, PLANS, planContact, yearly, type Period, type Plan } from "./pricing/plans.ts";
import { PageHead } from "./ui.tsx";

const money = (n: number) => `$${n.toLocaleString("en-US")}`;
const PERIODS: [Period, string][] = [["monthly", "Monthly"], ["yearly", "Yearly"]];

function Faq() {
  return (
    <section className="section band" aria-labelledby="faq-title">
      <h2 id="faq-title">Questions</h2>
      <div className="faq">
        {faqs.map(({ q, a }) => (
          <details key={q}>
            <summary>{q}</summary>
            <p>{a}</p>
          </details>
        ))}
      </div>
    </section>
  );
}

function PlanCard({ plan, period }: { plan: Plan; period: Period }) {
  const year = yearly(plan);
  const people = plan.from ? ` for ${plan.from} people` : "";
  return (
    <li className="card plan">
      <div className="plan-top">
        <h3>{plan.name}</h3>
        {!plan.open && <span className="plan-tag">Coming soon</span>}
      </div>
      <p className="who">{plan.who}</p>
      {plan.price ? (
        <>
          <p className="price">{money(plan.price[period])}<span> / {plan.unit}</span></p>
          {plan.covers && <p className="covers">{plan.covers}</p>}
          <p className="fine">
            {period === "yearly" && year
              ? `${money(year.upfront)} paid once a year${people}. Saves ${money(year.saves)}.`
              : plan.from ? `${money(plan.price.monthly * plan.from)} a month${people}, paid monthly` : "Paid monthly"}
          </p>
        </>
      ) : (
        <p className="price price-later">Price to come</p>
      )}
      <p>{plan.text}</p>
      <ul className="ticks small">
        {plan.includes.map(i => <li key={i}>{i}</li>)}
      </ul>
      {plan.open
        ? <Link className="button primary tier-cta" to={planContact(plan, period)}>Get started with {plan.name}</Link>
        : <span className="plan-soon">Not open yet</span>}
    </li>
  );
}

export function Pricing() {
  const [period, setPeriod] = useState<Period>("monthly");
  return (
    <>
      <PageHead
        eyebrow="Pricing"
        title="One price."
        accent="Everything in it."
        lead="Lists, skip tracing, calls, texts, the map, AI campaigns and the CRM come together in every plan. Pick a plan and we arrange a meeting to set you up. These are draft launch prices and may change."
      />
      <section className="section" id="plans" aria-label="Plans">
        <fieldset className="period">
          <legend>How you pay</legend>
          {PERIODS.map(([id, label]) => (
            <label key={id}>
              <input type="radio" name="period" checked={period === id} onChange={() => setPeriod(id)} />
              <span>{label}</span>
            </label>
          ))}
        </fieldset>
        <ul className="grid four plans">
          {PLANS.map(p => <PlanCard key={p.id} plan={p} period={period} />)}
        </ul>
      </section>

      <section className="section band" id="credits">
        <h2>What a credit buys</h2>
        <p className="sub">Calling never uses credits. Unused monthly credits roll over, up to three months’ worth.</p>
        <dl className="price-list">
          {CREDIT_USES.map(([what, cost]) => <div key={what}><dt>{what}</dt><dd>{cost}</dd></div>)}
        </dl>
      </section>

      <section className="section band" id="extras">
        <h2>Extras, only when you need them</h2>
        <p className="sub">The same price whether you pay monthly or yearly. Credits you buy stay while your plan is active.</p>
        <dl className="price-list">
          {EXTRAS.map(e => <div key={e.name}><dt>{e.name}</dt><dd>{money(e.price)} <span>{e.per}</span></dd></div>)}
        </dl>
        <ul className="fine-list">
          <li>Unlimited calling is for one person on each seat, dialing one line at a time. Fair use is up to 3,000 minutes a month for each caller, and we may check that a seat is not shared or dialed by a robot.</li>
          <li>Texts are for people who agreed to hear from you. Your business must be registered before it can text.</li>
          <li>You can try everything free for 7 days at small limits.</li>
          <li>Clients and partners you share properties with are free.</li>
          <li>Working on lists on your own computer, including import, merge and skip tracing, uses no credits.</li>
          <li>Sales tax is settled before checkout opens.</li>
        </ul>
      </section>
      <Faq />
    </>
  );
}
