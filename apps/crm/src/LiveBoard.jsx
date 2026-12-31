import { today } from "./data.ts";
import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { joinCall, phoneApi, phoneConnected } from "./remote/phone.ts";
import { useCrm } from "./context.jsx";
import { Badge, Button, Card, DataTable, useTableView } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const STATUS_WORDS = { available: "Taking calls", working: "Working", break: "On break", meeting: "In a meeting", off: "Off", on_call: "On a call" };
const STATUS_TONES = { available: "good", working: "good", break: "peach", meeting: "peach", off: "", on_call: "good" };
/** How long someone has been in their status, from the phone service's since (D427). */
const forHowLong = since => {
  if (!since) return "";
  const minutes = Math.max(0, Math.round((Date.now() - new Date(since).getTime()) / 60000));
  return minutes < 60 ? `for ${minutes} min` : `for ${Math.floor(minutes / 60)} h ${minutes % 60} min`;
};
const pad = n => String(n).padStart(2, "0");
const since = value => { const seconds = Math.max(0, Math.floor((Date.now() - new Date(value).getTime()) / 1000)); return `${Math.floor(seconds / 60)}:${pad(seconds % 60)}`; };

/** The live board, for those who manage callers: who is available, on a break, off or on a call right now, today's numbers, and the
 * live calls a lead can listen to, whisper into or take over. Refreshes every five seconds, today's numbers every half minute. */
export function LiveBoard() {
  const { state } = useCrm();
  const manages = Boolean(state.remote?.roles?.some(role => role === "owner" || role === "manager"));
  const [people, setPeople] = useState(null);
  const [calls, setCalls] = useState([]);
  const [names, setNames] = useState({});
  const [numbers, setNumbers] = useState({});
  const [onlyManage, setOnlyManage] = useState(() => new Set()); // they make no calls: at work, not taking calls
  const [message, setMessage] = useState("");
  const [only, setOnly] = useState("");
  const [, tick] = useState(0);

  useEffect(() => {
    if (!phoneConnected()) return;
    let live = true;
    const count = () => api.memberStats(today(), today()).then(answer => {
      if (!live) return;
      setNames(Object.fromEntries((answer.people || []).map(person => [person.user_id, person.name])));
      setOnlyManage(new Set((answer.people || []).filter(person => person.no_calls).map(person => person.user_id)));
      setNumbers(Object.fromEntries((answer.totals || []).map(row => [row.user_id, row])));
    }, () => undefined);
    const load = () => Promise.all([phoneApi.status(), phoneApi.calls()]).then(([status, list]) => {
      if (!live) return;
      setPeople(status.people || []);
      setCalls((list.calls || []).filter(call => !call.ended_at));
    }, () => live && setPeople(current => current || []));
    void count();
    void load();
    const timer = setInterval(() => { void load(); tick(n => n + 1); }, 5000);
    const counting = setInterval(() => { if (!document.hidden) void count(); }, 30000); // today's numbers, which only change when a call is over
    return () => { live = false; clearInterval(timer); clearInterval(counting); };
  }, []);

  const ORDER = { on_call: 0, available: 1, working: 1, meeting: 2, break: 3, off: 4 };
  // On a call first, then taking calls, a meeting, a break and off; a column click re-sorts.
  const everyone = (people || []).map(person => ({ ...person, status: person.status === "available" && onlyManage.has(person.user_id) ? "working" : person.status, name: names[person.user_id] || "Member", call: calls.find(item => item.user_id === person.user_id) }))
    .sort((a, b) => (ORDER[a.status] ?? 5) - (ORDER[b.status] ?? 5) || a.name.localeCompare(b.name));
  const rows = only ? everyone.filter(row => row.status === only) : everyone;
  const table = useTableView(
    rows,
    {
      person: { value: row => row.name },
      now: { value: row => ORDER[row.status] ?? 5 },
      calls: { value: row => numbers[row.user_id]?.dials ?? 0 },
      reached: { value: row => numbers[row.user_id]?.connects ?? 0 },
      live: { value: row => (row.call ? new Date(row.call.answered_at || row.call.created_at).getTime() : 0) },
    },
    "team-live-board",
  );
  if (!phoneConnected()) return null;
  if (!people) return <SkeletonLines>Loading the live board…</SkeletonLines>;
  if (people.length <= 1) {
    // Callers see only themselves here, so the board is a manager's; everyone is told why it is empty.
    return (
      <Card title="Live board" className="live-board">
        <p className="muted">{manages
          ? "The live board fills in once two or more of your people are signed in to the phone. Each shows here with their status, today's calls and any call you can listen to."
          : "The live board shows the people you manage. Nobody else is signed in to the phone right now."}</p>
      </Card>
    );
  }
  const join = async (call, mode) => {
    setMessage("");
    try { await joinCall(call.id, mode); setMessage(mode === "listen" ? "Connecting you to listen. Your browser phone answers by itself." : mode === "whisper" ? "Connecting you: only the caller hears you." : "Connecting you: you take the call over."); }
    catch (reason) { setMessage(reason?.message || "Could not join the call."); }
  };
  const counts = everyone.reduce((all, person) => ({ ...all, [person.status]: (all[person.status] || 0) + 1 }), {});
  const chips = [["", "Everyone", people.length], ["on_call", "On a call", counts.on_call || 0], ["available", "Taking calls", counts.available || 0], ["working", "Working", counts.working || 0], ["meeting", "In a meeting", counts.meeting || 0], ["break", "On break", counts.break || 0], ["off", "Off", counts.off || 0]];
  return (
    <Card title="Live board" subtitle="Who is where right now. It refreshes every few seconds." className="table-card live-board team-live">
      <div className="chip-row" role="group" aria-label="Show">
        {chips.filter(([id, , n]) => id === "" || n > 0 || only === id).map(([id, label, n]) => <button key={id} type="button" className="chip" aria-pressed={only === id} onClick={() => setOnly(id)}>{label}<small>{n}</small></button>)}
      </div>
      {message && <p className="notice" role="status">{message}</p>}
      <DataTable
        view={table}
        rowKey={row => row.user_id}
        columns={[
          { id: "person", label: "Person", cell: row => row.name },
          { id: "now", label: "Now", cell: row => <><Badge tone={STATUS_TONES[row.status]}>{STATUS_WORDS[row.status] || row.status}</Badge>{row.since && row.status !== "off" && <small className="status-for"> {forHowLong(row.since)}</small>}</> },
          { id: "calls", label: "Calls today", cell: row => numbers[row.user_id]?.dials ?? 0 },
          { id: "reached", label: "Reached today", cell: row => <>{numbers[row.user_id]?.connects ?? 0}{numbers[row.user_id]?.dials > 0 && <small className="status-for"> {Math.round(((numbers[row.user_id]?.connects ?? 0) / numbers[row.user_id].dials) * 100)}%</small>}</> },
          { id: "live", label: "Live call", cell: row => (row.call ? <>{row.call.answered_at ? "Talking" : "Ringing"} · {since(row.call.answered_at || row.call.created_at)}</> : "—") },
        ]}
        trailing={{
          head: <span className="sr-only">Join</span>,
          cell: row => row.call && row.call.answered_at && (
            <span className="row-actions">
              <Button onClick={() => void join(row.call, "listen")}>Listen</Button>
              <Button onClick={() => void join(row.call, "whisper")}>Whisper</Button>
              <Button variant="primary" onClick={() => void join(row.call, "takeover")}>Take over</Button>
            </span>
          ),
        }}
      />
    </Card>
  );
}
