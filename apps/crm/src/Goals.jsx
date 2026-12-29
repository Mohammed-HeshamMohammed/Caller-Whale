import { useEffect, useRef, useState } from "react";
import { api } from "./remote/api.ts";
import { canSetGoals, closeGoals, hasProgress, loadGoals, openGoals, useGoals } from "./remote/goals.ts";
import { usePhone } from "./remote/phone.ts";
import { useCallSession } from "./callSession.ts";
import { Badge, Button, Card, DataTable, Modal, Segmented, Select, useTableView } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

export const METRIC_NAMES = { dials: "Calls", connects: "Reached", qualified: "Qualified", callbacks: "Callbacks", tasks_done: "Tasks done", leads_worked: "Leads worked" };
export const PERIOD_NAMES = { day: "today", week: "this week", month: "this month" };
const PER = { day: "a day", week: "a week", month: "a month" };
const FROM_NAMES = { person: "their own goal", team: "the team's goal", agency: "the agency's goal" };

/** One goal's progress: "Calls today 12 / 20" with a bar. */
export function GoalBar({ goal }) {
  const share = Math.min(100, Math.round((goal.value / Math.max(1, goal.target)) * 100));
  const reached = goal.value >= goal.target;
  return (
    <div className={"goal-bar" + (reached ? " reached" : "")} title={FROM_NAMES[goal.from] || ""}>
      <span className="goal-bar-label">{METRIC_NAMES[goal.metric]} {PERIOD_NAMES[goal.period]}</span>
      <span className="goal-bar-count">{goal.value.toLocaleString()} / {goal.target.toLocaleString()}</span>
      <span className="goal-bar-track" role="progressbar" aria-valuemin={0} aria-valuemax={goal.target} aria-valuenow={goal.value} aria-label={`${METRIC_NAMES[goal.metric]} ${PERIOD_NAMES[goal.period]}`}>
        <span style={{ width: share + "%" }} />
      </span>
    </div>
  );
}

/** Each person's progress toward their goals this day, week and month, and who has none yet. */
function GoalsProgress({ people }) {
  const without = people.filter(person => person.goals.length === 0).map(person => person.name);
  return (
    <div className="goals-people">
      {people.length > 1 && without.length > 0 && (
        <p className="muted goals-none">
          No goal yet: {without.slice(0, 8).join(", ")}
          {without.length > 8 ? ` and ${without.length - 8} more` : ""}
        </p>
      )}
      {people.filter(person => person.goals.length > 0).map(person => (
        <div key={person.user_id} className="goals-person">
          <strong>{person.name}{person.team_name ? <small className="muted"> · {person.team_name}</small> : null}</strong>
          <div className="goals-bars">{person.goals.map(goal => <GoalBar key={goal.metric + goal.period} goal={goal} />)}</div>
        </div>
      ))}
    </div>
  );
}

const progressNote = people => people.length > 1 ? "How far each person has come toward their goals. A person's own goal comes before their team's, then the agency's." : "How far you have come toward your goals.";

const PERIODS = [{ id: "day", label: "Today" }, { id: "week", label: "This week" }, { id: "month", label: "This month" }];

/** Who a goal is for, in the form's own words: "agency", "team:<id>" or "user:<id>". */
const whoOf = goal => (goal.user_id ? "user:" + goal.user_id : goal.team_id ? "team:" + goal.team_id : "agency");
const whoName = (goal, people, solo) => {
  if (goal.user_id) return people.find(person => person.user_id === goal.user_id)?.name || "A person";
  if (goal.team_id) return "Team " + (people.find(person => person.team_id === goal.team_id)?.team_name || "");
  return solo ? "You" : "The agency";
};
/** Where one person stands in a period: every goal reached, one under half way, or on the way. */
const standing = goals => (goals.every(goal => goal.value >= goal.target) ? "reached" : goals.some(goal => goal.value < goal.target / 2) ? "behind" : "going");
const STANDING = { reached: ["good", "Reached"], going: ["", "On the way"], behind: ["peach", "Under half way"] };

