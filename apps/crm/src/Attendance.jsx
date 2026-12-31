import { today } from "./data.ts";
import { useEffect, useMemo, useState } from "react";
import { api } from "./remote/api.ts";
import { useCrm } from "./context.jsx";
import { capability } from "./model.ts";
import { Badge, Button, Card, DataTable, Modal, Segmented, Select, SubTabs, TimePicker, downloadCsv, useTableView } from "./ui.jsx";

const RANGES = [
  { id: "week", label: "7 days", days: 7 },
  { id: "two", label: "14 days", days: 14 },
  { id: "month", label: "31 days", days: 31 },
  { id: "this", label: "This week" },
  { id: "last", label: "Last week" },
];
/** The first and last day of a range: the last N days, or a week from Monday (this one up to today, or the whole last one). */
const spanOf = id => {
  const item = RANGES.find(range => range.id === id);
  const to = new Date(today() + "T12:00:00"); // the agency's day, not the device's
  const from = new Date(to);
  if (item.days) { from.setDate(to.getDate() - (item.days - 1)); return [from, to]; }
  from.setDate(to.getDate() - ((to.getDay() + 6) % 7) - (id === "last" ? 7 : 0));
  if (id === "last") { const end = new Date(from); end.setDate(from.getDate() + 6); return [from, end]; }
  return [from, to];
};
const LONG_BREAK = 360; // minutes: a Break this long on one day is likely a status left on Break
const DAYS = [["mon", "Mon"], ["tue", "Tue"], ["wed", "Wed"], ["thu", "Thu"], ["fri", "Fri"], ["sat", "Sat"], ["sun", "Sun"]];
const pad = n => String(n).padStart(2, "0");
const isoDay = date => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
const hours = minutes => (minutes == null ? "—" : `${Math.floor(minutes / 60)}h ${pad(minutes % 60)}m`);
/** A time of day in the agency's time zone, the zone the days are cut in, so a day and its Started time agree. */
const clock = (value, zone) => {
  if (!value) return "—";
  try { return new Date(value).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", timeZone: zone || undefined }); }
  catch { return new Date(value).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }); }
};
/** "Fri, Dec 18" (with the year when it is not this one) from "2026-12-18". */
const dayWords = iso => {
  const date = new Date(`${String(iso).slice(0, 10)}T12:00:00`);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleDateString([], date.getFullYear() === new Date().getFullYear() ? { weekday: "short", month: "short", day: "numeric" } : { weekday: "short", month: "short", day: "numeric", year: "numeric" });
};
/** The day a moment was, by the agency's clock and not the device's or the server's. */
const dayOf = (value, zone) => {
  try { return new Date(value).toLocaleDateString("en-CA", { timeZone: zone || undefined }); }
  catch { return isoDay(new Date(value)); }
};
const counted = row => (row.adjusted_minutes ?? row.worked_minutes);
const dayCount = (n, one) => `${n} ${one}${n === 1 ? "" : "s"}`;

const STANDARD = { mon: ["09:00", "17:00"], tue: ["09:00", "17:00"], wed: ["09:00", "17:00"], thu: ["09:00", "17:00"], fri: ["09:00", "17:00"] };
/** Every time zone the browser knows, the one given first if it is missing from the list. */
const zones = current => {
  let all = [];
  try { all = Intl.supportedValuesOf("timeZone"); } catch { /* an old browser: the one given is all there is */ }
  return current && !all.includes(current) ? [current, ...all] : all;
};
/** The days and hours of a shift on two short lines: "Mon–Fri · 09:00–17:00" and "America/New_York · 10 min grace". */
const shiftLines = sh => {
  if (!sh) return null;
  const on = DAYS.filter(([key]) => sh.days?.[key]);
  if (!on.length) return null;
  const first = sh.days[on[0][0]];
  const same = on.every(([key]) => sh.days[key][0] === first[0] && sh.days[key][1] === first[1]);
  const keys = on.map(([key]) => key);
  const run = keys.length > 2 && keys.every((key, i) => DAYS.findIndex(([k]) => k === key) === DAYS.findIndex(([k]) => k === keys[0]) + i);
  const label = run ? `${on[0][1]}–${on[on.length - 1][1]}` : on.map(([, name]) => name).join(", ");
  return [same ? `${label} · ${first[0]}–${first[1]}` : `${dayCount(on.length, "day")} a week, hours vary`, `${sh.time_zone || "Agency time zone"} · ${sh.grace_minutes ?? 0} min grace`];
};

