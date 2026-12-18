import { useEffect, useRef, useState } from "react";
import { api } from "./remote/api.ts";
import { canSetGoals, closeGoals, hasProgress, loadGoals, openGoals, useGoals } from "./remote/goals.ts";
import { usePhone } from "./remote/phone.ts";
import { useCallSession } from "./callSession.ts";
import { Badge, Button, Card, Modal, Select } from "./ui.jsx";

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

/** The Team page's goals card. Everywhere else goals are checked in the pop-up (GoalPrompt), opened from the avatar menu. */
export function Goals() {
  const { data, error } = useGoals();
  useEffect(() => { void loadGoals(); }, []);
  const people = data?.people || [];
  return (
    <Card
      title="Goals"
      subtitle={progressNote(people)}
      className="goals-card"
      action={canSetGoals(data) && <Button onClick={openGoals}>{data.goals.length ? "Edit goals" : "Set a goal"}</Button>}
    >
      {error && !data ? <p className="notice bad" role="alert">{error}</p> : !data ? <p className="muted" role="status">Loading goals…</p> : hasProgress(data) ? <GoalsProgress people={people} /> : <p className="muted">No goals yet.</p>}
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
  const { data, editing } = useGoals();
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
        {canSetGoals(data) && !onCall && <Button variant="primary" onClick={openGoals}>Edit goals</Button>}
      </div>
    </Modal>
  );
  if (onCall) return null;
  return <GoalEditor data={data} first={editing === "first"} solo={solo} notify={notify} />;
}

function GoalEditor({ data, first, solo, notify }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [who, setWho] = useState("agency");
  const [metric, setMetric] = useState("dials");
  const [period, setPeriod] = useState("day");
  const [target, setTarget] = useState("50");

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