/** The Team page's goals tab: how far each person has come this day, week or month, who has no goal, and the goals set, which can be
 * changed or removed here. Everywhere else goals are checked in the pop-up (GoalPrompt), opened from the avatar menu. */
export function Goals({ solo = false }) {
  const { data, error } = useGoals();
  const [period, setPeriod] = useState("day");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { void loadGoals(); }, []);
  const people = data?.people || [];
  const can = canSetGoals(data);
  const mayFor = person => Boolean(data?.can_set_agency || (data?.managed_team_ids || []).includes(person.team_id));
  const rows = people.map(person => ({ ...person, mine: person.goals.filter(goal => goal.period === period) })).filter(person => person.mine.length > 0);
  const without = people.filter(person => person.goals.length === 0);
  const reached = rows.filter(person => standing(person.mine) === "reached").length;
  const behind = rows.filter(person => standing(person.mine) === "behind").length;
  const share = person => Math.min(...person.mine.map(goal => goal.value / Math.max(1, goal.target)));
  const table = useTableView(
    rows,
    { person: { value: person => person.name }, progress: { value: share }, status: { value: person => ["behind", "going", "reached"].indexOf(standing(person.mine)) } },
    "team-goals",
  );
  const setTable = useTableView(
    data?.goals || [],
    { who: { value: goal => whoName(goal, people, solo) }, what: { value: goal => METRIC_NAMES[goal.metric] }, per: { value: goal => goal.period }, target: { value: goal => goal.target } },
    "team-goals-set",
  );
  const remove = async goal => {
    if (!confirm(`Remove ${whoName(goal, people, solo)}'s goal of ${goal.target.toLocaleString()} ${METRIC_NAMES[goal.metric].toLowerCase()} ${PER[goal.period]}?`)) return;
    setBusy(true); setMessage("");
    try {
      await api.setGoal({ metric: goal.metric, period: goal.period, target: 0, ...(goal.team_id ? { team_id: goal.team_id } : goal.user_id ? { user_id: goal.user_id } : {}) });
      await loadGoals();
      setMessage("The goal is removed.");
    } catch (reason) { setMessage(reason?.message || "The goal could not be removed."); }
    setBusy(false);
  };
  return (
    <Card
      title="Goals"
      subtitle={progressNote(people)}
      className="goals-card"
      action={can && <Button variant="primary" onClick={() => openGoals()}>{data.goals.length ? "Add a goal" : "Set a goal"}</Button>}
    >
      {error && !data ? <p className="notice bad" role="alert">{error}</p> : !data ? <SkeletonLines>Loading goals…</SkeletonLines> : (
        <>
          {message && <p className="notice" role="status">{message}</p>}
          {hasProgress(data) ? (
            <>
              <ul className="stat-strip" aria-label="Where everyone stands">
                <li><span>Have a goal</span><strong>{people.length - without.length}</strong><small>of {people.length}</small></li>
                <li><span>All goals met</span><strong>{reached}</strong><small>{PERIODS.find(item => item.id === period).label.toLowerCase()}</small></li>
                <li className={behind ? "is-warn" : ""}><span>Under half way</span><strong>{behind}</strong></li>
                <li className={without.length ? "is-warn" : ""}><span>No goal yet</span><strong>{without.length}</strong></li>
              </ul>
              <div className="section-toolbar"><Segmented label="Period" value={period} options={PERIODS} onChange={setPeriod} /></div>
              {rows.length === 0 ? <p className="muted">Nobody has a goal {PERIODS.find(item => item.id === period).label.toLowerCase()}. {can ? "Add one for this period." : ""}</p> : (
                <DataTable
                  view={table}
                  rowKey={person => person.user_id}
                  columns={[
                    { id: "person", label: "Person", cell: person => <>{person.name}{person.team_name && <small className="muted"> · {person.team_name}</small>}</> },
                    { id: "progress", label: "Progress", cell: person => <div className="goal-cell">{person.mine.map(goal => <GoalBar key={goal.metric + goal.period} goal={goal} />)}</div> },
                    { id: "status", label: "Standing", cell: person => { const [tone, label] = STANDING[standing(person.mine)]; return <Badge tone={tone}>{label}</Badge>; } },
                  ]}
                />
              )}
            </>
          ) : <p className="muted">No goals yet.</p>}
          {without.length > 0 && people.length > 1 && (
            <>
              <h3 className="table-title">No goal yet</h3>
              <div className="goals-none-group">
                {without.map(person => <span key={person.user_id}>{person.name}{can && mayFor(person) && <Button onClick={() => openGoals({ who: "user:" + person.user_id })}>Set a goal</Button>}</span>)}
              </div>
            </>
          )}
          {can && data.goals.length > 0 && (
            <>
              <h3 className="table-title">Goals set</h3>
              <DataTable
                view={setTable}
                rowKey={goal => goal.id}
                columns={[
                  { id: "who", label: "For", cell: goal => whoName(goal, people, solo) },
                  { id: "what", label: "Count", cell: goal => METRIC_NAMES[goal.metric] },
                  { id: "per", label: "Each", cell: goal => PER[goal.period] },
                  { id: "target", label: "Goal", cell: goal => goal.target.toLocaleString() },
                  { id: "level", label: "Level", cell: goal => (solo ? null : goal.user_id ? <Badge>Person</Badge> : goal.team_id ? <Badge>Team</Badge> : <Badge>Agency</Badge>) },
                ]}
                trailing={{
                  head: <span className="sr-only">Actions</span>,
                  cell: goal => <span className="row-actions"><Button onClick={() => openGoals({ who: whoOf(goal), metric: goal.metric, period: goal.period, target: goal.target })}>Edit</Button><Button disabled={busy} onClick={() => void remove(goal)}>Remove</Button></span>,
                }}
              />
            </>
          )}
        </>
      )}
    </Card>
  );
}

