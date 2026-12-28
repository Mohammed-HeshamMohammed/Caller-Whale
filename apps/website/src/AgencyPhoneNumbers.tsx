import { useEffect, useState, type FormEvent, type MouseEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { HISTORY_WORDS, numbersIncluded, numberState, orderTotal, phoneWords, type StaffNumber } from "./staff-numbers.ts";

type Sale = { phone_number: string; place: string; upfront_cost: string; monthly_cost: string };
type Held = { numbers: StaffNumber[]; free: string[]; free_unavailable?: boolean; simulated: boolean; health_days: number; history: { at: string; phone_number: string; action: string; staff: string }[] };

/** Puts a row's menu under its button, right edges level; it stays with the page when that scrolls. */
const placeMenu = (event: MouseEvent<HTMLButtonElement>) => {
  const button = event.currentTarget.getBoundingClientRect(), menu = event.currentTarget.popoverTargetElement as HTMLElement;
  menu.style.top = `${button.bottom + window.scrollY + 6}px`;
  menu.style.right = `${document.documentElement.clientWidth - button.right}px`;
};

/** An agency's phone numbers (D436): Caller Whale's staff buy them, say who uses each, and take them back. */
export function AgencyPhoneNumbers({ auth, org, canManage, owner, people, teams, plan, seats }: { auth: Auth; org: string; canManage: boolean; owner: string; people: any[]; teams: any[]; plan?: string; seats?: number }) {
  const path = `/api/v1/platform/agencies/${org}/phone-numbers`;
  const [held, setHeld] = useState<Held | null>(null);
  const [again, setAgain] = useState(0);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [area, setArea] = useState("");
  const [sale, setSale] = useState<Sale[] | null>(null);
  const [picked, setPicked] = useState<string[]>([]);
  const [free, setFree] = useState("");

  useEffect(() => {
    let live = true;
    gatewayCall(auth, "GET", path).then(found => live && setHeld(found), reason => live && setMessage(reason.message));
    return () => { live = false; };
  }, [auth, path, again]);

  const work = async (job: () => Promise<unknown>, done = "") => {
    setBusy(true); setMessage("");
    try { await job(); setMessage(done); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : "That could not be done."); }
    setAgain(n => n + 1); // also after an error: something may have changed
    setBusy(false);
  };
  const give = (phone: string, ask: object) => gatewayCall(auth, "PUT", `${path}/${encodeURIComponent(phone)}`, { user_id: owner, ...ask });
  const change = (number: StaffNumber, ask: Partial<StaffNumber>, done: string) => work(() => give(number.phone_number, { assigned_to: number.assigned_to || "", team_id: number.team_id || "", default: number.default, resting: number.resting, daily_limit: number.daily_limit, ...ask }), done);
  const use = (number: StaffNumber, value: string) => {
    const [kind, id] = value.split(":");
    void change(number, { assigned_to: kind === "person" ? id : "", team_id: kind === "team" ? id : "" }, `${phoneWords(number.phone_number)} saved.`);
  };
  const find = (event: FormEvent) => {
    event.preventDefault();
    void work(async () => { setPicked([]); setSale(null); setSale((await gatewayCall(auth, "GET", `/api/v1/platform/phone-numbers/for-sale?area_code=${area}`)).numbers); });
  };
  const chosen = (sale || []).filter(number => picked.includes(number.phone_number));
  const buy = () => {
    if (!confirm(`Buy ${chosen.length} ${chosen.length === 1 ? "number" : "numbers"} for this agency? Caller Whale pays ${orderTotal(chosen)}.`)) return;
    void work(async () => { await gatewayCall(auth, "POST", path, { user_id: owner, phone_numbers: picked }); setPicked([]); setSale(null); }, `${chosen.length} ${chosen.length === 1 ? "number" : "numbers"} bought and given to the agency.`);
  };

  const included = numbersIncluded(plan, seats);
  const missing = held && included !== null ? included - held.numbers.length : 0;
  const personName = (id: string) => { const person = people.find(p => p.user_id === id); return person ? person.name || person.email : "Someone who left"; };
  return <div className="phone-numbers">
    <h3>Phone numbers</h3>
    <p className="muted">Calls are spread over the agency's numbers: a lead keeps the number they know, and a new one is called from a number near them that made the fewest calls today.</p>
    {held?.simulated && <p className="notice subtle">The phone service is in practice mode: nothing is really bought, and these numbers are not real.</p>}
    {message && <p className="notice" role="status">{message}</p>}
    {!held ? !message && <p className="muted" role="status">Loading the numbers…</p> : <>
      <p><strong>{held.numbers.length}</strong>{included !== null ? ` of the ${included} its plan comes with` : held.numbers.length === 1 ? " number" : " numbers"}{missing > 0 && <span className="reviews-bad"> · {missing} to give</span>}</p>
      {held.numbers.length > 0 && <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Who calls from it</th><th>Last 24 hours</th><th>Answered, {held.health_days} days</th><th>Standing</th>{canManage && <th><span className="sr-only">Change</span></th>}</tr></thead><tbody>
        {held.numbers.map(number => {
          const state = numberState(number), value = number.assigned_to ? `person:${number.assigned_to}` : number.team_id ? `team:${number.team_id}` : "all";
          return <tr key={number.phone_number}>
            <td className="phone-number">{phoneWords(number.phone_number)}{number.default && <small>Default</small>}</td>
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
            <td className={state.look ? "reviews-bad" : ""}>{state.words}</td>
            {canManage && <td className="phone-change"><button type="button" className="phone-more" popoverTarget={`change-${number.phone_number}`} aria-label={`Change ${phoneWords(number.phone_number)}`} disabled={busy} onClick={placeMenu}><span aria-hidden="true">⋯</span></button>
              <div popover="auto" id={`change-${number.phone_number}`} className="phone-menu" onClick={event => event.currentTarget.hidePopover()}>
              {!number.default && <button type="button" className="phone-action" disabled={busy} onClick={() => void change(number, { default: true }, `${phoneWords(number.phone_number)} is the default.`)}>Make default</button>}
              <button type="button" className="phone-action" disabled={busy} onClick={() => void change(number, { resting: !number.resting }, number.resting ? "The number is in use again." : "The number rests: calls go out from the others.")}>{number.resting ? "Use again" : "Rest"}</button>
              <button type="button" className="phone-action danger" disabled={busy} onClick={() => { if (confirm(`Take ${phoneWords(number.phone_number)} back? The agency's leads who know it can no longer reach the agency on it. Caller Whale keeps paying for it.`)) void work(() => gatewayCall(auth, "DELETE", `${path}/${encodeURIComponent(number.phone_number)}`), `${phoneWords(number.phone_number)} was taken back.`); }}>Take back</button>
            </div></td>}
          </tr>;
        })}
      </tbody></table></div>}
      {canManage && <>
        {held.free_unavailable ? <p className="muted">The phone company did not say which numbers no agency has.</p> : held.free.length > 0 && <form className="phone-add" onSubmit={event => { event.preventDefault(); void work(async () => { await give(free, {}); setFree(""); }, `${phoneWords(free)} was given to the agency.`); }}>
          <label><span>Give a number no agency has</span><select value={free} onChange={event => setFree(event.target.value)}><option value="">Choose one of {held.free.length}</option>{held.free.map(phone => <option key={phone} value={phone}>{phoneWords(phone)}</option>)}</select></label>
          <button type="submit" className="button raised" disabled={busy || !free}>Give it</button>
        </form>}
        <form className="phone-add" onSubmit={find}>
          <label><span>Buy new numbers in area code</span><input value={area} onChange={event => setArea(event.target.value.replace(/\D/g, "").slice(0, 3))} inputMode="numeric" placeholder="512" size={5} required minLength={3} /></label>
          <button type="submit" className="button raised" disabled={busy || area.length !== 3}>Find numbers</button>
        </form>
        {sale && (sale.length === 0 ? <p className="muted">Nothing is for sale in {area}. Try an area code near it.</p> : <fieldset className="numbers-for-sale" disabled={busy}>
          <legend>For sale: pick the ones to buy</legend>
          {sale.map(number => <label key={number.phone_number}><input type="checkbox" checked={picked.includes(number.phone_number)} onChange={event => setPicked(event.target.checked ? [...picked, number.phone_number] : picked.filter(phone => phone !== number.phone_number))} /> <span>{phoneWords(number.phone_number)}<small>{number.place ? `${number.place} · ` : ""}${number.upfront_cost} once, ${number.monthly_cost} a month</small></span></label>)}
          <button type="button" className="button primary" disabled={!picked.length} onClick={buy}>{picked.length ? `Buy ${picked.length}: ${orderTotal(chosen)}` : "Buy"}</button>
        </fieldset>)}
      </>}
      {held.history.length > 0 && <details><summary>What staff did with its numbers</summary><ol className="access-history-list">{held.history.map((entry, at) => <li key={at}><time>{new Date(entry.at).toLocaleString()}</time><span>{phoneWords(entry.phone_number)} {HISTORY_WORDS[entry.action] || entry.action} by {entry.staff}</span></li>)}</ol></details>}
    </>}
  </div>;
}
