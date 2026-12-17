import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { Badge, Button, Card, Segmented } from "./ui.jsx";

const RANGES = [
  { id: "week", label: "7 days", days: 7 },
  { id: "two", label: "14 days", days: 14 },
  { id: "month", label: "31 days", days: 31 },
];
const DAYS = [["mon", "Mon"], ["tue", "Tue"], ["wed", "Wed"], ["thu", "Thu"], ["fri", "Fri"], ["sat", "Sat"], ["sun", "Sun"]];
const pad = n => String(n).padStart(2, "0");
const isoDay = date => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
const hours = minutes => (minutes == null ? "—" : `${Math.floor(minutes / 60)}h ${pad(minutes % 60)}m`);
const clock = value => (value ? new Date(value).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : "—");

/** Attendance and timesheets: worked and break time per day from each person's status, against their shift; managers set shifts,
 * correct days and approve them, and anyone can download the rows. */
export function Attendance() {
  const [range, setRange] = useState("week");
  const [data, setData] = useState(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [editing, setEditing] = useState("");
  const [shift, setShift] = useState({ time_zone: Intl.DateTimeFormat().resolvedOptions().timeZone || "America/New_York", grace_minutes: 10, days: { mon: ["09:00", "17:00"], tue: ["09:00", "17:00"], wed: ["09:00", "17:00"], thu: ["09:00", "17:00"], fri: ["09:00", "17:00"] } });
  const [again, setAgain] = useState(0);

  useEffect(() => {
    let live = true;
    const days = RANGES.find(item => item.id === range).days;
    const to = new Date();
    const from = new Date(to);
    from.setDate(to.getDate() - (days - 1));
    api.attendance(isoDay(from), isoDay(to)).then(answer => { if (live) { setData(answer); setError(""); } }, reason => live && setError(reason?.message || "Attendance could not be loaded."));
    return () => { live = false; };
  }, [range, again]);

  const people = data?.people || [];
  const name = id => people.find(person => person.user_id === id)?.name || "Member";
  const rows = (data?.days || []).slice().sort((a, b) => (a.day === b.day ? name(a.user_id).localeCompare(name(b.user_id)) : b.day.localeCompare(a.day)));
  const manages = id => Boolean(data?.can_manage?.[id]);
  const anyManaged = people.some(person => manages(person.user_id));
  const counted = row => (row.adjusted_minutes ?? row.worked_minutes);

  const act = async (work, done) => {
    setMessage("");
    try { await work(); setAgain(n => n + 1); setMessage(done); }
    catch (reason) { setMessage(reason?.message || "That could not be saved."); }
  };
  const approve = row => act(() => api.setTimesheetDay(row.user_id, row.day, { approved: true, adjusted_minutes: row.adjusted_minutes ?? null, note: row.note || "" }), `${name(row.user_id)}'s ${row.day} is approved.`);
  const correct = row => {
    const answer = prompt(`Worked time for ${name(row.user_id)} on ${row.day}, in minutes (counted: ${row.worked_minutes}):`, String(counted(row)));
    if (answer === null) return;
    const minutes = Number(answer);
    if (!Number.isInteger(minutes) || minutes < 0 || minutes > 1440) { setMessage("Enter whole minutes from 0 to 1440."); return; }
    const note = prompt("Why is it changed? (the person sees this)", row.note || "");
    if (!note) { setMessage("A correction needs a reason."); return; }
    void act(() => api.setTimesheetDay(row.user_id, row.day, { adjusted_minutes: minutes, note, approved: false }), "Correction saved. Approve the day when it is right.");
  };
  const saveShift = event => {
    event.preventDefault();
    void act(() => api.setShift(editing, shift), `${name(editing)}'s shift is saved.`).then(() => setEditing(""));
  };
  const download = () => {
    const lines = [["Person", "Day", "Shift", "Started", "Late (min)", "Worked (min)", "Meeting (min)", "Break (min)", "Corrected (min)", "Note", "Approved"].join(",")];
    for (const row of rows) {
      lines.push([name(row.user_id), row.day, row.shift_start ? `${row.shift_start}-${row.shift_end}` : "", row.first_available ? new Date(row.first_available).toISOString() : "", row.late_minutes, row.worked_minutes, row.meeting_minutes || 0, row.break_minutes, row.adjusted_minutes ?? "", (row.note || "").replaceAll('"', "'"), row.approved_at ? "yes" : "no"].map(value => `"${String(value)}"`).join(","));
    }
    const link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([lines.join("\n") + "\n"], { type: "text/csv" }));
    link.download = `timesheets-${data?.from}-to-${data?.to}.csv`;
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 1000);
  };

  return (
    <Card
      title="Attendance and timesheets"
      subtitle={`Worked time is time Taking calls or in a Meeting (Meeting is also shown apart), break time is time on Break (days in ${data?.time_zone || "the agency's time zone"}). A status left on counts at most 12 hours.`}
      action={<Segmented label="Range" value={range} options={RANGES} onChange={setRange} />}
      className="table-card attendance-card"
    >
      {error ? <p className="notice bad" role="alert">{error}</p> : !data ? <p className="muted" role="status">Counting…</p> : (
        <>
          {message && <p className="notice" role="status">{message}</p>}
          {editing && (
            <form className="shift-form" onSubmit={saveShift}>
              <h3>Shift for {name(editing)}</h3>
              <label>Time zone<input value={shift.time_zone} onChange={event => setShift(current => ({ ...current, time_zone: event.target.value }))} placeholder="America/New_York" /></label>
              <label>Late after (minutes of grace)<input type="number" min="0" max="120" value={shift.grace_minutes} onChange={event => setShift(current => ({ ...current, grace_minutes: Number(event.target.value) }))} /></label>
              <div className="shift-days">
                {DAYS.map(([key, label]) => {
                  const on = Boolean(shift.days[key]);
                  const set = value => setShift(current => { const days = { ...current.days }; if (value) days[key] = value; else delete days[key]; return { ...current, days }; });
                  return (
                    <div key={key} className="shift-day">
                      <label className="qa-check"><input type="checkbox" checked={on} onChange={event => set(event.target.checked ? ["09:00", "17:00"] : null)} /> {label}</label>
                      {on && <><input type="time" aria-label={`${label} start`} value={shift.days[key][0]} onChange={event => set([event.target.value, shift.days[key][1]])} /><input type="time" aria-label={`${label} end`} value={shift.days[key][1]} onChange={event => set([shift.days[key][0], event.target.value])} /></>}
                    </div>
                  );
                })}
              </div>
              <div className="qa-actions"><Button variant="primary">Save shift</Button><Button onClick={() => setEditing("")}>Cancel</Button>{anyManaged && <Button onClick={() => void act(() => api.setShift(editing, { time_zone: shift.time_zone, days: {} }), "Shift removed.").then(() => setEditing(""))}>Remove shift</Button>}</div>
            </form>
          )}
          {anyManaged && (
            <p className="muted attendance-people">Shifts: {people.filter(person => manages(person.user_id)).map(person => <button key={person.user_id} type="button" className="text-button" onClick={() => setEditing(person.user_id)}>{person.name}</button>)}</p>
          )}
          {rows.length === 0 ? <p className="muted">No time recorded in these days. Time is counted once people set their status in the menu under their picture.</p> : (
            <div className="table-scroll">
              <table>
                <thead><tr><th>Day</th><th>Person</th><th>Shift</th><th>Started</th><th>Worked</th><th>Meeting</th><th>Break</th><th>Approved</th><th><span className="sr-only">Action</span></th></tr></thead>
                <tbody>
                  {rows.map(row => (
                    <tr key={row.user_id + row.day}>
                      <td>{row.day}</td>
                      <td>{name(row.user_id)}</td>
                      <td>{row.shift_start ? `${row.shift_start}–${row.shift_end}` : "—"}</td>
                      <td>{row.absent ? <Badge tone="danger">Absent</Badge> : clock(row.first_available)}{row.late_minutes > 0 && <small className="late-flag">{row.late_minutes} min late</small>}</td>
                      <td>{hours(counted(row))}{row.adjusted_minutes != null && <small title={row.note}>corrected from {hours(row.worked_minutes)}</small>}</td>
                      <td>{hours(row.meeting_minutes || 0)}{row.meeting_over_limit && <small className="late-flag">over the limit</small>}</td>
                      <td>{hours(row.break_minutes)}</td>
                      <td>{row.approved_at ? <Badge tone="good">Approved</Badge> : "—"}</td>
                      <td>{manages(row.user_id) && <span className="row-actions"><button type="button" className="text-button" onClick={() => correct(row)}>Correct</button>{!row.approved_at && <button type="button" className="text-button" onClick={() => void approve(row)}>Approve</button>}</span>}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {rows.length > 0 && <div className="attendance-foot"><Button onClick={download}>Download timesheets (CSV)</Button></div>}
        </>
      )}
    </Card>
  );
}
