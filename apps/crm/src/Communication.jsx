import { useEffect, useState } from "react";
import { Phone } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { registrationView } from "./carrierRegistration.ts";
import { api } from "./remote/api.ts";
import { dialer, dialerBase } from "./remote/dialer.ts";
import { Badge, Button, Card, Checkbox, Field, Select, formatPhone } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const clock = hour => new Date(2000, 0, 1, hour).toLocaleTimeString("en-US", { hour: "numeric" });
const range = (from, until) => Array.from({ length: until - from + 1 }, (_, i) => from + i);
const KEEP = [30, 90, 180, 365, 730, 1825];
const keepWords = days => (days % 365 === 0 ? (days === 365 ? "1 year" : `${days / 365} years`) : `${days} days`);

/** Asks once when the page opens; `set` puts in what was saved. */
function useAnswer(ask) {
  const [answer, setAnswer] = useState(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    ask().then(value => live && setAnswer(value), reason => live && setError(reason?.message || "This could not be loaded."));
    return () => {
      live = false;
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps -- asked once, when the card appears
  }, []);
  return { answer, error, set: setAnswer };
}

/** Runs one change at a time and says what happened. */
function useSaver(notify) {
  const [busy, setBusy] = useState(false);
  const save = async (change, said) => {
    if (busy) return false;
    setBusy(true);
    let done = true;
    try {
      await change();
      notify(said);
    } catch (reason) {
      done = false;
      notify("That could not be changed: " + (reason?.message || "try again"));
    }
    setBusy(false);
    return done;
  };
  return [busy, save];
}

/** Settings → Communication: how the agency calls, texts and emails its leads. The owner and admins. */
export function Communication({ notify }) {
  const phone = Boolean(dialerBase());
  return (
    <div className="two-columns communication">
      {phone && <CallSettings notify={notify} />}
      {phone && <TextSettings notify={notify} />}
      <EmailSettings notify={notify} />
      <EmailDomains notify={notify} />
      {!phone && <Card title="Calls and texts"><p className="body-copy">This app is not connected to the phone service, so it cannot call or text.</p></Card>}
    </div>
  );
}

