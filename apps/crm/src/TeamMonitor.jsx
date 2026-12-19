import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { Badge, Button, Card, DataTable, Segmented, useTableView } from "./ui.jsx";

const RANGES = [
  { id: "today", label: "Today", days: 1 },
  { id: "week", label: "7 days", days: 7 },
  { id: "month", label: "30 days", days: 30 },
];

const ACTIONS = {
  "call.recorded": "Logged a call",
  "lead.created": "Added a lead",
  "lead.updated": "Updated a lead",
  "lead.assigned": "Assigned a lead",
  "lead.archived": "Archived a lead",
  "lead.restored": "Restored a lead",
  "lead.deleted": "Deleted a lead",
  "lead.shared": "Shared a lead",
  "note.added": "Wrote a note",
  "note.edited": "Edited a note",
  "note.deleted": "Deleted a note",
  "task.created": "Created a task",
  "task.updated": "Updated a task",
  "task.completed": "Completed a task",
  "task.deleted": "Deleted a task",
};

const day = date => {
  const pad = n => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
};
const when = value => (value ? new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const percent = (part, whole) => (whole ? `${Math.round((part / whole) * 100)}%` : "—");
/** "Today 14:02", "Yesterday 09:10", or "Dec 17" for older ones. */
const recently = value => {
  if (!value) return "—";
  const date = new Date(value);
  const days = Math.round((new Date().setHours(0, 0, 0, 0) - new Date(date).setHours(0, 0, 0, 0)) / 86400000);
  const time = date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  return days === 0 ? `Today ${time}` : days === 1 ? `Yesterday ${time}` : date.toLocaleDateString([], { month: "short", day: "numeric", ...(date.getFullYear() === new Date().getFullYear() ? {} : { year: "numeric" }) });
};
const ROLE_NAMES = { owner: "Agency owner", solo: "Solo operator", manager: "Team manager", caller: "Caller", closer: "Acquisitions / closer" };

/** What each person the viewer manages did over a range of days, from the server, with their recent activity on demand. An agency
 * owner sees everyone, a team manager the callers and closers of their own teams, anyone else themself. */
export function TeamMonitor() {
  const [range, setRange] = useState("week");
  const [data, setData] = useState(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState("");
  const [activity, setActivity] = useState({ user: "", events: [], loading: false, error: "" });

  useEffect(() => {
    let live = true;
    const days = RANGES.find(item => item.id === range).days;
    const to = new Date();
    const from = new Date(to);
    from.setDate(to.getDate() - (days - 1));
    setError("");
    api.memberStats(day(from), day(to)).then(answer => live && setData(answer), reason => live && setError(reason?.message || "The team's numbers could not be loaded."));
    return () => {
      live = false;
    };
  }, [range]);

  useEffect(() => {
    if (!open) return;
    let live = true;
    setActivity({ user: open, events: [], loading: true, error: "" });
    api.memberActivity(open).then(
      answer => live && setActivity({ user: open, events: answer.events || [], loading: false, error: "" }),
      reason => live && setActivity({ user: open, events: [], loading: false, error: reason?.message || "Activity could not be loaded." }),
    );
    return () => {
      live = false;
    };
  }, [open]);

  const totals = new Map((data?.totals || []).map(row => [row.user_id, row]));
  const rows = (data?.people || []).map(person => ({ ...person, ...(totals.get(person.user_id) || {}) }));
  const sum = key => rows.reduce((total, row) => total + (row[key] || 0), 0);
  const n = value => (value || 0).toLocaleString();
  const table = useTableView(
    rows,
    {
      person: { value: row => row.name },
      calls: { value: row => row.dials || 0 },
      reached: { value: row => row.connects || 0 },
      qualified: { value: row => row.qualified || 0 },
      callbacks: { value: row => row.callbacks || 0 },
      bad: { value: row => (row.bad_numbers || 0) + (row.do_not_call || 0) },
      worked: { value: row => row.leads_worked || 0 },
      held: { value: row => row.leads_held || 0 },
      done: { value: row => row.tasks_done || 0 },
      open: { value: row => row.tasks_open || 0 },
      last: { value: row => (row.last_active ? new Date(row.last_active).getTime() : 0) },
    },
    "team-activity",
    // The less used counts start hidden; "Columns" brings them back.
    ["callbacks", "bad", "worked", "held", "open"],
  );
  const download = () => {
    const cell = value => `"${String(value ?? "").replaceAll('"', "'")}"`;
    const lines = [["Person", "Calls", "Reached", "Qualified", "Callbacks", "Wrong numbers", "Do not call", "Leads worked", "Leads held", "Tasks done", "Open tasks", "Overdue tasks", "Last active"].join(",")];
    for (const row of rows) lines.push([row.name, row.dials, row.connects, row.qualified, row.callbacks, row.bad_numbers, row.do_not_call, row.leads_worked, row.leads_held, row.tasks_done, row.tasks_open, row.tasks_overdue, row.last_active || ""].map(cell).join(","));
    const link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([lines.join("\n") + "\n"], { type: "text/csv" }));
    link.download = `team-results-${data?.from || ""}-to-${data?.to || ""}.csv`;
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 1000);
  };
  const recent = row => (
    <div className="team-activity" aria-live="polite">
      <h3>Recent activity · {row.name}</h3>
      {activity.loading ? (
        <p className="muted">Loading…</p>
      ) : activity.error ? (
        <p className="notice bad">{activity.error}</p>
      ) : activity.events.length === 0 ? (
        <p className="muted">Nothing recorded yet.</p>
      ) : (
        <ul>
          {activity.events.map(event => (
            <li key={event.id}>
              <span>
                {ACTIONS[event.action] || event.action}
                {event.outcome ? ` · ${event.outcome}` : ""}
                {event.stage && event.action === "lead.updated" ? ` · ${event.stage}` : ""}
                {event.lead_name ? ` · ${event.lead_name}` : ""}
              </span>
              <small>{when(event.at)}</small>
            </li>
          ))}
        </ul>
      )}
    </div>
  );

  return (
    <Card
      title="Results"
      subtitle={rows.length > 1 ? "What each person you manage did, counted from their calls, notes and tasks." : "What you did, counted from your calls, notes and tasks."}
      action={<div className="attendance-actions"><Segmented label="Range" value={range} options={RANGES} onChange={setRange} />{rows.length > 0 && <Button onClick={download}>Download CSV</Button>}</div>}
      className="table-card team-monitor"
    >
      {error ? (
        <p className="notice bad" role="alert">{error}</p>
      ) : !data ? (
        <p className="muted" role="status">Counting…</p>
      ) : (
        <>
          <ul className="stat-strip" aria-label="Totals for these days">
            <li><span>Calls</span><strong>{n(sum("dials"))}</strong></li>
            <li><span>Reached</span><strong>{n(sum("connects"))}</strong><small>{percent(sum("connects"), sum("dials"))} of calls</small></li>
            <li><span>Qualified</span><strong>{n(sum("qualified"))}</strong></li>
            <li><span>Tasks done</span><strong>{n(sum("tasks_done"))}</strong></li>
            <li className={sum("tasks_overdue") ? "is-warn" : ""}><span>Overdue tasks</span><strong>{n(sum("tasks_overdue"))}</strong><small>{n(sum("tasks_open"))} open</small></li>
          </ul>
          <DataTable
            view={table}
            rowKey={row => row.user_id}
            rowClass={row => (open === row.user_id ? "selected" : "")}
            detail={row => (open === row.user_id ? recent(row) : null)}
            columns={[
              {
                id: "person",
                label: "Person",
                cell: row => (
                  <>
                    <button type="button" className="text-link" onClick={() => setOpen(open === row.user_id ? "" : row.user_id)} aria-expanded={open === row.user_id} title="Show their recent activity">
                      {open === row.user_id ? "▾" : "▸"} {row.name}
                    </button>
                    <small>
                      {row.roles.map(role => ROLE_NAMES[role] || role).join(", ")}
                      {row.team_name ? ` · ${row.team_name}` : ""}
                    </small>
                    {row.suspended && <Badge tone="peach">Suspended</Badge>}
                  </>
                ),
              },
              { id: "calls", label: "Calls", cell: row => n(row.dials) },
              { id: "reached", label: "Reached", cell: row => <>{n(row.connects)} <small>{percent(row.connects, row.dials)}</small>{row.dials > 0 && <span className="pct-bar" aria-hidden="true"><i style={{ width: `${Math.min(100, Math.round((row.connects / row.dials) * 100))}%` }} /></span>}</> },
              { id: "qualified", label: "Qualified", cell: row => n(row.qualified) },
              { id: "callbacks", label: "Callbacks", cell: row => n(row.callbacks) },
              { id: "bad", label: "Wrong / DNC", cell: row => `${n(row.bad_numbers)} / ${n(row.do_not_call)}` },
              { id: "worked", label: "Leads worked", cell: row => n(row.leads_worked) },
              { id: "held", label: "Leads held", cell: row => n(row.leads_held) },
              { id: "done", label: "Tasks done", cell: row => n(row.tasks_done) },
              { id: "open", label: "Open tasks", cell: row => <>{n(row.tasks_open)}{row.tasks_overdue ? <small> {row.tasks_overdue} overdue</small> : null}</> },
              { id: "last", label: "Last active", cell: row => recently(row.last_active) },
            ]}
          />
        </>
      )}
    </Card>
  );
}
