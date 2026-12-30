import { useCallback, useEffect, useState } from "react";
import { ArrowsLeftRight, ArrowUpRight, Copy, HandPalm, MagnifyingGlass, Phone, Star, Trash, X } from "@phosphor-icons/react";
import { canSearch, changeSearch, dayWords, dueWords, eventWords, foundWords, movedWords, moveWords, NO_SEARCH, numbersLeft, numbersToBuy, numberState, orderEnded, paidWords, phoneWords, searchQuery, tidyMoveCode, US_STATES, usedBy, usedByAsk } from "@callerwhale/phone-numbers";
import { useCrm } from "./context.jsx";
import { useFreshCode } from "./SecondStep.jsx";
import { api, SITE } from "./remote/api.ts";
import { Badge, Button, Card, ConfirmDialog, Field, Modal, MoreMenu, Select } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const MOST_AT_ONCE = 10;
const A_PAGE = 12;
const DASHBOARD = SITE + "/dashboard";
const many = n => `${n} ${n === 1 ? "number" : "numbers"}`;
const them = (n, one = "it", more = "them") => (n === 1 ? one : more);

/**
 * Settings → Phone numbers (D444): the agency's numbers, who calls from each, taking new ones, and moving one to or from another
 * agency. The owner does all of it; an admin says who calls from each. Paying for numbers past the plan is on the website's dashboard.
 */
