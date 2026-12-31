import { useEffect, useState } from "react";
import { useCrm } from "./context.jsx";
import { handsOff } from "./model.ts";
import { api } from "./remote/api.ts";
import { Button, Card, Checkbox } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const START = { missed_call_days: 1, handoff_wait_hours: 24 };

/** Settings → Follow-up rules: what the CRM does by itself after a missed call, a waiting handoff and a qualified lead (crm-core followups.go). */
export function FollowUpRules({ notify }) {
  const { state, dispatch } = useCrm();
  const [rules, setRules] = useState(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  useEffect(() => {
    let live = true;
    api.followUpRules().then(answer => live && setRules(answer), reason => live && setError(reason?.message || "The rules could not be loaded."));
    return () => {
      live = false;
    };
  }, []);
  async function save(event) {
    event.preventDefault();
    setSaving(true);
    setError("");
    try {
      const saved = await api.saveFollowUpRules({
        missed_call_days: Number(rules.missed_call_days) || 0,
        handoff_wait_hours: Number(rules.handoff_wait_hours) || 0,
        qualified_task: rules.qualified_task,
      });
      setRules(saved);
      dispatch({ type: "REMOTE_WORKSPACE", settings: { missedCallDays: saved.missed_call_days } });
      notify("Follow-up rules saved");
    } catch (reason) {
      setError(reason?.message || "The rules could not be saved.");
    }
    setSaving(false);
  }
  const locked = !rules?.can_change;
  const number = (key, max, unit, rule) => (
    <label className="rule-number">
      <input type="number" aria-label={`${rule}: ${unit}`} min="1" max={max} required value={rules[key]} disabled={locked} onChange={event => setRules({ ...rules, [key]: event.target.value === "" ? "" : Number(event.target.value) })} />
      <span>{unit}</span>
    </label>
  );
  const isOn = key => rules[key] !== 0 && rules[key] !== false;
  const onOff = (key, rule) => (
    <Checkbox label={isOn(key) ? "On" : "Off"} aria-label={rule} checked={isOn(key)} disabled={locked} onChange={event => setRules({ ...rules, [key]: key in START ? (event.target.checked ? START[key] : 0) : event.target.checked })} />
  );
  return (
    <Card title="Follow-up rules" subtitle={rules && locked ? "What happens by itself. The owner or an admin changes these." : "What happens by itself, so no lead is forgotten."}>
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!rules ? (
        !error && <SkeletonLines />
      ) : (
        <form onSubmit={save}>
          <div className="rule-row">
            <div>
              <strong>Try missed calls again</strong>
              <p>When a call reaches voicemail or nobody answers, the lead gets a next call for later.</p>
            </div>
            {rules.missed_call_days !== 0 && number("missed_call_days", 30, "days later", "Try missed calls again")}
            {onOff("missed_call_days", "Try missed calls again")}
          </div>
          {handsOff(state) && <div className="rule-row">
            <div>
              <strong>Remind about waiting handoffs</strong>
              <p>When nobody answers a handoff in time, the team's lead gets a task to sort it out.</p>
            </div>
            {rules.handoff_wait_hours !== 0 && number("handoff_wait_hours", 336, "hours to answer", "Remind about waiting handoffs")}
            {onOff("handoff_wait_hours", "Remind about waiting handoffs")}
          </div>}
          <div className="rule-row">
            <div>
              <strong>Start the deal when a lead is qualified</strong>
              <p>Whoever has the lead gets the task &ldquo;Start the deal&rdquo;.</p>
            </div>
            {onOff("qualified_task", "Start the deal when a lead is qualified")}
          </div>
          {!locked && (
            <div className="row settings-actions">
              <Button type="submit" variant="primary" disabled={saving}>
                {saving ? "Saving…" : "Save rules"}
              </Button>
            </div>
          )}
        </form>
      )}
    </Card>
  );
}