function CallSettings({ notify }) {
  const { state, navigate } = useCrm();
  const { answer: phone, error, set } = useAnswer(() => dialer.phoneSettings());
  const { answer: numbers } = useAnswer(() => dialer.numbers());
  const [busy, save] = useSaver(notify);
  const change = async (call, next, said) => (await save(call, said)) && set({ ...phone, ...next });
  const calling = (numbers || []).filter(item => item.calls);
  const hours = (from, until) =>
    change(() => dialer.saveTextSettings({ contact_from: from, contact_until: until }), { contact_from: from, contact_until: until }, `Leads are called and texted from ${clock(from)} to ${clock(until)}, their time`);
  return (
    <Card title="Calls" subtitle="Calls go out through Telnyx." action={phone && <Badge tone={phone.practice ? "peach" : calling.length ? "good" : ""}>{phone.practice ? "Practice calls" : calling.length ? "Ready" : "No number yet"}</Badge>}>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!phone && !error && <SkeletonLines />}
      {phone && (
        <div className="settings-form">
          <div>
            <strong className="settings-label">Your numbers</strong>
            {calling.length ? (
              <p className="body-copy">{calling.map(item => formatPhone(item.phone_number)).join(", ")}</p>
            ) : (
              <p className="body-copy">{numbers ? "Your agency has no number for calls yet." : "Loading…"}</p>
            )}
            <Button icon={Phone} onClick={() => navigate("settings/numbers")}>Get, assign or move numbers</Button>
          </div>
          <div className="settings-pair">
            <Field label="Call and text leads from">
              <Select aria-label="From" value={phone.contact_from} disabled={busy} onChange={event => hours(Number(event.target.value), Math.max(phone.contact_until, Number(event.target.value) + 1))}>
                {range(8, 20).map(hour => (
                  <option key={hour} value={hour}>
                    {clock(hour)}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="until">
              <Select aria-label="Until" value={phone.contact_until} disabled={busy} onChange={event => hours(Math.min(phone.contact_from, Number(event.target.value) - 1), Number(event.target.value))}>
                {range(9, 21).map(hour => (
                  <option key={hour} value={hour}>
                    {clock(hour)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <p className="muted">By the clock where the lead lives. Stricter state laws always apply.</p>
          <Checkbox
            label="Call each lead from your number nearest them"
            checked={phone.local_presence}
            disabled={busy}
            onChange={event => {
              const on = event.target.checked;
              change(() => dialer.saveTextSettings({ local_presence: on }), { local_presence: on }, on ? "Leads are called from your nearest number" : "Leads are called from the caller's own number");
            }}
          />
          <Checkbox
            label="Record every call"
            checked={phone.record}
            disabled={busy}
            onChange={event => {
              const on = event.target.checked;
              change(() => dialer.setRecording(on), { record: on }, on ? "Calls are recorded from the next one on" : "Recording everyone's calls is off");
            }}
          />
          {!phone.record &&
            (state.remote.teams || []).map(team => (
              <Checkbox
                key={team.id}
                label={`Record ${team.name}'s calls`}
                checked={phone.record_team_ids.includes(team.id)}
                disabled={busy}
                onChange={event => {
                  const on = event.target.checked;
                  const teams = on ? [...phone.record_team_ids, team.id] : phone.record_team_ids.filter(id => id !== team.id);
                  change(() => dialer.setRecording(on, team.id), { record_team_ids: teams }, `${team.name}'s calls are ${on ? "recorded from the next one on" : "no longer recorded"}`);
                }}
              />
            ))}
          {(phone.record || phone.record_team_ids.length > 0) && <p className="notice subtle">Some states require everyone on the call to agree to being recorded. Your callers must say so at the start.</p>}
          <Field label="Keep recordings and captions for">
            <Select
              aria-label="Keep recordings and captions for"
              value={phone.keep_days ?? ""}
              disabled={busy}
              onChange={event => {
                const days = event.target.value ? Number(event.target.value) : null;
                change(() => dialer.setCallKeep(days), { keep_days: days }, days ? `Recordings and captions are kept for ${keepWords(days)}` : "Recordings and captions are kept until you delete them");
              }}
            >
              <option value="">Always</option>
              {[...new Set([...KEEP, ...(phone.keep_days ? [phone.keep_days] : [])])].sort((a, b) => a - b).map(days => (
                <option key={days} value={days}>
                  {keepWords(days)}
                </option>
              ))}
            </Select>
          </Field>
        </div>
      )}
    </Card>
  );
}

function TextSettings({ notify }) {
  const { navigate } = useCrm();
  const { answer: carrier, error } = useAnswer(() => dialer.carrier());
  const { answer: phone, set } = useAnswer(() => dialer.phoneSettings());
  const [busy, save] = useSaver(notify);
  const view = carrier && registrationView(carrier);
  return (
    <Card title="Texts" subtitle="Texts go out through Telnyx, from registered senders only." action={view && <Badge tone={view.tone}>{view.badge}</Badge>}>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!view && !error && <SkeletonLines />}
      <div className="settings-form">
        {view && <p className="body-copy">{view.text}</p>}
        <div className="row">
          <Button onClick={() => navigate("settings/carrier")}>Open Carrier registration</Button>
        </div>
        {phone && (
          <WaitForm
            key={phone.wait_minutes}
            label="Minutes a text may wait for an answer before the team's leads are told"
            minutes={phone.wait_minutes}
            min={1}
            busy={busy}
            onSave={async minutes => (await save(() => dialer.saveTextSettings({ wait_minutes: minutes }), `The team's leads are told after ${minutes} minutes`)) && set({ ...phone, wait_minutes: minutes })}
          />
        )}
      </div>
    </Card>
  );
}

function WaitForm({ label, minutes, min, busy, onSave }) {
  const [value, setValue] = useState(String(minutes));
  return (
    <form
      className="settings-inline"
      onSubmit={event => {
        event.preventDefault();
        onSave(Number(value));
      }}
    >
      <Field label={label}>
        <input type="number" min={min} max="1440" required value={value} onChange={event => setValue(event.target.value)} />
      </Field>
      <Button type="submit" disabled={busy || Number(value) === minutes}>
        Save
      </Button>
    </form>
  );
}

function EmailSettings({ notify }) {
  const { answer: email, error, set } = useAnswer(() => api.emailSettings());
  const [address, setAddress] = useState(null);
  const [busy, save] = useSaver(notify);
  const shown = address ?? email?.postal_address ?? "";
  return (
    <Card title="Email" subtitle="The address every email to a lead must carry, and how long a reply may wait." action={email && <Badge tone={email.set_up ? "good" : ""}>{email.set_up ? "Ready" : "Not open yet"}</Badge>}>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!email && !error && <SkeletonLines />}
      {email && (
        <div className="settings-form">
          {!email.set_up && <p className="notice subtle">Caller Whale has not opened email to leads yet. What you save here is used as soon as it does.</p>}
          <form
            className="settings-form"
            onSubmit={async event => {
              event.preventDefault();
              await save(async () => set(await api.saveEmailSettings({ postal_address: shown.trim() })), "The postal address is saved");
              setAddress(null);
            }}
          >
            <Field label="Your business's postal address" help="United States law asks for it at the end of every business email.">
              <textarea rows={2} minLength={10} maxLength={300} required value={shown} onChange={event => setAddress(event.target.value)} />
            </Field>
            <div className="row">
              <Button type="submit" disabled={busy || shown.trim() === email.postal_address}>
                Save address
              </Button>
            </div>
          </form>
          <WaitForm
            key={email.wait_minutes}
            label="Minutes an email may wait for an answer before the team's leads are told"
            minutes={email.wait_minutes}
            min={5}
            busy={busy}
            onSave={minutes => save(async () => set(await api.saveEmailSettings({ wait_minutes: minutes })), `The team's leads are told after ${minutes} minutes`)}
          />
        </div>
      )}
    </Card>
  );
}

const DOMAIN_STATES = { verified: ["Ready", "good"], pending: ["Waiting for its records", "peach"], failed: ["Not confirmed", "danger"] };

function EmailDomains({ notify }) {
  const { answer: domains, error, set } = useAnswer(() => api.emailDomains());
  const { answer: email } = useAnswer(() => api.emailSettings());
  const [domain, setDomain] = useState("");
  const [busy, save] = useSaver(notify);
  if (!domains && !error) return null;
  const own = domains?.some(item => !item.client_id);
  return (
    <Card title="Sending domain" subtitle="Emails to leads come from your own address, like team@mail.youragency.com.">
      {error && <p className="notice bad" role="alert">{error}</p>}
      <div className="settings-form">
        {(domains || []).map(item => {
          const [words, tone] = DOMAIN_STATES[item.status] || DOMAIN_STATES.pending;
          return (
            <div key={item.id} className="email-domain">
              <div className="list-row">
                <div>
                  <strong>
                    {item.from_local}@{item.domain}
                  </strong>
                </div>
                <Badge tone={tone}>{words}</Badge>
                {item.status !== "verified" && email?.set_up && (
                  <Button
                    disabled={busy}
                    onClick={() =>
                      save(async () => {
                        const checked = await api.checkEmailDomain(item.id);
                        set(domains.map(one => (one.id === item.id ? { ...one, ...checked } : one)));
                      }, "Checked")
                    }
                  >
                    Check again
                  </Button>
                )}
              </div>
              {item.status !== "verified" && (
                <>
                  <p className="muted">Add these records where you manage {item.domain}:</p>
                  <ul className="dns-records">
                    {item.records.map(record => (
                      <li key={record.type + record.name + record.value}>
                        <Badge>{record.type}</Badge>
                        <code>{record.name}</code>
                        <code>{record.value}</code>
                      </li>
                    ))}
                  </ul>
                </>
              )}
            </div>
          );
        })}
        {!domains?.length && !email?.set_up && <p className="body-copy">You can add your domain here once Caller Whale opens email to leads.</p>}
        {!own && email?.set_up && (
          <form
            className="settings-inline"
            onSubmit={async event => {
              event.preventDefault();
              const added = await save(async () => set([...(domains || []), await api.addEmailDomain({ domain: domain.trim().toLowerCase() })]), "The domain is added. Now add its records.");
              if (added) setDomain("");
            }}
          >
            <Field label="Your domain">
              <input maxLength={200} value={domain} placeholder="mail.youragency.com" required onChange={event => setDomain(event.target.value)} />
            </Field>
            <Button type="submit" disabled={busy}>
              Add
            </Button>
          </form>
        )}
      </div>
    </Card>
  );
}