/** How a day splits between calls, meetings and break, as one bar. */
function Split({ row }) {
  const meeting = row.meeting_minutes || 0;
  const calls = Math.max(0, (row.worked_minutes || 0) - meeting);
  const rest = row.break_minutes || 0;
  const total = calls + meeting + rest;
  if (!total) return <span className="muted">—</span>;
  const width = value => `${(value / total) * 100}%`;
  return (
    <span className="split-bar" role="img" aria-label={`${hours(calls)} on calls, ${hours(meeting)} in meetings, ${hours(rest)} on break`}>
      <i className="split-calls" style={{ width: width(calls) }} /><i className="split-meeting" style={{ width: width(meeting) }} /><i className="split-break" style={{ width: width(rest) }} />
    </span>
  );
}

/** The window that sets one person's shift: time zone, grace minutes and the hours of each day. It opens on their current shift. */
function ShiftForm({ person, current, zone, onSave, onRemove, onClose }) {
  const [shift, setShift] = useState(() => ({ time_zone: current?.time_zone || zone, grace_minutes: current?.grace_minutes ?? 10, days: current?.days && Object.keys(current.days).length ? current.days : STANDARD }));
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
  const { state, navigate } = useCrm();
  const [range, setRange] = useState("week");
  const [data, setData] = useState(null);
  const [shifts, setShifts] = useState({});
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [editing, setEditing] = useState("");
  const [correcting, setCorrecting] = useState(null);
  const [again, setAgain] = useState(0);
  const [by, setBy] = useState("day");
  const [section, setSection] = useState("sheets");
  const [picked, setPicked] = useState({});

  useEffect(() => {
    let live = true;
    const [from, to] = spanOf(range);
    setPicked({});
    api.attendance(isoDay(from), isoDay(to)).then(answer => { if (live) { setData(answer); setError(""); } }, reason => live && setError(reason?.message || "Attendance could not be loaded."));
    api.shifts().then(answer => live && setShifts(Object.fromEntries((answer.shifts || []).map(sh => [sh.user_id, sh]))), () => undefined);
    return () => { live = false; };
  }, [range, again]);

  const people = data?.people || [];
  const name = id => people.find(person => person.user_id === id)?.name || "Member";
  const rows = (data?.days || []).slice().sort((a, b) => (a.day === b.day ? name(a.user_id).localeCompare(name(b.user_id)) : b.day.localeCompare(a.day)));
  const manages = id => Boolean(data?.can_manage?.[id]);
  const managed = people.filter(person => manages(person.user_id));
  const zone = data?.time_zone || "America/New_York"; // the agency's, which a new shift starts with too
  const rowId = row => `${row.user_id}|${row.day}`;
  const pending = rows.filter(row => manages(row.user_id) && !row.approved_at);
  const pickedRows = rows.filter(row => picked[rowId(row)]);
  const togglePick = row => setPicked(list => { const next = { ...list }; if (next[rowId(row)]) delete next[rowId(row)]; else next[rowId(row)] = true; return next; });
  const totals = rows.reduce((sum, row) => ({
    worked: sum.worked + (counted(row) || 0), meeting: sum.meeting + (row.meeting_minutes || 0), rest: sum.rest + (row.break_minutes || 0),
    late: sum.late + (row.late_minutes > 0 ? 1 : 0), absent: sum.absent + (row.absent ? 1 : 0),
  }), { worked: 0, meeting: 0, rest: 0, late: 0, absent: 0 });
  const people_rows = Object.values(rows.reduce((groups, row) => {
    const g = groups[row.user_id] || (groups[row.user_id] = { user_id: row.user_id, days: 0, worked: 0, meeting: 0, rest: 0, late: 0, absent: 0, waiting: 0 });
    g.days += 1; g.worked += counted(row) || 0; g.meeting += row.meeting_minutes || 0; g.rest += row.break_minutes || 0;
    g.late += row.late_minutes > 0 ? 1 : 0; g.absent += row.absent ? 1 : 0; g.waiting += row.approved_at ? 0 : 1;
    return groups;
  }, {}));
  const peopleTable = useTableView(
    people_rows,
    {
      person: { value: row => name(row.user_id) }, days: { value: row => row.days }, worked: { value: row => row.worked }, meeting: { value: row => row.meeting },
      break: { value: row => row.rest }, late: { value: row => row.late }, absent: { value: row => row.absent }, waiting: { value: row => row.waiting },
    },
    "team-timesheets-people",
  );
  const table = useTableView(
    rows,
    {
      day: { value: row => row.day },
      person: { value: row => name(row.user_id) },
      split: { value: row => (row.worked_minutes || 0) + (row.break_minutes || 0) },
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
  const approveMany = list => act(() => api.approveTimesheetDays(list.map(row => ({ user_id: row.user_id, day: row.day }))), `${dayCount(list.length, "day")} approved.`);
  const anyShift = Object.keys(shifts).length > 0;
  const download = () => {
    const lines = [["Person", "Day", "Shift", "Started", "Late (min)", "Worked (min)", "Meeting (min)", "Break (min)", "Corrected (min)", "Note", "Approved"]];
    for (const row of rows) {
      lines.push([name(row.user_id), row.day, row.shift_start ? `${row.shift_start}-${row.shift_end}` : "", row.first_available ? new Date(row.first_available).toISOString() : "", row.late_minutes, row.worked_minutes, row.meeting_minutes || 0, row.break_minutes, row.adjusted_minutes ?? "", row.note || "", row.approved_at ? "yes" : "no"]);
    }
    downloadCsv(`timesheets-${data?.from}-to-${data?.to}.csv`, lines);
  };
  const editingPerson = managed.find(person => person.user_id === editing);

  return (
    <Card
      title="Attendance and timesheets"
      subtitle="Worked = Taking calls + Meeting · Break = Break"
      action={section === "sheets" && <div className="attendance-actions"><span className="attendance-zone" title="Days start and end at midnight in this zone">Days in {zone || "the agency's time zone"}</span><Segmented label="Range" value={range} options={RANGES} onChange={setRange} />{rows.length > 0 && <Button onClick={download}>Download CSV</Button>}</div>}
      className="table-card attendance-card"
    >
      {error ? <p className="notice bad" role="alert">{error}</p> : !data ? <p className="muted" role="status">Counting…</p> : (
        <>
          {message && <p className="notice" role="status">{message}</p>}
          {managed.length > 0 && (
            <SubTabs
              label="Attendance sections"
              value={section}
              onChange={setSection}
              options={[{ id: "sheets", label: "Timesheets" }, { id: "shifts", label: "Shifts", note: `${managed.filter(person => shifts[person.user_id]).length} of ${managed.length} set` }]}
            />
          )}
          {section === "shifts" && managed.length > 0 && (
            <div className="attendance-section">
              <p className="muted attendance-rules">
                A shift says when someone is expected. Without one, lateness is not counted. Time stops by itself when somebody stops working or closes the CRM. How soon, and Off at the end of a shift, are set in{" "}
                {capability(state, "admin") ? <button type="button" className="text-link" onClick={() => navigate("settings/statuses")}>Settings · Statuses</button> : "Settings · Statuses, by the agency's owner"}.
              </p>
              <div className="table-scroll"><table className="shift-table">
                <thead><tr><th scope="col">Person</th><th scope="col">Days and hours</th><th scope="col">Time zone</th><th scope="col">Grace</th><th scope="col"><span className="sr-only">Action</span></th></tr></thead>
                <tbody>
                  {managed.map(person => {
                    const lines = shiftLines(shifts[person.user_id]);
                    const sh = shifts[person.user_id];
                    return (
                      <tr key={person.user_id}>
                        <td><strong>{person.name}</strong></td>
                        {lines ? <>
                          <td>{lines[0]}</td><td>{sh.time_zone || "Agency time zone"}</td><td>{sh.grace_minutes ?? 0} min</td>
                        </> : <td colSpan={3} className="muted">No shift</td>}
                        <td className="shift-action"><Button variant={lines ? "" : "primary"} onClick={() => setEditing(person.user_id)}>{lines ? "Change shift" : "Set shift"}</Button></td>
                      </tr>
                    );
                  })}
                </tbody>
              </table></div>
            </div>
          )}
          {section === "sheets" && (
            <div className="attendance-section">
            {rows.length > 0 && (
              <ul className="timesheet-totals" aria-label="Totals for these days">
                <li><span>Worked</span><strong>{hours(totals.worked)}</strong></li>
                <li><span>Meeting</span><strong>{hours(totals.meeting)}</strong></li>
                <li><span>Break</span><strong>{hours(totals.rest)}</strong></li>
                <li className={totals.late ? "is-warn" : ""}><span>Late days</span><strong>{totals.late}</strong></li>
                <li className={totals.absent ? "is-warn" : ""}><span>Absent days</span><strong>{totals.absent}</strong></li>
                <li className={pending.length ? "is-warn" : ""}><span>To approve</span><strong>{pending.length}</strong></li>
              </ul>
            )}
            {rows.length > 0 && (
              <div className="attendance-tools">
                <Segmented label="Group" value={by} options={[{ id: "day", label: "By day" }, { id: "person", label: "By person" }]} onChange={setBy} />
                {pending.length > 0 && by === "day" && pickedRows.length === 0 && <span className="attendance-pending"><span>{dayCount(pending.length, "day")} waiting for approval</span><Button onClick={() => setPicked(Object.fromEntries(pending.map(row => [rowId(row), true])))}>Pick all {pending.length}</Button></span>}
              </div>
            )}
            {pickedRows.length > 0 && (
              <div className="attendance-bulk" role="region" aria-label="Picked days">
                <strong>{dayCount(pickedRows.length, "day")} picked</strong>
                <Button variant="primary" onClick={() => void approveMany(pickedRows)}>Approve picked</Button>
                <button type="button" className="text-button" onClick={() => setPicked({})}>Clear</button>
              </div>
            )}
            {rows.length === 0 ? <p className="muted attendance-empty">No time recorded in these days. Time counts once people set their status, in the menu under their picture.</p> : by === "person" ? (
              <DataTable
                view={peopleTable}
                rowKey={row => row.user_id}
                columns={[
                  { id: "person", label: "Person", cell: row => name(row.user_id) },
                  { id: "days", label: "Days", cell: row => row.days },
                  { id: "worked", label: "Worked", cell: row => hours(row.worked) },
                  { id: "meeting", label: "Meeting", cell: row => hours(row.meeting) },
                  { id: "break", label: "Break", cell: row => hours(row.rest) },
                  { id: "late", label: "Late days", cell: row => (row.late ? <span className="late-flag">{row.late}</span> : 0) },
                  { id: "absent", label: "Absent days", cell: row => (row.absent ? <span className="late-flag">{row.absent}</span> : 0) },
                  { id: "waiting", label: "To approve", cell: row => (row.waiting ? <Badge>{row.waiting}</Badge> : <Badge tone="good">All approved</Badge>) },
                ]}
                trailing={{
                  head: <span className="sr-only">Action</span>,
                  cell: row => manages(row.user_id) && row.waiting > 0 && <Button onClick={() => void approveMany(rows.filter(day => day.user_id === row.user_id && !day.approved_at))}>Approve {row.waiting}</Button>,
                }}
              />
            ) : (
              <DataTable
                view={table}
                paged
                rowKey={rowId}
                leading={pending.length > 0 ? {
                  className: "attendance-pick",
                  head: <input type="checkbox" aria-label="Pick every day waiting for approval" checked={pending.length > 0 && pending.every(row => picked[rowId(row)])} onChange={event => setPicked(event.target.checked ? Object.fromEntries(pending.map(row => [rowId(row), true])) : {})} />,
                  cell: row => (manages(row.user_id) && !row.approved_at ? <input type="checkbox" aria-label={`Pick ${name(row.user_id)}'s ${dayWords(row.day)}`} checked={Boolean(picked[rowId(row)])} onChange={() => togglePick(row)} /> : null),
                } : undefined}
                columns={[
                  { id: "day", label: "Day", cell: row => dayWords(row.day) },
                  { id: "person", label: "Person", cell: row => name(row.user_id) },
                  { id: "started", label: "Started", cell: row => <>{row.absent ? <Badge tone="danger">Absent</Badge> : clock(row.first_available, zone)}{row.late_minutes > 0 && <small className="late-flag">{row.late_minutes} min late</small>}{anyShift && row.shift_start && <small>shift {row.shift_start}–{row.shift_end}{row.shift_zone && ` · ${row.shift_zone.split("/").pop().replaceAll("_", " ")} time`}</small>}</> },
                  { id: "worked", label: "Worked", cell: row => <>{hours(counted(row))}{row.adjusted_minutes != null && <small title={row.note}>corrected from {hours(row.worked_minutes)}</small>}</> },
                  { id: "meeting", label: "Meeting", cell: row => <>{hours(row.meeting_minutes || 0)}{row.meeting_over_limit && <small className="late-flag">over the limit</small>}</> },
                  { id: "break", label: "Break", cell: row => <>{hours(row.break_minutes)}{row.break_minutes >= LONG_BREAK && <small className="late-flag" title="Their status may have been left on Break. Correct the day if so.">long break</small>}</> },
                  { id: "split", label: "Split", cell: row => <Split row={row} /> },
                  { id: "approved", label: "Status", cell: row => (row.approved_at ? <><Badge tone="good">Approved</Badge><small>{dayWords(dayOf(row.approved_at, zone))}</small></> : <Badge>Pending</Badge>) },
                ]}
                trailing={{
                  head: <span className="sr-only">Action</span>,
                  cell: row => manages(row.user_id) && <span className="row-actions"><Button onClick={() => setCorrecting(row)}>Correct</Button>{!row.approved_at && <Button variant="primary" onClick={() => void approve(row)}>Approve</Button>}</span>,
                }}
              />
            )}
            </div>
          )}
        </>
      )}
      {editingPerson && (
        <ShiftForm
          zone={zone}
          person={editingPerson}
          current={shifts[editing]}
          onClose={() => setEditing("")}
          onSave={async shift => { if (await act(() => api.setShift(editing, shift), `${editingPerson.name}'s shift is saved.`)) setEditing(""); }}
          onRemove={async () => { if (await act(() => api.setShift(editing, { time_zone: shifts[editing]?.time_zone || zone, days: {} }), "Shift removed.")) setEditing(""); }}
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