export function AgencyNumbers({ notify }) {
  const { state } = useCrm();
  const owner = ["owner", "solo"].some(role => state.remote.roles?.includes(role));
  const [mine, setMine] = useState(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const { guard, prompt } = useFreshCode();
  const load = useCallback(() => api.phoneNumbers.list().then(setMine), []);
  useEffect(() => {
    load().catch(reason => setError(reason?.message || "The numbers could not be loaded."));
  }, [load]);

  /** One change at a time; `fail` shows what went wrong. The list is read again after it, also when it failed: something may have changed. */
  const work = (job, fail = setError) =>
    guard(async () => {
      setBusy(true);
      fail("");
      try {
        await job();
      } catch (reason) {
        if (reason?.code === "step_up_required") {
          setBusy(false);
          throw reason;
        }
        fail(reason?.message || "That could not be done. Try again.");
      }
      await load().catch(() => undefined);
      setBusy(false);
    });

  if (!mine) return error ? <p className="notice bad" role="alert">{error}</p> : <Card title="Your numbers"><SkeletonLines>Loading the numbers…</SkeletonLines></Card>;
  const due = owner ? dueWords(mine.buying) : "";
  return (
    <div className="agency-numbers">
      {error && <p className="notice bad" role="alert">{error}</p>}
      {due && (
        <p className="notice bad">
          {due}{" "}
          <a href={DASHBOARD} target="_blank" rel="noreferrer">
            Pay for them or choose which to keep in your dashboard
          </a>
        </p>
      )}
      <NumberList mine={mine} owner={owner} busy={busy} work={work} notify={notify} />
      {owner && (
        <>
          <GetNumbers mine={mine} busy={busy} work={work} notify={notify} reload={load} />
          {!mine.buying?.stopped && <ReceiveNumber busy={busy} work={work} notify={notify} />}
        </>
      )}
      {mine.history.length > 0 && (
        <Card title="What was done with your numbers">
          <ol className="number-history">
            {mine.history.map((entry, at) => (
              <li key={at}>
                <time className="muted">{new Date(entry.at).toLocaleString([], { dateStyle: "medium", timeStyle: "short" })}</time>
                <span>{eventWords(entry)}</span>
              </li>
            ))}
          </ol>
        </Card>
      )}
      {prompt}
    </div>
  );
}

function NumberList({ mine, owner, busy, work, notify }) {
  const { state } = useCrm();
  const [code, setCode] = useState(null);
  const [asking, setAsking] = useState(null); // { number, what: "move" | "give-back" }
  const teams = state.remote.teams || [];
  const callers = (state.remote.people || []).filter(person => !person.roles?.length || !person.roles.every(role => role === "client"));
  const change = (number, part, ask, said) =>
    work(async () => {
      await api.phoneNumbers.change(number.phone_number, part, ask);
      notify(said);
    });
  const actions = number => {
    if (number.moving) return [];
    const words = phoneWords(number.phone_number);
    const free = !number.locked && !number.unpaid && !number.ends_at;
    return [
      { label: "Make default", icon: Star, hidden: number.default, onClick: () => change(number, "", { ...usedByAsk(usedBy(number)), default: true }, `${words} is the default`) },
      { label: number.held ? "Use again" : "Put on hold", icon: number.held ? Phone : HandPalm, hidden: !owner, onClick: () => change(number, "/hold", { on: !number.held }, number.held ? `${words} is in use again` : `${words} is on hold: what comes in still arrives`) },
      { label: number.move_code_until ? "New moving code" : "Move to another agency", icon: ArrowsLeftRight, hidden: !owner || !free, onClick: () => setAsking({ number, what: "move" }) },
      { label: "Stop the move", icon: X, hidden: !owner || !number.move_code_until, onClick: () => change(number, "/move", { on: false }, `${words} stays yours`) },
      { label: "Keep it after all", icon: Phone, hidden: !owner || !number.ends_at, onClick: () => change(number, "/give-back", { on: false }, `${words} stays yours`) },
      { label: "Give back", icon: Trash, danger: true, hidden: !owner || Boolean(number.ends_at), onClick: () => setAsking({ number, what: "give-back" }) },
    ];
  };
  const confirm = () => {
    const { number, what } = asking;
    setAsking(null);
    if (what === "give-back") return change(number, "/give-back", { on: true }, `${phoneWords(number.phone_number)} is given back`);
    return work(async () => setCode(await api.phoneNumbers.change(number.phone_number, "/move", { on: true })));
  };
  return (
    <Card title="Your numbers" subtitle="Choose who calls and texts new leads from each. A lead who already knows a number keeps it.">
      {mine.simulated && <p className="notice subtle">Calling is in practice mode: these numbers are not real yet.</p>}
      {mine.numbers.length === 0 ? (
        <p className="body-copy">Your agency has no phone number yet. {!owner ? "The agency's owner can take some here." : numbersLeft(mine.buying, 0) + numbersToBuy(mine.buying) > 0 && "Take one below."}</p>
      ) : (
        <ul className="number-rows">
          {mine.numbers.map(number => {
            const now = numberState(number), value = usedBy(number), words = phoneWords(number.phone_number);
            const gone = number.assigned_to ? !callers.some(person => person.id === number.assigned_to) : Boolean(number.team_id) && !teams.some(team => team.id === number.team_id);
            return (
              <li key={number.phone_number}>
                <div className="number-row-main">
                  <strong>
                    {words} {number.default && <Badge>Default</Badge>}
                  </strong>
                  <small className={now.look ? "number-look" : "muted"}>{now.words}</small>
                  {moveWords(number) && <small className="muted">{moveWords(number)}</small>}
                </div>
                <Select
                  aria-label={`Who calls from ${words}`}
                  value={value}
                  disabled={busy || number.moving}
                  onChange={event => change(number, "", { ...usedByAsk(event.target.value), default: number.default }, `${words} saved`)}
                >
                  <option value="all">Everyone</option>
                  {teams.map(team => (
                    <option key={team.id} value={`team:${team.id}`}>
                      {`Team: ${team.name}`}
                    </option>
                  ))}
                  {callers.map(person => (
                    <option key={person.id} value={`person:${person.id}`}>
                      {person.name || person.email || "Someone"}
                    </option>
                  ))}
                  {gone && <option value={value}>{number.assigned_to ? "Someone not working now" : "A team that is gone"}</option>}
                </Select>
                <small className="number-row-calls muted">
                  {number.calls_today.toLocaleString()} {them(number.calls_today, "call", "calls")} in 24 hours
                  {number.calls > 0 && <><br />{Math.round((number.answered / number.calls) * 100)}% answered in {mine.health_days} days</>}
                </small>
                <MoreMenu label="Change" items={actions(number)} />
              </li>
            );
          })}
        </ul>
      )}
      {mine.numbers.some(number => number.locked) && <p className="muted">Only Caller Whale can unlock a number. If you think it is a mistake, write to Support.</p>}
      {asking && (
        <ConfirmDialog
          title={asking.what === "move" ? `Move ${phoneWords(asking.number.phone_number)} to another agency?` : `Give ${phoneWords(asking.number.phone_number)} back?`}
          confirmLabel={asking.what === "move" ? "Make the code" : "Give it back"}
          danger={asking.what !== "move"}
          onConfirm={confirm}
          onClose={() => setAsking(null)}
        >
          {asking.what === "move" ? (
            <p>
              You get a code for the other agency's owner. Once they type it in, calls and texts to this number go to them. Your leads, calls and messages stay with you.
              {asking.number.move_code_until ? " The code you made before stops working." : ""}
            </p>
          ) : (
            <p>It works to the end of the time it is paid for. Then it leaves your agency for good, and leads who know it can't reach you on it. Until that day you can still keep it.</p>
          )}
        </ConfirmDialog>
      )}
      {code && <MoveCode code={code} onClose={() => setCode(null)} />}
    </Card>
  );
}

/** Shown this once: only its hash is kept. */
function MoveCode({ code, onClose }) {
  const [copied, setCopied] = useState(false);
  return (
    <Modal title="Give this code to the other owner" onClose={onClose}>
      <output className="move-code">{code.code}</output>
      <p className="body-copy">
        They type it in under Settings, Phone numbers, and {phoneWords(code.phone_number)} moves to them. It works once, until {dayWords(code.expires_at)}.
      </p>
      <p className="muted">Anyone who owns an agency can use it, so send it only to them. You won't see it again, but you can make a new one.</p>
      <div className="row confirm-actions">
        <Button onClick={onClose}>Done</Button>
        <Button variant="primary" icon={Copy} onClick={() => navigator.clipboard.writeText(code.code).then(() => setCopied(true), () => undefined)}>
          {copied ? "Copied" : "Copy the code"}
        </Button>
      </div>
    </Modal>
  );
}

/** Look for a number by area code, city, state and digits, in any mix (D445). */
function NumberSearch({ busy, onFind }) {
  const [search, setSearch] = useState(NO_SEARCH);
  const change = part => setSearch(changeSearch(search, part));
  const find = event => {
    event.preventDefault();
    if (canSearch(search)) onFind(search);
  };
  return (
    <form className="number-search" onSubmit={find}>
      <Field label="Area code">
        <input maxLength={5} value={search.area} onChange={event => change({ area: event.target.value })} inputMode="numeric" placeholder="512" />
      </Field>
      <Field label="City">
        <input value={search.city} onChange={event => change({ city: event.target.value })} placeholder="Austin" maxLength={60} autoComplete="off" />
      </Field>
      <Field label="State">
        <Select value={search.state} onChange={event => change({ state: event.target.value })} aria-label="State">
          <option value="">Any state</option>
          {US_STATES.map(([code, name]) => (
            <option key={code} value={code}>
              {name}
            </option>
          ))}
        </Select>
      </Field>
      <Field label="Digits">
        <input maxLength={10} value={search.digits} onChange={event => change({ digits: event.target.value })} inputMode="numeric" placeholder="777" />
      </Field>
      <Field label="Where the digits are">
        <Select value={search.where} disabled={!search.digits} onChange={event => change({ where: event.target.value })} aria-label="Where the digits are">
          <option value="contains">Anywhere</option>
          <option value="starts">{search.area ? "Right after the area code" : "At the start"}</option>
          <option value="ends">At the end</option>
        </Select>
      </Field>
      <Button type="submit" icon={MagnifyingGlass} disabled={busy || !canSearch(search)}>
        {busy ? "Searching…" : "Search"}
      </Button>
      <small className="muted">Fill in one or more. Local US numbers for calls and texts.</small>
    </form>
  );
}

/** The owner looks for numbers, holds some for 30 minutes and takes them: those the plan comes with. */
function GetNumbers({ mine, busy, work: run, notify, reload }) {
  const [error, setError] = useState("");
  const work = job => run(job, setError);
  const [sale, setSale] = useState(null);
  const [shown, setShown] = useState(A_PAGE);
  const [picked, setPicked] = useState([]);
  const { buying, order } = mine;
  const left = numbersLeft(buying, mine.numbers.length);
  const most = Math.min(left, MOST_AT_ONCE);
  const paying = buying?.paid?.order;
  // The phone company may take a while: the page asks again until the order has ended.
  const waiting = order?.state === "buying" || paying?.state === "paid" || paying?.state === "awaiting_payment";
  useEffect(() => {
    if (!waiting) return undefined;
    const timer = setInterval(() => void reload().catch(() => undefined), 4000);
    return () => clearInterval(timer);
  }, [waiting, reload]);

  const find = search =>
    work(async () => {
      setPicked([]);
      setSale(null);
      setShown(A_PAGE);
      setSale({ search, ...(await api.phoneNumbers.forSale(searchQuery(search))) });
    });
  const hold = () =>
    work(async () => {
      await api.phoneNumbers.hold(picked);
      setPicked([]);
      setSale(null);
    });
  const take = () =>
    work(async () => {
      const { order: now } = await api.phoneNumbers.take(order.id);
      if (now?.state === "done" && !now.missed.length) notify(`${now.phone_numbers.map(phoneWords).join(", ")} ${them(now.phone_numbers.length, "is", "are")} yours`);
    });
  const letGo = () => work(() => api.phoneNumbers.letGo(order.id));

  const plan = buying?.included ? `Your plan comes with ${many(buying.included)}. ` : "Your plan does not come with phone numbers. ";
  const said = paidWords(buying?.paid) || orderEnded(order);
  const found = sale && foundWords(sale.search, sale.numbers.length, sale.close);
  return (
    <Card title="Get a new number">
      {buying?.stopped ? (
        <p className="notice bad">Caller Whale stopped new phone numbers for your agency: {buying.reason}</p>
      ) : !buying || buying.unavailable ? (
        <p className="body-copy">Your plan can't be checked right now, so new numbers can't be taken. Try again in a moment.</p>
      ) : (
        <p className="body-copy">
          {plan}
          {left ? `You can take ${left} more at no extra cost.` : buying.included ? "You have them all." : "Write to Support to get one."}
        </p>
      )}
      {error && <p className="notice bad" role="alert">{error}</p>}
      {said && !error && <p className="notice" role="status">{said}</p>}
      {order?.state === "buying" ? (
        <p className="notice" role="status">Getting {order.phone_numbers.map(phoneWords).join(", ")} from the phone company. This can take a few minutes; you can leave this page.</p>
      ) : order?.state === "reserved" && !buying?.stopped ? (
        <div className="number-held">
          <div>
            <strong>{order.phone_numbers.map(phoneWords).join(", ")}</strong>
            <small className="muted">Held for you until {new Date(order.expires_at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })}</small>
          </div>
          <div className="row">
            {buying?.to_pay ? (
              <a className="button primary" href={DASHBOARD} target="_blank" rel="noreferrer">
                Pay in your dashboard <ArrowUpRight size={16} />
              </a>
            ) : (
              <Button variant="primary" disabled={busy} onClick={take}>
                {busy ? "One moment…" : `Take ${them(order.phone_numbers.length)}`}
              </Button>
            )}
            <Button disabled={busy} onClick={letGo}>
              Let {them(order.phone_numbers.length)} go
            </Button>
          </div>
        </div>
      ) : (
        most > 0 && (
          <>
            <NumberSearch busy={busy} onFind={find} />
            {found && <p className={sale.numbers.length ? "notice" : "body-copy"} role="status">{found}</p>}
            {sale && sale.numbers.length > 0 && (
              <fieldset className="number-sale" disabled={busy}>
                <legend>Pick up to {most}</legend>
                {sale.numbers.slice(0, shown).map(number => {
                  const on = picked.includes(number.phone_number);
                  return (
                    <label key={number.phone_number}>
                      <input
                        type="checkbox"
                        checked={on}
                        disabled={!on && picked.length >= most}
                        onChange={() => setPicked(on ? picked.filter(phone => phone !== number.phone_number) : [...picked, number.phone_number])}
                      />
                      <span>
                        {phoneWords(number.phone_number)}
                        {number.place && <small className="muted">{number.place}</small>}
                      </span>
                    </label>
                  );
                })}
                {sale.numbers.length > shown && (
                  <Button onClick={() => setShown(shown + A_PAGE)}>Show {Math.min(sale.numbers.length - shown, A_PAGE)} more</Button>
                )}
                <Button variant="primary" disabled={!picked.length} onClick={hold}>
                  {picked.length ? `Hold ${many(picked.length)} for 30 minutes` : "Hold"}
                </Button>
              </fieldset>
            )}
          </>
        )
      )}
      {numbersToBuy(buying) > 0 && order?.state !== "reserved" && (
        <p className="muted">
          Need more than your plan has?{" "}
          <a href={DASHBOARD} target="_blank" rel="noreferrer">
            Buy them in your dashboard
          </a>
        </p>
      )}
    </Card>
  );
}

