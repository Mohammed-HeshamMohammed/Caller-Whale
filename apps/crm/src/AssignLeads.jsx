import { useEffect, useMemo, useState } from "react";
import { api } from "./remote/api.ts";
import { useCrm } from "./context.jsx";
import { LEAD_STAGES } from "./data.ts";
import { NumberChoice, showNumber } from "./PhoneNumbers.jsx";
import { Button, Checkbox, Field, Modal, Select } from "./ui.jsx";

const number = n => Number(n).toLocaleString();
const leads = n => `${number(n)} ${n === 1 ? "lead" : "leads"}`;

/** Gives many leads at once, on the server: the picked leads, or every lead matching a filter (or N of them, in order or at random),
 * to one person or shared evenly between several, or back to the pool. "Held by" offers only who holds matching leads, with how
 * many, so a filter that matches nothing shows before anything is chosen. Only the people the viewer manages can receive them (the
 * server checks it again). */
export function AssignLeadsDialog({ state, picked = [], stage = "", onClose, notify }) {
  const crm = useCrm();
  const me = state.remote?.user?.id || "";
  const targets = useMemo(() => state.remote?.assignTargets || [], [state.remote?.assignTargets]);
  const lists = (state.datasets || []).filter(item => item.id);
  const [scope, setScope] = useState(picked.length ? "picked" : "filter");
  // "open": every stage but Closed (the usual case: closed leads are rarely handed out again); "": any stage; else one stage.
  const [filterStage, setFilterStage] = useState(stage || "open");
  const [list, setList] = useState("");
  const [phone, setPhone] = useState(false);
  const [who, setWho] = useState(null); // null until the holders are counted: then the likeliest choice
  const [howMany, setHowMany] = useState("");
  const [random, setRandom] = useState(false);
  const [to, setTo] = useState([]);
  const [mode, setMode] = useState("give"); // give: to the people picked; pool: taken back, held by nobody
  const unassign = mode === "pool";
  const [numbers, setNumbers] = useState(""); // what the agents who get them see of the phone numbers
  const [find, setFind] = useState("");
  const [run, setRun] = useState(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [total, setTotal] = useState(0); // how many the run will give, for "120 of 300"
  // Who holds the leads matching the filters, and how many each (null: still counting; undefined: the count failed).
  const [holders, setHolders] = useState(null);

  useEffect(() => {
    if (scope !== "filter") return;
    let live = true;
    setHolders(null);
    const open = filterStage === "open";
    api.assignHolders({ stage: open ? "" : filterStage, project: list, open, phone }).then(
      found => live && setHolders(found.holders || []),
      () => live && setHolders(undefined),
    );
    return () => {
      live = false;
    };
  }, [scope, filterStage, list, phone]);

  const counted = Array.isArray(holders);
  const all = counted ? holders.reduce((sum, h) => sum + h.count, 0) : 0;
  const pool = counted ? holders.find(h => !h.user_id)?.count || 0 : 0;
  const people = useMemo(() => (Array.isArray(holders) ? holders.filter(h => h.user_id) : []), [holders]);
  // "Held by" picks itself on the first count, and again when the filters leave the current choice holding none (while others hold
  // some): the pool if it has leads, the one person who holds them all (often the person giving them), or anyone.
  useEffect(() => {
    if (!counted) return;
    const now = who === "anyone" ? all : who === "unassigned" ? pool : people.find(h => h.user_id === who)?.count || 0;
    if (who !== null && (now > 0 || all === 0)) return;
    setWho(pool > 0 ? "unassigned" : people.length === 1 ? people[0].user_id : "anyone");
  }, [counted, who, all, pool, people]);
  const held = who ?? "anyone";
  const matching = !counted ? null : held === "anyone" ? all : held === "unassigned" ? pool : people.find(h => h.user_id === held)?.count || 0;
  const heldName = held === "anyone" || held === "unassigned" ? "" : people.find(h => h.user_id === held)?.name || targets.find(t => t.user_id === held)?.name || "";

  useEffect(() => {
    if (!run || run.status !== "running") return;
    const timer = setTimeout(() => api.assignment(run.id).then(setRun, () => undefined), 800);
    return () => clearTimeout(timer);
  }, [run]);
  useEffect(() => {
    if (run && run.status !== "running") crm?.dispatch({ type: "REFRESH_COUNTS" });
    if (run?.status === "done") notify?.(`${leads(Number(run.assigned))} given`);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- tell once when the run finishes, not on every new notify
  }, [run?.status]);

  // Who can receive them: everyone the viewer manages. The one person whose leads these are is shown but can't be picked: giving
  // them their own leads changes nothing.
  const holderOf = person => scope === "filter" && held === person.user_id;
  const receivers = targets.filter(person => !holderOf(person));
  const shown = find.trim() ? targets.filter(person => person.name.toLowerCase().includes(find.trim().toLowerCase())) : targets;
  const poolAllowed = scope === "picked" || held !== "unassigned";
  // How many of the matching leads a person holds: only meaningful when they come from anyone (else they are all one holder's).
  const holds = id => (scope === "filter" && held === "anyone" ? people.find(h => h.user_id === id)?.count || 0 : 0);
  useEffect(() => {
    setTo(current => current.filter(id => receivers.some(person => person.user_id === id)));
    if (!poolAllowed) setMode("give");
  // eslint-disable-next-line react-hooks/exhaustive-deps -- only when the holder changes
  }, [held, scope]);

  const limit = howMany ? Number(howMany) : 0;
  const giving = scope === "picked" ? picked.length : matching === null ? null : limit ? Math.min(limit, matching) : matching;
  const share = useMemo(() => {
    if (!giving || unassign || to.length === 0) return "";
    if (to.length === 1) return `${leads(giving)} to ${targets.find(t => t.user_id === to[0])?.name || "them"}.`;
    const each = Math.floor(giving / to.length), extra = giving % to.length;
    if (to.length <= 4) return `${number(giving)} leads shared: ${to.map((id, i) => `${targets.find(t => t.user_id === id)?.name || "Member"} ${number(each + (i < extra ? 1 : 0))}`).join(", ")}.`;
    return extra ? `${number(giving)} leads shared: ${number(each + 1)} to ${extra} of them and ${number(each)} to the other ${to.length - extra}.` : `${number(giving)} leads shared: ${number(each)} to each of the ${to.length}.`;
  }, [giving, unassign, to, targets]);
  const blocked = (!unassign && to.length === 0) ? (poolAllowed ? "Pick at least one person, or choose Take them back." : "Pick at least one person.") : giving === 0 ? "No leads match. Change the filters or who holds them." : giving === null && scope === "filter" ? "Counting…" : "";

  const submit = async event => {
    event.preventDefault();
    if (blocked || busy) return;
    setError("");
    setBusy(true);
    const open = filterStage === "open";
    const selection = scope === "picked" ? { ids: picked, random } : { stage: open ? "" : filterStage, open, phone, project_id: list, assignee: held === "anyone" ? "" : held, random };
    setTotal(giving ?? 0);
    try {
      setRun(await api.startAssignment({ selection, to: unassign ? [] : to, limit: scope === "filter" ? limit : 0, show_number: unassign ? null : showNumber(numbers) }));
    } catch (cause) {
      setError(cause?.message || "The leads could not be given.");
    }
    setBusy(false);
  };
  const nameOf = id => targets.find(item => item.user_id === id)?.name || "Member";
  const label = person => `${person.name}${person.user_id === me ? " (you)" : ""}`;

  return (
    <Modal title="Give leads" onClose={onClose}>
      {run ? (
        <div className="assign-progress" role="status" aria-live="polite">
          <p>
            {run.status === "running" ? "Giving leads… " : run.status === "done" ? "Done. " : "Stopped. "}
            <strong>{number(run.assigned)}</strong>
            {run.status === "running" && total > 0 ? ` of ${number(total)}` : ""} {run.assigned === 1 && run.status !== "running" ? "lead" : "leads"} given
            {unassign ? " back: nobody holds them now" : ` to ${to.map(nameOf).join(", ")}`}.
          </p>
          {run.status === "running" && <p className="muted">You can close this window: the leads keep being given.</p>}
          {run.error && <p className="notice bad">{run.error}</p>}
          <div className="row">
            <Button variant="primary" onClick={onClose}>
              Close
            </Button>
          </div>
        </div>
      ) : (
        <form className="assign-form" onSubmit={submit}>
          {picked.length > 0 && (
            <Field label="Which leads">
              <Select aria-label="Which leads" value={scope} onChange={event => setScope(event.target.value)}>
                <option value="picked">The {number(picked.length)} selected</option>
                <option value="filter">Leads matching a filter</option>
              </Select>
            </Field>
          )}
          {scope === "filter" && (
            <section className="assign-step" aria-labelledby="assign-which">
              <h3 id="assign-which">Which leads</h3>
              <div className="assign-grid">
                {lists.length > 0 && (
                  <Field label="From list">
                    <Select aria-label="From list" value={list} onChange={event => setList(event.target.value)}>
                      <option value="">Any list</option>
                      {lists.map(item => (
                        <option key={item.id} value={item.id}>
                          {item.name}
                        </option>
                      ))}
                    </Select>
                  </Field>
                )}
                <Field label="Stage">
                  <Select aria-label="Stage" value={filterStage} onChange={event => setFilterStage(event.target.value)}>
                    <option value="open">Any stage but Closed</option>
                    <option value="">Any stage, Closed too</option>
                    {LEAD_STAGES.map(item => (
                      <option key={item} value={item}>
                        {item}
                      </option>
                    ))}
                  </Select>
                </Field>
                <Field label="Held by">
                  <Select aria-label="Held by" value={held} disabled={!counted} onChange={event => setWho(event.target.value)}>
                    {!counted && <option value={held}>{holders === null ? "Counting…" : "Could not count"}</option>}
                    {counted && <option value="anyone">Anyone ({number(all)})</option>}
                    {counted && (pool > 0 || held === "unassigned") && <option value="unassigned">Nobody yet, the pool ({number(pool)})</option>}
                    {counted && people.map(person => <option key={person.user_id} value={person.user_id}>{label(person)} ({number(person.count)})</option>)}
                    {counted && held !== "anyone" && held !== "unassigned" && !people.some(h => h.user_id === held) && <option value={held}>{heldName || "Someone"} (0)</option>}
                  </Select>
                </Field>
                <Field label="How many" help={matching ? (limit > matching ? `Only ${leads(matching)} match, so all of them are given.` : "Leave empty for all of them.") : " "}>
                  <input maxLength={7} inputMode="numeric" value={howMany} placeholder={matching ? `All ${number(matching)}` : "All"} onChange={event => setHowMany(event.target.value.replace(/\D/g, "").replace(/^0+/, ""))} />
                </Field>
              </div>
              <div className="assign-switches">
                <Checkbox label="Only leads with a phone number" checked={phone} onChange={event => setPhone(event.target.checked)} />
                <Checkbox label="Pick them at random" checked={random} onChange={event => setRandom(event.target.checked)} />
              </div>
              <p className="muted assign-note" role="status" aria-live="polite">
                {holders === null
                  ? "Counting the leads that match…"
                  : holders === undefined
                    ? "The leads could not be counted. You can still give them."
                    : matching === 0
                      ? all === 0
                        ? "No leads match these filters. Change the list, the stage or the phone switch."
                        : `${heldName || (held === "unassigned" ? "The pool" : "Nobody")} holds none of these. Choose another in Held by.`
                      : `${matching === 1 ? "1 lead matches" : `${number(matching)} leads match`}.${random ? " A different random set is picked each time." : " Without random, the same leads come first each time."}`}
              </p>
            </section>
          )}
          {scope === "picked" && <Checkbox label="Share them in a random order" checked={random} onChange={event => setRandom(event.target.checked)} />}
          <fieldset className="assign-step assign-targets">
            <legend>What to do with them</legend>
            <div className="assign-choices" role="radiogroup" aria-label="What to do with them">
              <label className={mode === "give" ? "assign-choice is-on" : "assign-choice"}>
                <input type="radio" name="assign-mode" checked={mode === "give"} onChange={() => setMode("give")} />
                <span>
                  <strong>Give them to people</strong>
                  <small>Pick one person, or several to share them evenly, one each in turn. Open tasks on those leads move to whoever gets the lead.</small>
                </span>
              </label>
              <label className={[poolAllowed ? "" : "is-disabled", mode === "pool" ? "is-on" : "", "assign-choice"].filter(Boolean).join(" ")}>
                <input type="radio" name="assign-mode" disabled={!poolAllowed} checked={mode === "pool"} onChange={() => { setMode("pool"); setTo([]); }} />
                <span>
                  <strong>Take them back</strong>
                  <small>
                    {!poolAllowed
                      ? "These leads are already in the pool: nobody holds them."
                      : `${heldName ? `Taken from ${held === me ? "you" : heldName}` : scope === "picked" ? "Taken from whoever holds each one" : "Taken from whoever holds them"} and left in the pool, held by nobody, ready to give out later.`}
                  </small>
                </span>
              </label>
            </div>
            <div className={mode === "give" ? "assign-people-area" : "assign-people-area is-off"} aria-disabled={mode !== "give"} inert={mode !== "give"}>
                {targets.length > 8 && (
                  <div className="assign-find">
                    <input maxLength={100} type="search" placeholder="Find a person" aria-label="Find a person" value={find} onChange={event => setFind(event.target.value)} />
                    <button type="button" className="text-button" onClick={() => setTo(to.length === receivers.length ? [] : receivers.map(p => p.user_id))}>
                      {to.length === receivers.length ? "Clear all" : `Pick all ${receivers.length}`}
                    </button>
                  </div>
                )}
                {targets.length === 0 && <p className="muted">There is nobody you can give leads to yet. People you manage show here.</p>}
                <div className="assign-people">
                  {shown.map(person => {
                    const theirs = holderOf(person);
                    const count = holds(person.user_id);
                    // Every row keeps its second line, empty or not, so picking a holder doesn't make the list jump.
                    const note = theirs ? (person.user_id === me ? "Your leads: pick someone else" : "Their leads now: pick someone else") : count ? `Holds ${number(count)} of these now` : "\u00a0";
                    return (
                      <Checkbox
                        key={person.user_id}
                        disabled={theirs}
                        label={<span className="assign-person">{label(person)}<small>{note}</small></span>}
                        checked={to.includes(person.user_id)}
                        onChange={event => setTo(event.target.checked ? [...to, person.user_id] : to.filter(id => id !== person.user_id))}
                      />
                    );
                  })}
                </div>
                {find.trim() && shown.length === 0 && <p className="muted">Nobody matches "{find.trim()}".</p>}
            </div>
          </fieldset>
          <NumberChoice value={unassign ? "" : numbers} onChange={setNumbers} unchosen="As it is on each lead now" disabled={unassign} />
          <div className="row assign-actions">
            <Button variant="primary" type="submit" disabled={Boolean(blocked) || busy}>
              {busy ? "Starting…" : unassign ? (giving ? `Take back ${leads(giving)}` : "Take them back") : giving ? `Give ${leads(giving)}` : "Give leads"}
            </Button>
            <Button type="button" onClick={onClose}>
              Cancel
            </Button>
            {/* One spot for what will happen, what's missing or what went wrong: each replaces the other, so the window keeps its size. */}
            <p className={error ? "assign-status is-bad" : blocked ? "assign-status muted" : "assign-status"} role={error ? "alert" : "status"} aria-live="polite">
              {error || blocked || (unassign ? (giving > 0 ? `${leads(giving)} will be taken back and held by nobody.` : "") : share)}
            </p>
          </div>
        </form>
      )}
    </Modal>
  );
}
