import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { Badge, Button, Card, Select } from "./ui.jsx";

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

/** Goals: each person's progress this day, week and month, and (for the owner, admins and team leads) setting the goals. */
export function Goals() {
  const [data, setData] = useState(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [who, setWho] = useState("agency");
  const [metric, setMetric] = useState("dials");
  const [period, setPeriod] = useState("day");
  const [target, setTarget] = useState("50");

  const load = () => api.goals().then(answer => { setData(answer); setError(""); }, reason => setError(reason?.message || "Goals could not be loaded."));
  useEffect(() => { void load(); }, []);

  const people = data?.people || [];
  const teams = [];
  for (const person of people) {
    if (person.team_id && (data?.can_set_agency || (data?.managed_team_ids || []).includes(person.team_id)) && !teams.some(team => team.id === person.team_id)) {
      teams.push({ id: person.team_id, name: person.team_name || "Team" });
    }
  }
  const settable = people.filter(person => data?.can_set_agency || (data?.managed_team_ids || []).includes(person.team_id));
  const canSet = Boolean(data?.can_set_agency) || teams.length > 0;
  const targets = [...(data?.can_set_agency ? [{ value: "agency", label: "The whole agency" }] : []),
    ...teams.map(team => ({ value: "team:" + team.id, label: "Team " + team.name })),
    ...settable.map(person => ({ value: "user:" + person.user_id, label: person.name }))];
  const chosen = targets.some(option => option.value === who) ? who : targets[0]?.value || "agency";

  const goalName = goal => {
    if (goal.user_id) return people.find(person => person.user_id === goal.user_id)?.name || "A person";
    if (goal.team_id) return "Team " + (people.find(person => person.team_id === goal.team_id)?.team_name || "");
    return "The agency";
  };
  const save = async (body, done) => {
    setBusy(true); setMessage("");
    try { await api.setGoal(body); await load(); setMessage(done); }
    catch (reason) { setMessage(reason?.message || "The goal could not be saved."); }
    setBusy(false);
  };
  const submit = event => {
    event.preventDefault();
    const number = Number(target);
    if (!Number.isInteger(number) || number < 1) { setMessage("Enter a whole number of 1 or more."); return; }
    const [kind, id] = chosen.split(":");
    void save({ metric, period, target: number, ...(kind === "team" ? { team_id: id } : kind === "user" ? { user_id: id } : {}) },
      `Goal saved: ${number} ${METRIC_NAMES[metric].toLowerCase()} ${PER[period]} for ${targets.find(option => option.value === chosen)?.label.toLowerCase()}.`);
  };

  return (
    <Card title="Goals" subtitle={people.length > 1 ? "How far each person has come toward their goals. A person's own goal comes before their team's, then the agency's." : "How far you have come toward your goals."} className="goals-card">
      {error ? <p className="notice bad" role="alert">{error}</p> : !data ? <p className="muted" role="status">Loading goals…</p> : (
        <>
          {people.every(person => person.goals.length === 0) ? <p className="muted">No goals yet.{canSet ? " Set one below." : ""}</p> : (
            <div className="goals-people">
              {people.filter(person => person.goals.length > 0).map(person => (
                <div key={person.user_id} className="goals-person">
                  <strong>{person.name}{person.team_name ? <small className="muted"> · {person.team_name}</small> : null}</strong>
                  <div className="goals-bars">{person.goals.map(goal => <GoalBar key={goal.metric + goal.period} goal={goal} />)}</div>
                </div>
              ))}
            </div>
          )}
          {canSet && (
            <>
              <form className="goals-form" onSubmit={submit}>
                <label>For<Select aria-label="Who the goal is for" value={chosen} onChange={event => setWho(event.target.value)}>{targets.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}</Select></label>
                <label>Count<Select aria-label="What to count" value={metric} onChange={event => setMetric(event.target.value)}>{Object.entries(METRIC_NAMES).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</Select></label>
                <label>Each<Select aria-label="Per day, week or month" value={period} onChange={event => setPeriod(event.target.value)}>{Object.entries(PER).map(([key, label]) => <option key={key} value={key}>{label.replace("a ", "")}</option>)}</Select></label>
                <label>Goal<input type="number" min="1" max="100000" value={target} onChange={event => setTarget(event.target.value)} /></label>
                <Button variant="primary" disabled={busy}>{busy ? "Saving…" : "Save goal"}</Button>
              </form>
              {message && <p className="notice" role="status">{message}</p>}
              {data.goals.length > 0 && (
                <ul className="goals-set">
                  {data.goals.map(goal => (
                    <li key={goal.id}>
                      <span>{goalName(goal)}: <strong>{goal.target.toLocaleString()} {METRIC_NAMES[goal.metric].toLowerCase()} {PER[goal.period]}</strong></span>
                      {goal.user_id ? <Badge>Person</Badge> : goal.team_id ? <Badge>Team</Badge> : <Badge>Agency</Badge>}
                      <button type="button" className="text-button" disabled={busy} onClick={() => void save({ metric: goal.metric, period: goal.period, target: 0, ...(goal.team_id ? { team_id: goal.team_id } : {}), ...(goal.user_id ? { user_id: goal.user_id } : {}) }, "Goal removed.")}>Remove</button>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}
        </>
      )}
    </Card>
  );
}
