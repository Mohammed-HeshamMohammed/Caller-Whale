import { useEffect, useMemo, useState } from "react";
import { api } from "./remote/api.ts";
import { useCrm } from "./context.jsx";
import { Badge, Button, Card, DataTable, Modal, Segmented, Select, TimePicker, useTableView } from "./ui.jsx";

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

const STANDARD = { mon: ["09:00", "17:00"], tue: ["09:00", "17:00"], wed: ["09:00", "17:00"], thu: ["09:00", "17:00"], fri: ["09:00", "17:00"] };
const here = () => Intl.DateTimeFormat().resolvedOptions().timeZone || "America/New_York";
/** Every time zone the browser knows, the one given first if it is missing from the list. */
const zones = current => {
  let all = [];
  try { all = Intl.supportedValuesOf("timeZone"); } catch { all = [here()]; }
  return current && !all.includes(current) ? [current, ...all] : all;
};
const shiftWords = sh => {
  const on = DAYS.filter(([key]) => sh?.days?.[key]);
  if (!on.length) return "No shift";
  const first = sh.days[on[0][0]];
  const same = on.every(([key]) => sh.days[key][0] === first[0] && sh.days[key][1] === first[1]);
  return same ? `${on.map(([, label]) => label).join(", ")} · ${first[0]}–${first[1]}` : `${on.length} days, times vary`;
};

/** The window that sets one person's shift: time zone, grace minutes and the hours of each day. It opens on their current shift. */
function ShiftForm({ person, current, onSave, onRemove, onClose }) {
  const [shift, setShift] = useState(() => ({ time_zone: current?.time_zone || here(), grace_minutes: current?.grace_minutes ?? 10, days: current?.days && Object.keys(current.days).length ? current.days : STANDARD }));
  const options = useMemo(() => zones(shift.time_zone), [shift.time_zone]);
  const [busy, setBusy] = useState(false);
  const run = async work => { setBusy(true); await work(); setBusy(false); };
  return (
    <Modal title={`Shift for ${person.name}`} onClose={onClose}>
      <form className="shift-form" onSubmit={event => { event.preventDefault(); void run(() => onSave(shift)); }}>
        <label>Time zone<Select aria-label="Time zone" value={shift.time_zone} onChange={event => setShift(currentShift => ({ ...currentShift, time_zone: event.target.value }))}>{options.map(zone => <option key={zone} value={zone}>{zone.replaceAll("_", " ")}</option>)}</Select></label>
        <label>Late after (minutes of grace)<input type="number" min="0" max="120" value={shift.grace_minutes} onChange={event => setShift(currentShift => ({ ...currentShift, grace_minutes: Number(event.target.value) }))} /></label>
        <div className="shift-days">
          {DAYS.map(([key, label]) => {
            const on = Boolean(shift.days[key]);
            const set = value => setShift(currentShift => { const days = { ...currentShift.days }; if (value) days[key] = value; else delete days[key]; return { ...currentShift, days }; });
            return (
              <div key={key} className="shift-day">
                <label className="qa-check"><input type="checkbox" checked={on} onChange={event => set(event.target.checked ? ["09:00", "17:00"] : null)} /> {label}</label>
                {on && <><TimePicker required aria-label={`${label} start`} value={shift.days[key][0]} onChange={event => set([event.target.value, shift.days[key][1]])} /><span className="muted">to</span><TimePicker required aria-label={`${label} end`} value={shift.days[key][1]} onChange={event => set([shift.days[key][0], event.target.value])} /></>}
              </div>
            );
          })}
        </div>
        <div className="qa-actions">
          <Button type="submit" variant="primary" disabled={busy}>Save shift</Button>
          <Button onClick={onClose}>Cancel</Button>
          {current && <Button disabled={busy} onClick={() => void run(onRemove)}>Remove shift</Button>}
        </div>
      </form>
    </Modal>
  );
}

