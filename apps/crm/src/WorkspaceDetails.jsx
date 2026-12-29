import { useEffect, useState } from "react";
import { capability } from "./model.ts";
import { useCrm } from "./context.jsx";
import { api } from "./remote/api.ts";
import { loadGoals, useGoals } from "./remote/goals.ts";
import { roleName, zoneOptions } from "./workspace-settings.ts";
import { Badge, Button, Card, Field, Person, Select } from "./ui.jsx";

const PEOPLE_SHOWN = 6;

/** Settings → Workspace: the agency's name, the time zone its days start in, and how many calls a day everyone aims for. */
export function WorkspaceDetails({ notify }) {
  const { state, dispatch } = useCrm();
  const may = capability(state, "admin");
  const { data: goals } = useGoals();
  const goal = (goals?.goals || []).find(item => !item.team_id && !item.user_id && item.metric === "dials" && item.period === "day")?.target || 0;
  const [name, setName] = useState(state.settings.workspace);
  const [zone, setZone] = useState(state.settings.timezone);
  const [dials, setDials] = useState(null); // null: as the server has it
  const [zones] = useState(() => zoneOptions(state.settings.timezone));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const target = dials ?? (goal ? String(goal) : "");
  const mayGoal = Boolean(goals?.can_set_agency);

  async function save(event) {
    event.preventDefault();
    setSaving(true);
    setError("");
    try {
      const change = { ...(name.trim() !== state.settings.workspace && { name: name.trim() }), ...(zone !== state.settings.timezone && { timezone: zone }) };
      if (Object.keys(change).length) {
        const saved = await api.changeWorkspace(change);
        setName(saved.name);
        dispatch({ type: "REMOTE_WORKSPACE", settings: { workspace: saved.name, timezone: saved.timezone } });
      }
      if (mayGoal && Number(target || 0) !== goal) {
        await api.setGoal({ metric: "dials", period: "day", target: Number(target || 0) });
        await loadGoals();
      }
      setDials(null);
      notify("Workspace settings saved");
    } catch (reason) {
      setError(reason?.message || "The settings could not be saved.");
    }
    setSaving(false);
  }

  return (
    <Card title="Workspace details" subtitle={may ? "" : "Only the owner or an admin changes these."}>
      {error && <p className="notice bad" role="alert">{error}</p>}
      <form className="settings-form" onSubmit={save}>
        <Field label="Workspace name">
          <input value={name} maxLength={200} onChange={event => setName(event.target.value)} disabled={!may} required />
        </Field>
        <Field label="Time zone" help="Days, goals, reports and shifts start at midnight here. Leads are still called by the clock where they live.">
          <Select value={zone} onChange={event => setZone(event.target.value)} disabled={!may} aria-label="Time zone">
            {zones.map(item => (
              <option key={item.id} value={item.id}>
                {item.label}
              </option>
            ))}
          </Select>
        </Field>
        {goals && (
          <Field label="Calls a day for each caller" help="A person's or team's own goal comes first. Empty: no goal.">
            <input type="number" min="0" max="100000" value={target} onChange={event => setDials(event.target.value)} disabled={!mayGoal} />
          </Field>
        )}
        {(may || mayGoal) && (
          <div className="row">
            <Button type="submit" variant="primary" disabled={saving || !name.trim()}>
              {saving ? "Saving…" : "Save settings"}
            </Button>
          </div>
        )}
      </form>
    </Card>
  );
}

/** Who is in the workspace, with a way to the Team page. */
export function WorkspacePeople() {
  const { state, navigate } = useCrm();
  const [all, setAll] = useState(false);
  const people = (state.remote.people || []).filter(person => !person.roles?.every(role => role === "client") || !person.roles?.length);
  const shown = all ? people : people.slice(0, PEOPLE_SHOWN);
  useEffect(() => setAll(false), [state.remote.organizationId]);
  return (
    <Card title="People" subtitle={people.length === 1 ? "1 person works here." : `${people.length} people work here.`}>
      <div className="workspace-members">
        {shown.map(person => (
          <div key={person.id}>
            <Person name={person.name} />
            <Badge>{(person.roles || []).map(roleName).join(", ") || "Member"}</Badge>
          </div>
        ))}
      </div>
      <div className="row settings-actions">
        {people.length > shown.length && <Button onClick={() => setAll(true)}>Show all {people.length}</Button>}
        <Button onClick={() => navigate("team")}>Open Team</Button>
      </div>
    </Card>
  );
}
