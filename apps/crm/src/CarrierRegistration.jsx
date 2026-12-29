import { useEffect, useRef, useState } from "react";
import { COMPANY_KINDS, mayAddCompany, onlyWords, registrationBody, registrationForm, registrationView, textsCode, wasTaken } from "./carrierRegistration.ts";
import { dialer } from "./remote/dialer.ts";
import { Badge, Button, Card, Field, Segmented, Select } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const CHECK_EVERY = 10_000;

/** Settings → Carrier registration: the owner registers the agency for texts, as an individual or a company (D268, D431). */
export function CarrierRegistration({ notify }) {
  const [carrier, setCarrier] = useState(null);
  const [problem, setProblem] = useState(null); // {text, state}: it is about where the registration stood, and goes when that changes
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(false); // details being changed, or a company taking over from an individual
  const view = carrier && registrationView(carrier);
  const waiting = Boolean(view?.waiting);
  const state = carrier?.state;
  const error = problem && problem.state === state ? problem.text : "";
  const standing = useRef(null);

  useEffect(() => {
    let live = true;
    const load = () =>
      dialer.carrier().then(
        answer => live && setCarrier(answer),
        reason => live && !waiting && setProblem({ text: reason?.message || "The registration could not be loaded." }),
      );
    load();
    const timer = waiting ? setInterval(load, CHECK_EVERY) : 0;
    return () => {
      live = false;
      clearInterval(timer);
    };
  }, [waiting]);
  useEffect(() => setEditing(false), [state]); // what was being changed was about where it stood before

  function edit(on) {
    setProblem(null);
    setEditing(on);
  }

  async function run(action, said) {
    setBusy(true);
    setProblem(null);
    try {
      const answer = await action();
      setCarrier(answer);
      setEditing(false);
      if (wasTaken(answer)) notify(said);
      else standing.current?.scrollIntoView({ block: "center" }); // why it was turned down stands above the long form
    } catch (reason) {
      // It may have gone through all the same, or stood elsewhere by now: show where it stands.
      const now = await dialer.carrier().catch(() => carrier);
      setCarrier(now);
      setProblem({ text: reason?.message || "That did not work. Try again.", state: now?.state });
    }
    setBusy(false);
  }

  const offerCompany = Boolean(carrier && mayAddCompany(carrier));
  const showForm = Boolean(carrier?.can_submit && (view.form || editing));
  return (
    <Card
      title="Carrier registration"
      subtitle="Register once with the phone carriers so your texts are delivered."
      action={view && <Badge tone={view.tone}>{view.badge}</Badge>}
    >
      {carrier?.practice && <p className="notice subtle">Practice: nothing is sent to the carriers and no text message arrives. The code is always 123456.</p>}
      {view && <p ref={standing} className="body-copy" role="status">{view.text}</p>}
      {error && !showForm && <p className="notice bad" role="alert">{error}</p>}
      {!carrier && !error && <SkeletonLines />}
      {carrier && !carrier.can_submit && <p className="muted">The agency&apos;s owner registers it.</p>}
      {carrier?.can_submit && (
        <>
          {carrier.code && !editing && <CodeForm code={carrier.code} busy={busy} run={run} onChange={() => edit(true)} />}
          {showForm && (
            <DetailsForm
              key={carrier.state}
              carrier={carrier}
              toCompany={carrier.moving || offerCompany}
              busy={busy}
              error={error}
              onSubmit={form => run(() => dialer.submitCarrier(registrationBody(carrier, form)), textsCode(carrier, form) ? "Submitted. Check your phone for the code." : "Submitted to the carriers")}
              onCancel={editing ? () => edit(false) : null}
            />
          )}
          {offerCompany && !editing && (
            <div className="carrier-company">
              <p className="body-copy">Do you have a company now? Register it to text from all of your numbers. Your texts keep working while the carriers check it.</p>
              <Button onClick={() => edit(true)}>Register a company</Button>
            </div>
          )}
        </>
      )}
    </Card>
  );
}

function CodeForm({ code, busy, run, onChange }) {
  return (
    <form
      className="carrier-code"
      onSubmit={event => {
        event.preventDefault();
        const typed = String(new FormData(event.currentTarget).get("code"));
        run(() => dialer.confirmCarrierCode(typed), "Your number is confirmed");
      }}
    >
      {code.failure && <p className="notice bad" role="alert">{code.failure}</p>}
      {code.sent_at && (
        <Field label={`Code sent to the number ending in ${code.to.slice(-4)}`} help="It works for 24 hours.">
          <input name="code" inputMode="numeric" autoComplete="one-time-code" maxLength={12} required />
        </Field>
      )}
      <div className="row">
        {code.sent_at && (
          <Button type="submit" variant="primary" disabled={busy}>
            Confirm
          </Button>
        )}
        <Button disabled={busy} onClick={() => run(() => dialer.resendCarrierCode(), "A new code is on its way")}>
          Send a new code
        </Button>
        <Button disabled={busy} onClick={onChange}>
          Change my details
        </Button>
      </div>
    </form>
  );
}

