import { useEffect, useState } from "react";
import { capability } from "./model.ts";
import { useCrm } from "./context.jsx";
import { api } from "./remote/api.ts";
import { Button, Card, Checkbox, Empty, Field, Modal, Select } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

/** Whether the person may have a report emailed: the owner and admins for anything, a team's lead for their teams (crm-core overview.go). */
export const maySchedule = state => Boolean(state.remote) && (capability(state, "admin") || (state.remote.managedTeamIds || []).length > 0);

const day = (at, timeZone) => new Date(at).toLocaleDateString("en-US", { weekday: "long", month: "short", day: "numeric", timeZone });

/** Reports → Scheduled reports: the totals emailed at the start of each week or month. `adding` opens the form, from the page's own button too. */
export function ReportSchedules({ adding, setAdding, notify }) {
  const { state } = useCrm();
  const [schedules, setSchedules] = useState(null);
  const [clients, setClients] = useState([]);
  const [error, setError] = useState("");
  const [removing, setRemoving] = useState("");
  const load = () => api.reportSchedules().then(setSchedules, reason => setError(reason?.message || "The scheduled reports could not be loaded."));
  useEffect(() => {
    let live = true;
    api.reportSchedules().then(answer => live && setSchedules(answer), reason => live && setError(reason?.message || "The scheduled reports could not be loaded."));
    api.clients().then(answer => live && setClients(answer), () => {});
    return () => {
      live = false;
    };
  }, []);
  const { user, people = [], teams = [] } = state.remote;
  const teamName = id => teams.find(team => team.id === id)?.name || "A team";
  const clientName = id => clients.find(client => client.id === id)?.name || "a client";
  const about = item => [item.team_id ? teamName(item.team_id) : "", item.client_id ? clientName(item.client_id) : ""].filter(Boolean).join(" for ") || "The whole agency";
  const goesTo = item => (item.to_client ? `${clientName(item.client_id)}'s people` : item.created_by === user.id ? "you" : people.find(person => person.id === item.created_by)?.name || "the person who set it");

  async function remove(item) {
    setRemoving(item.id);
    setError("");
    try {
      await api.removeReportSchedule(item.id);
      await load();
      notify("That report is no longer sent");
    } catch (reason) {
      setError(reason?.message || "The report could not be removed.");
    }
    setRemoving("");
  }

  return (
    <>
      <Card title="Scheduled reports" subtitle="Totals by email at the start of each week or month. No names or phone numbers.">
        {error && <p className="notice bad" role="alert">{error}</p>}
        {!schedules && !error && <SkeletonLines />}
        {(schedules || []).map(item => (
          <div className="list-row" key={item.id}>
            <div>
              <strong>
                {item.frequency === "weekly" ? "Every week" : "Every month"} · {about(item)}
              </strong>
              <small>
                Goes to {goesTo(item)} · next on {day(item.next_at, state.settings.timezone)}
              </small>
            </div>
            <Button disabled={removing === item.id} onClick={() => remove(item)}>
              Stop
            </Button>
          </div>
        ))}
        {schedules?.length === 0 && (
          <Empty title="No report is scheduled" action={<Button onClick={() => setAdding(true)}>Schedule report</Button>}>
            Get last week&rsquo;s or last month&rsquo;s totals by email.
          </Empty>
        )}
      </Card>
      {adding && (
        <ScheduleForm
          clients={clients}
          onClose={() => setAdding(false)}
          onSaved={async next => {
            setAdding(false);
            await load();
            notify(`The first report goes out on ${day(next, state.settings.timezone)}`);
          }}
        />
      )}
    </>
  );
}

function ScheduleForm({ clients, onClose, onSaved }) {
  const { state } = useCrm();
  const everyone = capability(state, "admin");
  const led = state.remote.managedTeamIds || [];
  const teams = (state.remote.teams || []).filter(team => everyone || led.includes(team.id));
  const [frequency, setFrequency] = useState("weekly");
  const [team, setTeam] = useState(everyone ? "" : teams[0]?.id || "");
  const [client, setClient] = useState("");
  const [toClient, setToClient] = useState(false);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  // A team's lead chooses among the clients their team works for; the agency's own business is not a client to report to.
  const choices = clients.filter(item => !item.own_business && !item.ended_at && (everyone || (item.team_ids || []).includes(team)));
  const chosen = choices.some(item => item.id === client) ? client : "";
  async function save(event) {
    event.preventDefault();
    setSaving(true);
    setError("");
    try {
      const saved = await api.addReportSchedule({ frequency, team_id: team, client_id: chosen, to_client: Boolean(chosen) && toClient });
      await onSaved(saved.next_at);
    } catch (reason) {
      setError(reason?.message || "The report could not be scheduled.");
      setSaving(false);
    }
  }
  return (
    <Modal title="Schedule a report" onClose={onClose}>
      <form className="settings-form" onSubmit={save}>
        {error && <p className="notice bad" role="alert">{error}</p>}
        <Field label="How often">
          <Select aria-label="How often" value={frequency} onChange={event => setFrequency(event.target.value)}>
            <option value="weekly">Every week, on Monday</option>
            <option value="monthly">Every month, on the 1st</option>
          </Select>
        </Field>
        {(teams.length > 0 || !everyone) && (
          <Field label="About">
            <Select aria-label="About" value={team} onChange={event => setTeam(event.target.value)}>
              {everyone && <option value="">The whole agency</option>}
              {teams.map(item => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </Select>
          </Field>
        )}
        {choices.length > 0 && (
          <Field label="Client">
            <Select aria-label="Client" value={chosen} onChange={event => setClient(event.target.value)}>
              <option value="">Every client</option>
              {choices.map(item => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </Select>
          </Field>
        )}
        {chosen && <Checkbox label="Send it to the client's people instead of me" checked={toClient} onChange={event => setToClient(event.target.checked)} />}
        <p className="muted">{chosen && toClient ? "It goes to the email address each of them signs in with." : `It goes to ${state.remote.user.email || "your email address"}.`}</p>
        <div className="row settings-actions">
          <Button type="submit" variant="primary" disabled={saving}>
            {saving ? "Saving…" : "Schedule report"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