/** The other side of a move: the owner types in the code they were given. */
function ReceiveNumber({ busy, work, notify }) {
  const [error, setError] = useState("");
  const [code, setCode] = useState("");
  const [said, setSaid] = useState("");
  const take = event => {
    event.preventDefault();
    setSaid("");
    void work(async () => {
      const moved = await api.phoneNumbers.receive(code);
      setCode("");
      setSaid(movedWords(moved));
      notify(moved.arrived ? `${phoneWords(moved.phone_number)} is yours now` : `${phoneWords(moved.phone_number)} is on its way`);
    }, setError);
  };
  return (
    <Card title="Move a number here">
      <p className="body-copy">Another agency's owner can give you one of their numbers. They choose Move to another agency beside it and send you the code. It counts as one of yours.</p>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {said && !error && <p className="notice" role="status">{said}</p>}
      <form className="settings-inline" onSubmit={take}>
        <Field label="Code from the other owner">
          <input maxLength={20} value={code} onChange={event => setCode(tidyMoveCode(event.target.value))} placeholder="ABCDE-23456" autoComplete="off" autoCapitalize="characters" spellCheck={false} required minLength={11} />
        </Field>
        <Button type="submit" icon={ArrowsLeftRight} disabled={busy || code.length !== 11}>
          Move it here
        </Button>
      </form>
    </Card>
  );
}