/** The teams this person may set a goal for. */
function settableTeams(data) {
  const teams = [];
  for (const person of data?.people || []) {
    if (person.team_id && (data.can_set_agency || (data.managed_team_ids || []).includes(person.team_id)) && !teams.some(team => team.id === person.team_id)) {
      teams.push({ id: person.team_id, name: person.team_name || "Team" });
    }
  }
  return teams;
}

/** The goals pop-up: progress to check, or the form that sets goals. It never covers a call: the form waits until the call and its
 * outcome are done, and progress closes when a call starts. */
export function GoalPrompt({ solo, notify }) {
  const { data, editing, prefill } = useGoals();
  const phone = usePhone();
  const session = useCallSession();
  const onCall = Boolean(phone.call || phone.wrapUp || phone.incoming || session.active || session.awaitingOutcome);
  const before = useRef(onCall);
  useEffect(() => {
    if (onCall && !before.current && editing === "view") closeGoals();
    before.current = onCall;
  }, [onCall, editing]);
  if (!editing || !data) return null;
  if (editing === "view") return (
    <Modal title="Goals" onClose={closeGoals}>
      <p className="body-copy">{progressNote(data.people || [])}</p>
      <GoalsProgress people={data.people || []} />
      <div className="row goals-view-actions">
        <Button onClick={closeGoals}>Close</Button>
        {canSetGoals(data) && !onCall && <Button variant="primary" onClick={() => openGoals()}>Edit goals</Button>}
      </div>
    </Modal>
  );
  if (onCall) return null;
  return <GoalEditor data={data} first={editing === "first"} solo={solo} notify={notify} prefill={prefill} />;
}