/** The window that corrects one day's worked time, with the reason the person sees. */
function CorrectForm({ row, who, onSave, onClose }) {
  const start = row.adjusted_minutes ?? row.worked_minutes;
  const [h, setH] = useState(Math.floor(start / 60));
  const [m, setM] = useState(start % 60);
  const [note, setNote] = useState(row.note || "");
  const [error, setError] = useState("");
  const save = event => {
    event.preventDefault();
    const minutes = Number(h) * 60 + Number(m);
    if (!Number.isInteger(minutes) || minutes < 0 || minutes > 1440) return setError("Enter a time from 0 to 24 hours.");
    if (!note.trim()) return setError("A correction needs a reason.");
    void onSave(minutes, note.trim());
  };
  return (
    <Modal title={`Correct ${who}'s ${row.day}`} onClose={onClose}>
      <form className="shift-form" onSubmit={save}>
        <p className="muted">Counted from their status: {hours(row.worked_minutes)}.</p>
        <div className="correct-time">
          <label>Hours<input type="number" min="0" max="24" value={h} onChange={event => setH(event.target.value)} /></label>
          <label>Minutes<input type="number" min="0" max="59" value={m} onChange={event => setM(event.target.value)} /></label>
        </div>
        <label>Why it changed (they see this)<textarea rows={3} maxLength={500} value={note} onChange={event => setNote(event.target.value)} /></label>
        {error && <p className="notice bad" role="alert">{error}</p>}
        <div className="qa-actions"><Button type="submit" variant="primary">Save correction</Button><Button onClick={onClose}>Cancel</Button></div>
      </form>
    </Modal>
  );
}

/** Attendance and timesheets: worked and break time per day from each person's status, against their shift; managers set shifts,
 * correct days and approve them, and anyone can download the rows. */
