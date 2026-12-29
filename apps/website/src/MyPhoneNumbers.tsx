import { useCallback, useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { NewNumbers } from "./NewNumbers.tsx";
import { NumbersDue } from "./NumbersDue.tsx";
import { MoveCodeShown, ReceiveNumber } from "./NumberMoves.tsx";
import { RowMenu, type RowAction } from "./RowMenu.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { authCall, isWorking } from "./workspace-data.ts";
import { eventWords, moveWords, numberState, phoneWords, usedBy, usedByAsk, type Buying, type MoveCode, type NumberEvent, type NumberOrder, type StaffNumber } from "@callerwhale/phone-numbers";
import { Loading } from "./ui.tsx";

type Mine = { numbers: StaffNumber[]; health_days: number; simulated: boolean; history: NumberEvent[]; buying?: Buying; order?: NumberOrder | null };
type Someone = { user_id: string; name?: string; email?: string; roles: string[]; suspended_at?: number };

/** The agency's own phone numbers (D439): its owner and admins say who calls from each, and the owner can put one on hold, take those the plan comes with (D440) and move one to another agency (D444). */
export function MyPhoneNumbers({ auth, authBase, orgId, owner }: { auth: Auth; authBase: string; orgId: string; owner: boolean }) {
  const [mine, setMine] = useState<Mine | null>(null);
  const [people, setPeople] = useState<Someone[]>([]);
  const [teams, setTeams] = useState<{ team_id: string; name: string }[]>([]);
  const [message, setMessage] = useState<{ words: string; bad?: boolean } | null>(null);
  const [busy, setBusy] = useState(false);
  const [code, setCode] = useState<MoveCode | null>(null);
  const second = useSecondStep(auth, "This needs a code entered just now.");

  const load = useCallback(() => gatewayCall(auth, "GET", "/api/v1/phone-numbers", undefined, orgId).then(setMine), [auth, orgId]);
  useEffect(() => {
    load().catch(reason => setMessage({ words: reason.message, bad: true }));
    authCall(auth, authBase, `/v1/orgs/${orgId}/members`).then(found => { setPeople(found.members || []); setTeams(found.teams || []); }, () => undefined);
  }, [auth, authBase, orgId, load]);

  const change = async (number: StaffNumber, part: string, ask: object, done: string, use?: (answer: any) => void) => {
    setBusy(true); setMessage(null); setCode(null);
    try { const answer = await gatewayCall(auth, "PUT", `/api/v1/phone-numbers/${encodeURIComponent(number.phone_number)}${part}`, ask, orgId); if (done) setMessage({ words: done }); use?.(answer); }
    catch (reason) {
      if (needsSecondStep(reason)) { setBusy(false); throw reason; }
      setMessage({ words: reason instanceof Error ? reason.message : "That could not be done.", bad: true });
    }
    await load().catch(() => undefined); // also after an error: something may have changed
    setBusy(false);
  };
  const callers = people.filter(person => isWorking(person) && !person.suspended_at);
  const nameOf = (person: Someone) => person.name || person.email || "Someone";
  const actions = (number: StaffNumber): RowAction[] => number.moving ? [] : [
    ...(number.default ? [] : [{ label: "Make default", run: () => void change(number, "", { ...usedByAsk(usedBy(number)), default: true }, `${phoneWords(number.phone_number)} is the default.`) }]),
    ...(!owner ? [] : number.held ? [{ label: "Use again", run: () => void change(number, "/hold", { on: false }, `${phoneWords(number.phone_number)} is in use again.`) }]
      : [{ label: "Put on hold", run: () => void change(number, "/hold", { on: true }, `${phoneWords(number.phone_number)} is on hold: no call or text goes out from it. What comes in still arrives.`) }]),
    ...(!owner || number.ends_at || number.locked || number.unpaid ? [] : [{ label: number.move_code_until ? "New moving code" : "Move to another agency", run: () => void second.guard(() => change(number, "/move", { on: true }, "", setCode)) }]),
    ...(owner && number.move_code_until ? [{ label: "Stop the move", run: () => void change(number, "/move", { on: false }, `${phoneWords(number.phone_number)} stays yours. Its moving code no longer works.`) }] : []),
    ...(!owner ? [] : number.ends_at ? [{ label: "Keep it after all", run: () => void change(number, "/give-back", { on: false }, `${phoneWords(number.phone_number)} stays yours.`) }]
      : [{ label: "Give back", danger: true, run: () => { if (confirm(`Give ${phoneWords(number.phone_number)} back? It works to the end of the time it is paid for. Then it leaves your agency for good, and leads who know it can't reach you on it. Until that day you can still keep it.`)) void second.guard(() => change(number, "/give-back", { on: true }, `${phoneWords(number.phone_number)} is given back. The list says until when it is yours.`)); } }]),
  ];

  return <section className="admin-manage card phone-numbers" aria-labelledby="ws-numbers">
    <div><h2 id="ws-numbers">Your agency's numbers</h2><p className="muted">Choose who calls and texts new leads from each. A lead who already knows a number keeps it.</p></div>
    {mine?.simulated && <p className="notice subtle">Calling is in practice mode: these numbers are not real yet.</p>}
    {message && <p className={`notice${message.bad ? " bad" : ""}`} role={message.bad ? "alert" : "status"}>{message.words}</p>}
    {second.prompt}
    {code && <MoveCodeShown code={code} onDone={() => setCode(null)} />}
    {mine && owner && <NumbersDue auth={auth} orgId={orgId} buying={mine.buying} reload={load} />}
    {!mine ? !message && <Loading kind="table">Loading the numbers…</Loading> : mine.numbers.length === 0 ? <p className="muted">Your agency has no phone number yet.{owner ? "" : " The agency's owner can take some here."}</p>
      : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Who calls from it</th><th>Calls, 24 hours</th><th>Answered, {mine.health_days} days</th><th>State</th><th><span className="sr-only">Change</span></th></tr></thead><tbody>
        {mine.numbers.map(number => {
          const state = numberState(number), value = usedBy(number), items = actions(number);
          const gone = number.assigned_to ? !callers.some(person => person.user_id === number.assigned_to) : Boolean(number.team_id) && !teams.some(team => team.team_id === number.team_id);
          return <tr key={number.phone_number}>
            <td className="phone-number">{phoneWords(number.phone_number)}{number.default && <small>Default</small>}</td>
            <td><select aria-label={`Who calls from ${phoneWords(number.phone_number)}`} value={value} disabled={busy} onChange={event => void change(number, "", { ...usedByAsk(event.target.value), default: number.default }, `${phoneWords(number.phone_number)} saved.`)}>
              <option value="all">Everyone</option>
              {teams.length > 0 && <optgroup label="A team">{teams.map(team => <option key={team.team_id} value={`team:${team.team_id}`}>{team.name}</option>)}</optgroup>}
              <optgroup label="One person">{callers.map(person => <option key={person.user_id} value={`person:${person.user_id}`}>{nameOf(person)}</option>)}</optgroup>
              {gone && <option value={value}>{number.assigned_to ? "Someone not working now" : "A team that is gone"}</option>}
            </select></td>
            <td data-label="Calls, 24 hours">{number.calls_today.toLocaleString()}</td>
            <td data-label={`Answered, ${mine.health_days} days`}>{number.calls ? `${Math.round(number.answered / number.calls * 100)}% of ${number.calls.toLocaleString()}` : "—"}</td>
            <td className={`phone-state${state.look ? " reviews-bad" : ""}`}>{state.words}{moveWords(number) && <small className="muted">{moveWords(number)}</small>}</td>
            <td>{items.length > 0 && <RowMenu label={phoneWords(number.phone_number)} items={items} disabled={busy} />}</td>
          </tr>;
        })}
      </tbody></table></div>}
    {mine && mine.numbers.some(number => number.locked) && <p className="muted">Only Caller Whale can unlock a number. If you think it is a mistake, write to us under Support.</p>}
    {mine && owner && <NewNumbers auth={auth} orgId={orgId} buying={mine.buying} order={mine.order} has={mine.numbers.length} reload={load} />}
    {mine && owner && !mine.buying?.stopped && <ReceiveNumber auth={auth} orgId={orgId} reload={load} />}
    {mine && mine.history.length > 0 && <details><summary>What was done with your numbers</summary><ol className="access-history-list">{mine.history.map((entry, at) => <li key={at}><time>{new Date(entry.at).toLocaleString()}</time><span>{eventWords(entry)}</span></li>)}</ol></details>}
  </section>;
}