function DetailsForm({ carrier, toCompany, busy, error, onSubmit, onCancel }) {
  const [form, setForm] = useState(() => registrationForm(carrier, toCompany));
  const { individual, business, campaign } = form;
  const input = (name, label, props = {}, help) => (
    <Field label={label} help={help}>
      <input maxLength={200} required value={business[name]} onChange={event => setForm({ ...form, business: { ...business, [name]: event.target.value } })} {...props} />
    </Field>
  );
  // Until the owner writes their own, the box shows what the carriers will be told.
  const words = (name, label, help) => (
    <Field label={label} help={help}>
      <textarea maxLength={4000}
        rows={6}
        required
        value={campaign[name] ?? carrier.words[name].replaceAll("{agency}", business.display_name.trim() || "Your business")}
        onChange={event => setForm({ ...form, campaign: { ...campaign, [name]: event.target.value } })}
      />
    </Field>
  );
  const link = (name, label) => (
    <Field label={label}>
      <input maxLength={500} type="url" placeholder="https://" value={campaign[name] ?? ""} onChange={event => setForm({ ...form, campaign: { ...campaign, [name]: event.target.value } })} />
    </Field>
  );
  return (
    <form
      className="carrier-details"
      onSubmit={event => {
        event.preventDefault();
        onSubmit(form);
      }}
    >
      {!toCompany && (
        <Segmented
          label="Register as"
          value={individual ? "individual" : "company"}
          options={[
            { id: "individual", label: "An individual" },
            { id: "company", label: "A company" },
          ]}
          onChange={kind => setForm({ ...form, individual: kind === "individual" })}
        />
      )}
      {!onlyWords(carrier, form) && (
        <>
          <p className="muted">
            {individual
              ? "For someone without a company or an EIN. You text from one number, and you can register a company later."
              : "For a business with an EIN. You text from all of the agency's numbers."}
          </p>
          <div className="form-grid">
            {individual ? (
              <>
                {input("first_name", "First name", { autoComplete: "given-name" })}
                {input("last_name", "Last name", { autoComplete: "family-name" })}
              </>
            ) : (
              <>
                <Field label="Kind of business">
                  <Select value={business.entity_type} onChange={event => setForm({ ...form, business: { ...business, entity_type: event.target.value } })}>
                    {COMPANY_KINDS.map(([id, label]) => (
                      <option key={id} value={id}>
                        {label}
                      </option>
                    ))}
                  </Select>
                </Field>
                {input("ein", "EIN", { placeholder: "12-3456789", pattern: "\\d{2}-?\\d{7}", title: "Nine digits, like 12-3456789" })}
                {input("legal_name", "Legal name", { autoComplete: "organization" }, "Exactly as on the IRS letter.")}
              </>
            )}
            {input("display_name", "Name people know you by", { maxLength: 100 }, "The carriers are told your texts come from this name.")}
            {input("email", "Email", { type: "email", autoComplete: "email" })}
            {input("phone", individual ? "Your mobile" : "Business phone", { type: "tel", autoComplete: "tel", placeholder: "+1 (512) 555-0100" }, individual ? "A US or Canadian mobile. A code is texted to it." : undefined)}
            {input("street", "Street", { autoComplete: "address-line1" })}
            {input("city", "City", { autoComplete: "address-level2" })}
            {input("state", "State", { maxLength: 2, placeholder: "TX", autoComplete: "address-level1", pattern: "[A-Za-z]{2}", title: "Two letters, like TX" })}
            {input("postal_code", "ZIP code", { maxLength: 10, autoComplete: "postal-code" })}
            {input("website", "Website (optional)", { type: "url", required: false, placeholder: "https://" })}
          </div>
        </>
      )}
      <h3>How you text people</h3>
      <p className="muted">The carriers read this. Change anything that is not true for you.</p>
      <div className="form-grid">
        {words("description", "Who you text and why")}
        {words("message_flow", "How people agree to your texts")}
        {words("sample1", "An example text")}
        {words("sample2", "Another example")}
        {!individual && words("sample3", "A third example", "An offer or news, if you text those.")}
        {link("privacy_link", "Privacy policy (optional)")}
        {link("terms_link", "Terms (optional)")}
      </div>
      {error && <p className="notice bad" role="alert">{error}</p>}
      <div className="row">
        <Button type="submit" variant="primary" disabled={busy}>
          {busy ? "Submitting…" : textsCode(carrier, form) ? "Submit and text me the code" : "Submit to the carriers"}
        </Button>
        {onCancel && (
          <Button disabled={busy} onClick={onCancel}>
            Cancel
          </Button>
        )}
      </div>
    </form>
  );
}