export function Attendance() {
  const { navigate } = useCrm();
  const [range, setRange] = useState("week");
  const [data, setData] = useState(null);
  const [shifts, setShifts] = useState({});
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [editing, setEditing] = useState("");
  const [correcting, setCorrecting] = useState(null);
  const [again, setAgain] = useState(0);

  useEffect(() => {
    let live = true;
    const days = RANGES.find(item => item.id === range).days;
    const to = new Date();
    const from = new Date(to);
    from.setDate(to.getDate() - (days - 1));
    api.attendance(isoDay(from), isoDay(to)).then(answer => { if (live) { setData(answer); setError(""); } }, reason => live && setError(reason?.message || "Attendance could not be loaded."));
    api.shifts().then(answer => live && setShifts(Object.fromEntries((answer.shifts || []).map(sh => [sh.user_id, sh]))), () => undefined);
    return () => { live = false; };
  }, [range, again]);

  const people = data?.people || [];
  const name = id => people.find(person => person.user_id === id)?.name || "Member";
  const rows = (data?.days || []).slice().sort((a, b) => (a.day === b.day ? name(a.user_id).localeCompare(name(b.user_id)) : b.day.localeCompare(a.day)));
  const manages = id => Boolean(data?.can_manage?.[id]);
  const managed = people.filter(person => manages(person.user_id));
  const counted = row => (row.adjusted_minutes ?? row.worked_minutes);
  const table = useTableView(
    rows,
    {
      day: { value: row => row.day },
      person: { value: row => name(row.user_id) },
      shift: { value: row => row.shift_start || "" },
      started: { value: row => (row.first_available ? new Date(row.first_available).getTime() : 0) },
      worked: { value: row => counted(row) || 0 },
      meeting: { value: row => row.meeting_minutes || 0 },
      break: { value: row => row.break_minutes || 0 },
      approved: { value: row => (row.approved_at ? 1 : 0) },
    },
    "team-timesheets",
  );

  const act = async (work, done) => {
    setMessage("");
    try { await work(); setAgain(n => n + 1); setMessage(done); return true; }
    catch (reason) { setMessage(reason?.message || "That could not be saved."); return false; }
  };
  const approve = row => act(() => api.setTimesheetDay(row.user_id, row.day, { approved: true, adjusted_minutes: row.adjusted_minutes ?? null, note: row.note || "" }), `${name(row.user_id)}'s ${row.day} is approved.`);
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
  const editingPerson = managed.find(person => person.user_id === editing);

  return (
    <Card
      title="Attendance and timesheets"
      subtitle={`Worked time is Taking calls plus Meeting; break time is Break. Days in ${data?.time_zone || "the agency's time zone"}.`}
      action={<Segmented label="Range" value={range} options={RANGES} onChange={setRange} />}
      className="table-card attendance-card"
    >
      {error ? <p className="notice bad" role="alert">{error}</p> : !data ? <p className="muted" role="status">Counting…</p> : (
        <>
          {message && <p className="notice" role="status">{message}</p>}
          <p className="muted attendance-rules">
            Automatic Break after no activity and Off at the end of a shift are set in{" "}
            <button type="button" className="text-link" onClick={() => navigate("settings/statuses")}>Settings · Statuses</button>.
          </p>
          {managed.length > 0 && (
            <div className="attendance-shifts">
              <h3>Shifts</h3>
              <ul>
                {managed.map(person => (
                  <li key={person.user_id}>
                    <span>{person.name}</span>
                    <small className="muted">{shiftWords(shifts[person.user_id])}</small>
                    <button type="button" className="text-button" onClick={() => setEditing(person.user_id)}>{shifts[person.user_id] ? "Change shift" : "Set shift"}</button>
                  </li>
                ))}
              </ul>
            </div>
          )}
          {rows.length === 0 ? <p className="muted">No time recorded in these days. Time is counted once people set their status in the menu under their picture.</p> : (
            <DataTable
              view={table}
              paged
              rowKey={row => row.user_id + row.day}
              columns={[
                { id: "day", label: "Day", cell: row => row.day },
                { id: "person", label: "Person", cell: row => name(row.user_id) },
                { id: "shift", label: "Shift", cell: row => (row.shift_start ? `${row.shift_start}–${row.shift_end}` : "—") },
                { id: "started", label: "Started", cell: row => <>{row.absent ? <Badge tone="danger">Absent</Badge> : clock(row.first_available)}{row.late_minutes > 0 && <small className="late-flag">{row.late_minutes} min late</small>}</> },
                { id: "worked", label: "Worked", cell: row => <>{hours(counted(row))}{row.adjusted_minutes != null && <small title={row.note}>corrected from {hours(row.worked_minutes)}</small>}</> },
                { id: "meeting", label: "Meeting", cell: row => <>{hours(row.meeting_minutes || 0)}{row.meeting_over_limit && <small className="late-flag">over the limit</small>}</> },
                { id: "break", label: "Break", cell: row => hours(row.break_minutes) },
                { id: "approved", label: "Approved", cell: row => (row.approved_at ? <Badge tone="good">Approved</Badge> : "—") },
              ]}
              trailing={{
                head: <span className="sr-only">Action</span>,
                cell: row => manages(row.user_id) && <span className="row-actions"><button type="button" className="text-button" onClick={() => setCorrecting(row)}>Correct</button>{!row.approved_at && <button type="button" className="text-button" onClick={() => void approve(row)}>Approve</button>}</span>,
              }}
            />
          )}
          {rows.length > 0 && <div className="attendance-foot"><Button onClick={download}>Download timesheets (CSV)</Button></div>}
        </>
      )}
      {editingPerson && (
        <ShiftForm
          person={editingPerson}
          current={shifts[editing]}
          onClose={() => setEditing("")}
          onSave={async shift => { if (await act(() => api.setShift(editing, shift), `${editingPerson.name}'s shift is saved.`)) setEditing(""); }}
          onRemove={async () => { if (await act(() => api.setShift(editing, { time_zone: shifts[editing]?.time_zone || here(), days: {} }), "Shift removed.")) setEditing(""); }}
        />
      )}
      {correcting && (
        <CorrectForm
          row={correcting}
          who={name(correcting.user_id)}
          onClose={() => setCorrecting(null)}
          onSave={async (minutes, note) => { if (await act(() => api.setTimesheetDay(correcting.user_id, correcting.day, { adjusted_minutes: minutes, note, approved: false }), "Correction saved. Approve the day when it is right.")) setCorrecting(null); }}
        />
      )}
    </Card>
  );
}