function GoalEditor({ data, first, solo, notify, prefill }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [who, setWho] = useState(prefill?.who || "agency");
  const [metric, setMetric] = useState(prefill?.metric || "dials");
  const [period, setPeriod] = useState(prefill?.period || "day");
  const [target, setTarget] = useState(String(prefill?.target || 50));

  const people = data.people || [];
  const settable = people.filter(person => data.can_set_agency || (data.managed_team_ids || []).includes(person.team_id));
  const targets = solo ? [{ value: "agency", label: "you" }] : [...(data.can_set_agency ? [{ value: "agency", label: "The whole agency" }] : []),
    ...settableTeams(data).map(team => ({ value: "team:" + team.id, label: "Team " + team.name })),
    ...settable.map(person => ({ value: "user:" + person.user_id, label: person.name }))];
  const chosen = targets.some(option => option.value === who) ? who : targets[0]?.value || "agency";

  const goalName = goal => {
    if (goal.user_id) return people.find(person => person.user_id === goal.user_id)?.name || "A person";
    if (goal.team_id) return "Team " + (people.find(person => person.team_id === goal.team_id)?.team_name || "");
    return solo ? "You" : "The agency";
  };
  const save = async (body, done, close = false) => {
    setBusy(true); setMessage("");
    try {
      await api.setGoal(body);
      await loadGoals();
      if (close) { closeGoals(); notify(done); return; }
      setMessage(done);
    } catch (reason) { setMessage(reason?.message || "The goal could not be saved."); }
    setBusy(false);
  };
  const submit = event => {
    event.preventDefault();
    const number = Number(target);
    if (!Number.isInteger(number) || number < 1 || number > 100000) { setMessage("Enter a whole number from 1 to 100,000."); return; }
    const [kind, id] = chosen.split(":");
    void save({ metric, period, target: number, ...(kind === "team" ? { team_id: id } : kind === "user" ? { user_id: id } : {}) },
      `Goal saved: ${number} ${METRIC_NAMES[metric].toLowerCase()} ${PER[period]} for ${targets.find(option => option.value === chosen)?.label.replace(/^The/, "the")}.`, first);
  };

  return (
    <Modal title={!first ? "Goals" : solo ? "Set your goal" : "Set your team's goal"} onClose={closeGoals}>
      <p className="body-copy">
        {first
          ? (solo ? "Check your progress any time under your picture, in Goals." : "Everyone can check their own progress under their picture, in Goals.") + " 50 calls a day is only a starting point: choose what suits you."
          : solo ? "What you want to reach each day, week or month." : "A person's own goal comes before their team's, then the agency's."}
      </p>
      {data.goals.length > 0 && (
        <ul className="goals-set">
          {data.goals.map(goal => (
            <li key={goal.id}>
              <span>{goalName(goal)}: <strong>{goal.target.toLocaleString()} {METRIC_NAMES[goal.metric].toLowerCase()} {PER[goal.period]}</strong></span>
              {solo ? null : goal.user_id ? <Badge>Person</Badge> : goal.team_id ? <Badge>Team</Badge> : <Badge>Agency</Badge>}
              <button type="button" className="text-button" disabled={busy} onClick={() => void save({ metric: goal.metric, period: goal.period, target: 0, ...(goal.team_id ? { team_id: goal.team_id } : {}), ...(goal.user_id ? { user_id: goal.user_id } : {}) }, "Goal removed.")}>Remove</button>
            </li>
          ))}
        </ul>
      )}
      <form className="goals-form" onSubmit={submit}>
        {targets.length > 1 && <label>For<Select aria-label="Who the goal is for" value={chosen} onChange={event => setWho(event.target.value)}>{targets.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}</Select></label>}
        <label>Count<Select aria-label="What to count" value={metric} onChange={event => setMetric(event.target.value)}>{Object.entries(METRIC_NAMES).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</Select></label>
        <label>Each<Select aria-label="Per day, week or month" value={period} onChange={event => setPeriod(event.target.value)}>{Object.entries(PER).map(([key, label]) => <option key={key} value={key}>{label.replace("a ", "")}</option>)}</Select></label>
        <label>Goal<input type="number" min="1" max="100000" value={target} onChange={event => setTarget(event.target.value)} /></label>
        {message && <p className="notice" role="status">{message}</p>}
        <div className="row">
          <Button type="button" onClick={closeGoals}>{first ? "Later" : "Done"}</Button>
          <Button type="submit" variant="primary" disabled={busy}>{busy ? "Saving…" : "Save goal"}</Button>
        </div>
      </form>
    </Modal>
  );
}
