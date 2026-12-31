import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { Button, Card, Checkbox, Field } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

/** Settings → Statuses: when a person's status changes on its own (D427). The owner or an admin sets it. */
export function StatusRules({ notify }) {
  const [rules, setRules] = useState(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  useEffect(() => {
    let live = true;
    api.statusRules().then(answer => live && setRules(answer), reason => live && setError(reason?.message || "The rules could not be loaded."));
    return () => {
      live = false;
    };
  }, []);
  async function save(event) {
    event.preventDefault();
    setSaving(true);
    setError("");
    try {
      setRules(await api.saveStatusRules({ idle_break_minutes: Number(rules.idle_break_minutes) || 0, off_after_shift: rules.off_after_shift }));
      notify("Status rules saved.");
    } catch (reason) {
      setError(reason?.message || "The rules could not be saved.");
    } finally {
      setSaving(false);
    }
  }
  return (
    <Card title="Statuses" subtitle="Everyone picks Taking calls, Break, Meeting or Off in the menu under their picture. Only Taking calls gets calls and can call; Meeting counts as work time.">
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!rules ? (
        !error && <SkeletonLines />
      ) : (
        <form className="status-rules" onSubmit={save}>
          <Field label="Go on Break after this many minutes with no call, click or typing (0: never)" help="Those minutes are not counted as work: the Break starts when they stopped. With the CRM closed, nothing is counted either.">
            <input type="number" min="0" max="240" value={rules.idle_break_minutes} onChange={event => setRules({ ...rules, idle_break_minutes: event.target.value })} />
          </Field>
          <Checkbox
            checked={rules.off_after_shift}
            onChange={event => setRules({ ...rules, off_after_shift: event.target.checked })}
            label="Go Off when a person's shift ends (after its grace minutes). They can go back to Taking calls to work late."
          />
          <div className="row">
            <Button type="submit" variant="primary" disabled={saving}>
              {saving ? "Saving…" : "Save"}
            </Button>
          </div>
        </form>
      )}
    </Card>
  );
}
