import { Fragment, useEffect, useState, type FormEvent, type MouseEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { NumberBuying } from "./NumberBuying.tsx";
import { NumberSearchForm, NumbersFound, type ForSale, type Found } from "./NumberSearch.tsx";
import { callsDone, callWords, eventWords, moveWords, numberPrice, numbersIncluded, numberState, orderTotal, phoneWords, searchQuery, usedBy, usedByAsk, type NumberCalls, type NumberEvent, type NumberSearch, type StaffNumber } from "@callerwhale/phone-numbers";
import { Loading } from "./ui.tsx";

type Sale = ForSale & { upfront_cost: string; monthly_cost: string };
type Held = { numbers: StaffNumber[]; free: string[]; free_unavailable?: boolean; free_resting?: number; simulated: boolean; health_days: number; history: NumberEvent[] };

/** Puts a row's menu under its button, right edges level; it stays with the page when that scrolls. */
const placeMenu = (event: MouseEvent<HTMLButtonElement>) => {
  const button = event.currentTarget.getBoundingClientRect(), menu = event.currentTarget.popoverTargetElement as HTMLElement;
  menu.style.top = `${button.bottom + window.scrollY + 6}px`;
  menu.style.right = `${document.documentElement.clientWidth - button.right}px`;
};

/** What a number did in a month and its calls, the newest first. No lead is named, and the other side is its last four digits. */
function CallsOfNumber({ auth, path, personName }: { auth: Auth; path: string; personName: (id: string) => string }) {
  const [found, setFound] = useState<NumberCalls | null>(null);
  const [problem, setProblem] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let live = true;
    gatewayCall(auth, "GET", path).then(answer => live && setFound(answer), reason => live && setProblem(reason.message));
    return () => { live = false; };
  }, [auth, path]);
  const older = async () => {
    setBusy(true); setProblem("");
    try { const next: NumberCalls = await gatewayCall(auth, "GET", `${path}?after=${found!.calls[found!.calls.length - 1].id}`); setFound({ ...found!, calls: [...found!.calls, ...next.calls], more: next.more }); }
    catch (reason) { setProblem(reason instanceof Error ? reason.message : "The older calls could not be loaded."); }
    setBusy(false);
  };
  return <div className="number-calls">
    {problem && <p role="alert">{problem}</p>}
    {!found ? !problem && <Loading rows={3}>Loading its calls…</Loading> : <>
      <p><strong>{callsDone(found)}</strong></p>
      {found.calls.length > 0 && <ol>{found.calls.map(call => <li key={call.id}>
        <time dateTime={call.at}>{new Date(call.at).toLocaleString([], { dateStyle: "medium", timeStyle: "short" })}</time>
        <span>{call.direction === "incoming" ? "From" : "To"} {call.other}</span>
        <span>{call.user_id ? personName(call.user_id) : "Nobody"}</span>
        <span className={call.result === "refused" ? "reviews-bad" : ""}>{callWords(call)}</span>
      </li>)}</ol>}
      {found.more && <button type="button" className="staff-text-button" disabled={busy} onClick={() => void older()}>{busy ? "Loading…" : "Show older calls"}</button>}
    </>}
  </div>;
}

/** An agency's phone numbers (D436): Caller Whale's staff buy them, say who uses each, and take them back. */
export function AgencyPhoneNumbers({ auth, org, canManage, owner, people, teams, plan, seats, agencies }: { auth: Auth; org: string; canManage: boolean; owner: string; people: any[]; teams: any[]; plan?: string; seats?: number; agencies: () => Promise<{ org_id: string; name: string; owner_name?: string; owner_email?: string }[]> }) {
  const path = `/api/v1/platform/agencies/${org}/phone-numbers`;
  const [held, setHeld] = useState<Held | null>(null);
  const [again, setAgain] = useState(0);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [sale, setSale] = useState<Found | null>(null);
  const [picked, setPicked] = useState<string[]>([]);
  const [free, setFree] = useState("");
  const [locking, setLocking] = useState("");
  const [reason, setReason] = useState("");
  const [moving, setMoving] = useState("");
  const [open, setOpen] = useState(""); // the number whose calls are shown
  const [others, setOthers] = useState<Awaited<ReturnType<typeof agencies>> | null>(null);
  const [target, setTarget] = useState("");
  const [allowed, setAllowed] = useState<number | null>(null); // what billing and staff say; else what the plan is known for

  useEffect(() => {
    let live = true;
    gatewayCall(auth, "GET", path).then(found => live && setHeld(found), reason => live && setMessage(reason.message));
    return () => { live = false; };
  }, [auth, path, again]);

  /** Runs a job and says how it went: `done`, or what the job itself answers in words. */
  const work = async (job: () => Promise<unknown>, done = "") => {
    setBusy(true); setMessage("");
    try { const said = await job(); setMessage(done || (typeof said === "string" ? said : "")); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "That could not be done."); }
    setAgain(n => n + 1); // also after an error: something may have changed
    setBusy(false);
  };
  const give = (phone: string, ask: object) => gatewayCall(auth, "PUT", `${path}/${encodeURIComponent(phone)}`, { user_id: owner, ...ask });
  const change = (number: StaffNumber, ask: Partial<StaffNumber>, done: string) => work(() => give(number.phone_number, { assigned_to: number.assigned_to || "", team_id: number.team_id || "", default: number.default, resting: number.resting, daily_limit: number.daily_limit, ...ask }), done);
  const use = (number: StaffNumber, value: string) => void change(number, usedByAsk(value), `${phoneWords(number.phone_number)} saved.`);
  const lock = (phone: string, on: boolean) => work(async () => { await gatewayCall(auth, "PUT", `${path}/${encodeURIComponent(phone)}/lock`, { on, reason: on ? reason : "" }); setLocking(""); setReason(""); }, on ? `${phoneWords(phone)} is locked. The owner was told why.` : `${phoneWords(phone)} is unlocked.`);
  const startMove = (phone: string) => { setLocking(""); setTarget(""); setMoving(phone); if (!others) void work(async () => { setOthers((await agencies()).filter(agency => agency.org_id !== org).sort((a, b) => (a.name || "").localeCompare(b.name || ""))); }); };
  const move = (phone: string) => work(async () => {
    const name = others?.find(agency => agency.org_id === target)?.name || "the other agency";
    const moved = await gatewayCall(auth, "POST", `${path}/${encodeURIComponent(phone)}/move`, { to_org: target });
    setMoving("");
    return moved.arrived ? `${phoneWords(phone)} moved to ${name}. Both owners were told.` : `${phoneWords(phone)} is on its way to ${name}, and both owners were told. The phone companies first take it off this agency's texting; then it moves by itself.`;
  });
  const find = (search: NumberSearch) => void work(async () => { setPicked([]); setSale(null); setSale({ search, ...await gatewayCall(auth, "GET", `/api/v1/platform/phone-numbers/for-sale?${searchQuery(search)}`) }); });
  const chosen = ((sale?.numbers || []) as Sale[]).filter(number => picked.includes(number.phone_number));
  const buy = () => {
    if (!confirm(`Buy ${chosen.length} ${chosen.length === 1 ? "number" : "numbers"} for this agency? Caller Whale pays ${orderTotal(chosen)}.`)) return;
    void work(async () => {
      const result = await gatewayCall(auth, "POST", path, { user_id: owner, phone_numbers: picked });
      setPicked([]); setSale(null);
      return result.pending ? "The phone company has not answered yet. The agency gets the numbers by itself once it does: don't buy them again." : `${result.bought.length} ${result.bought.length === 1 ? "number" : "numbers"} bought and given to the agency.${result.missed?.length ? ` Gone by then: ${result.missed.map(phoneWords).join(", ")}.` : ""}`;
    });
  };

  const included = allowed ?? numbersIncluded(plan, seats);
  const missing = held && included !== null ? included - held.numbers.length : 0;
  const personName = (id: string) => { const person = people.find(p => p.user_id === id); return person ? person.name || person.email : "Someone who left"; };
  return <div className="phone-numbers">
    <h3>Phone numbers</h3>
    <p className="muted">Calls are spread over the agency's numbers: a lead keeps the number they know, and a new one is called from a number near them that made the fewest calls today.</p>
    {held?.simulated && <p className="notice subtle">The phone service is in practice mode: nothing is really bought, and these numbers are not real.</p>}
    {message && <p className="notice" role="status">{message}</p>}
    {!held ? !message && <Loading kind="table">Loading the numbers…</Loading> : <>
      <p><strong>{held.numbers.length}</strong>{included !== null && included >= held.numbers.length ? ` of the ${included} it can have` : held.numbers.length === 1 ? " number" : " numbers"}{included !== null && included < held.numbers.length && <span className="muted"> · its plan comes with {included || "none"}</span>}{missing > 0 && <span className="muted"> · {missing} left for you to give or its owner to take</span>}</p>
      {held.numbers.length > 0 && <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Who calls from it</th><th>Last 24 hours</th><th>Answered, {held.health_days} days</th><th>Standing</th>{canManage && <th><span className="sr-only">Change</span></th>}</tr></thead><tbody>
        {held.numbers.map(number => {
          const state = numberState(number), value = usedBy(number);
          return <Fragment key={number.phone_number}><tr>
            <td className="phone-number">{phoneWords(number.phone_number)}{number.default && <small>Default</small>}<button type="button" className="staff-text-button" aria-expanded={open === number.phone_number} aria-label={`Calls of ${phoneWords(number.phone_number)}`} onClick={() => setOpen(open === number.phone_number ? "" : number.phone_number)}>{open === number.phone_number ? "Hide calls" : "Calls"}</button></td>
            <td>{canManage ? <select aria-label={`Who calls from ${phoneWords(number.phone_number)}`} value={value} disabled={busy} onChange={event => use(number, event.target.value)}>
              <option value="all">Everyone</option>
              {teams.map(team => <option key={team.team_id} value={`team:${team.team_id}`}>Team: {team.name}</option>)}
              {people.map(person => <option key={person.user_id} value={`person:${person.user_id}`}>{person.name || person.email}</option>)}
              {number.assigned_to && !people.some(person => person.user_id === number.assigned_to) && <option value={value}>Someone who left</option>}
            </select> : number.assigned_to ? personName(number.assigned_to) : number.team_id ? teams.find(team => team.team_id === number.team_id)?.name || "A team" : "Everyone"}</td>
            <td><span className="phone-limit">{number.calls_today} of {canManage ? <input key={number.daily_limit} type="number" min={1} max={1000} defaultValue={number.daily_limit} disabled={busy} aria-label={`Daily limit of ${phoneWords(number.phone_number)}`} title="Past this many calls in 24 hours, the other numbers go first"
              onKeyDown={event => { if (event.key === "Enter") event.currentTarget.blur(); if (event.key === "Escape") { event.currentTarget.value = String(number.daily_limit); event.currentTarget.blur(); } }}
              onBlur={event => { const limit = Number(event.target.value); if (!Number.isInteger(limit) || limit < 1 || limit > 1000) event.target.value = String(number.daily_limit); else if (limit !== number.daily_limit) void change(number, { daily_limit: limit }, `The daily limit of ${phoneWords(number.phone_number)} is saved.`); }} /> : number.daily_limit}</span></td>
            <td className="phone-answered">{number.calls ? `${Math.round(number.answered / number.calls * 100)}% of ${number.calls.toLocaleString()}` : "—"}</td>
            <td className={`phone-state${state.look ? " reviews-bad" : ""}`}>{state.words}{moveWords(number) && <small className="muted">{moveWords(number)}</small>}</td>
            {canManage && number.moving && <td />}
            {canManage && !number.moving && <td className="phone-change"><button type="button" className="phone-more" popoverTarget={`change-${number.phone_number}`} aria-label={`Change ${phoneWords(number.phone_number)}`} disabled={busy} onClick={placeMenu}><span aria-hidden="true">⋯</span></button>
              <div popover="auto" id={`change-${number.phone_number}`} className="phone-menu" onClick={event => event.currentTarget.hidePopover()}>
              {!number.default && <button type="button" className="phone-action" disabled={busy} onClick={() => void change(number, { default: true }, `${phoneWords(number.phone_number)} is the default.`)}>Make default</button>}
              <button type="button" className="phone-action" disabled={busy} onClick={() => void change(number, { resting: !number.resting }, number.resting ? "The number is in use again." : "The number rests: calls go out from the others.")}>{number.resting ? "Use again" : "Rest"}</button>
              {number.locked ? <button type="button" className="phone-action" disabled={busy} onClick={() => void lock(number.phone_number, false)}>Unlock</button>
                : <button type="button" className="phone-action danger" disabled={busy} onClick={() => { setMoving(""); setReason(""); setLocking(number.phone_number); }}>Lock…</button>}
              {!number.locked && !number.unpaid && !number.ends_at && <button type="button" className="phone-action" disabled={busy} onClick={() => startMove(number.phone_number)}>Move to another agency…</button>}
              <button type="button" className="phone-action danger" disabled={busy} onClick={() => { if (confirm(`Take ${phoneWords(number.phone_number)} back? The agency's leads who know it can no longer reach the agency on it. Caller Whale keeps paying for it.`)) void work(() => gatewayCall(auth, "DELETE", `${path}/${encodeURIComponent(number.phone_number)}`), `${phoneWords(number.phone_number)} was taken back.`); }}>Take back</button>
            </div></td>}
          </tr>
          {open === number.phone_number && <tr className="row-edit"><td colSpan={6}><CallsOfNumber auth={auth} path={`${path}/${encodeURIComponent(number.phone_number)}/calls`} personName={personName} /></td></tr>}
          {locking === number.phone_number && <tr className="row-edit"><td colSpan={6}><form className="row-edit-form phone-lock" onSubmit={event => { event.preventDefault(); void lock(number.phone_number, true); }}>
            <label><span>Why is {phoneWords(number.phone_number)} locked? The owner reads this.</span><input value={reason} onChange={event => setReason(event.target.value)} maxLength={300} required autoFocus /></label>
            <button type="submit" className="button primary" disabled={busy || !reason.trim()}>Lock it</button><button type="button" className="staff-text-button" onClick={() => setLocking("")}>Cancel</button>
            <small className="muted">No call or text goes out from it until staff unlock it. What comes in still arrives.</small>
          </form></td></tr>}
          {moving === number.phone_number && others && <tr className="row-edit"><td colSpan={6}><form className="row-edit-form phone-lock" onSubmit={event => { event.preventDefault(); void move(number.phone_number); }}>
            <label><span>Which agency gets {phoneWords(number.phone_number)}?</span><select value={target} onChange={event => setTarget(event.target.value)} required autoFocus><option value="">Choose an agency</option>{others.map(agency => <option key={agency.org_id} value={agency.org_id}>{agency.name || "Unnamed agency"}{agency.owner_name || agency.owner_email ? ` (${agency.owner_name || agency.owner_email})` : ""}</option>)}</select></label>
            <button type="submit" className="button primary" disabled={busy || !target}>Move it</button><button type="button" className="staff-text-button" onClick={() => setMoving("")}>Cancel</button>
            <small className="muted">Its calls and texts go to that agency from then on. The leads, calls and messages of this agency stay here.</small>
          </form></td></tr>}</Fragment>;
        })}
      </tbody></table></div>}
      {canManage && <>
        {held.free_unavailable ? <p className="muted">The phone company did not say which numbers no agency has.</p> : held.free.length > 0 && <form className="phone-add" onSubmit={event => { event.preventDefault(); void work(async () => { await give(free, {}); setFree(""); }, `${phoneWords(free)} was given to the agency.`); }}>
          <label><span>Give a number no agency has</span><select value={free} onChange={event => setFree(event.target.value)}><option value="">Choose one of {held.free.length}</option>{held.free.map(phone => <option key={phone} value={phone}>{phoneWords(phone)}</option>)}</select></label>
          <button type="submit" className="button raised" disabled={busy || !free}>Give it</button>
        </form>}
        {Boolean(held.free_resting) && <p className="muted">{held.free_resting === 1 ? "1 more number rests" : `${held.free_resting} more numbers rest`}: another agency had {held.free_resting === 1 ? "it" : "them"} in the last 90 days.</p>}
        <h3 className="number-search-title">Buy new numbers</h3>
        <NumberSearchForm busy={busy} onFind={find} />
        {sale && <NumbersFound found={sale} busy={busy} legend="For sale: pick the ones to buy" picked={picked} setPicked={setPicked} about={number => `${number.place ? `${number.place} · ` : ""}${numberPrice(number)}`}>
          <button type="button" className="button primary" disabled={!picked.length} onClick={buy}>{picked.length ? `Buy ${picked.length}: ${orderTotal(chosen)}` : "Buy"}</button>
        </NumbersFound>}
      </>}
      <NumberBuying auth={auth} org={org} canManage={canManage} onIncluded={setAllowed} />
      {held.history.length > 0 && <details><summary>What was done with its numbers</summary><ol className="access-history-list">{held.history.map((entry, at) => <li key={at}><time>{new Date(entry.at).toLocaleString()}</time><span>{eventWords(entry)}</span></li>)}</ol></details>}
    </>}
  </div>;
}
