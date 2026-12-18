import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { joinCall, phoneApi, phoneConnected } from "./remote/phone.ts";
import { useCrm } from "./context.jsx";
import { Badge, Card, DataTable, useTableView } from "./ui.jsx";

const STATUS_WORDS = { available: "Taking calls", break: "On break", meeting: "In a meeting", off: "Off", on_call: "On a call" };
const STATUS_TONES = { available: "good", break: "peach", meeting: "peach", off: "", on_call: "good" };
/** How long someone has been in their status, from the phone service's since (D427). */
const forHowLong = since => {
  if (!since) return "";
  const minutes = Math.max(0, Math.round((Date.now() - new Date(since).getTime()) / 60000));
  return minutes < 60 ? `for ${minutes} min` : `for ${Math.floor(minutes / 60)} h ${minutes % 60} min`;
};
const pad = n => String(n).padStart(2, "0");
const today = () => { const d = new Date(); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; };
const since = value => { const seconds = Math.max(0, Math.floor((Date.now() - new Date(value).getTime()) / 1000)); return `${Math.floor(seconds / 60)}:${pad(seconds % 60)}`; };

/** The live board, for those who manage callers: who is available, on a break, off or on a call right now, today's numbers, and the
 * live calls a lead can listen to, whisper into or take over. Refreshes every five seconds. */
export function LiveBoard() {
  const { state } = useCrm();
  const manages = Boolean(state.remote?.roles?.some(role => role === "owner" || role === "manager"));
  const [people, setPeople] = useState(null);
  const [calls, setCalls] = useState([]);
  const [names, setNames] = useState({});
  const [numbers, setNumbers] = useState({});
  const [message, setMessage] = useState("");
  const [, tick] = useState(0);

  useEffect(() => {
    if (!phoneConnected()) return;
    let live = true;
    api.memberStats(today(), today()).then(answer => {
      if (!live) return;
      setNames(Object.fromEntries((answer.people || []).map(person => [person.user_id, person.name])));
      setNumbers(Object.fromEntries((answer.totals || []).map(row => [row.user_id, row])));
    }, () => undefined);
    const load = () => Promise.all([phoneApi.status(), phoneApi.calls()]).then(([status, list]) => {
      if (!live) return;
      setPeople(status.people || []);
      setCalls((list.calls || []).filter(call => !call.ended_at));
    }, () => live && setPeople(current => current || []));
    void load();
    const timer = setInterval(() => { void load(); tick(n => n + 1); }, 5000);
    return () => { live = false; clearInterval(timer); };
  }, []);

  const rows = (people || []).map(person => ({ ...person, name: names[person.user_id] || "Member", call: calls.find(item => item.user_id === person.user_id) }));
  const ORDER = { on_call: 0, available: 1, meeting: 2, break: 3, off: 4 };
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
  if (!people) return null;
  if (people.length <= 1) {
    // Callers see only themselves here, so the board is a manager's; a manager is told why it is empty.
    return manages ? (
      <Card title="Live board" className="live-board">
        <p className="muted">The live board fills in once two or more of your people are signed in to the phone. Each shows here with their status, today's calls and any call you can listen to.</p>
      </Card>
    ) : null;
  }
  const join = async (call, mode) => {
    setMessage("");
    try { await joinCall(call.id, mode); setMessage(mode === "listen" ? "Connecting you to listen. Your browser phone answers by itself." : mode === "whisper" ? "Connecting you: only the caller hears you." : "Connecting you: you take the call over."); }
    catch (reason) { setMessage(reason?.message || "Could not join the call."); }
  };
  const counts = people.reduce((all, person) => ({ ...all, [person.status]: (all[person.status] || 0) + 1 }), {});
  return (
    <Card title="Live board" subtitle={`${counts.available || 0} taking calls · ${counts.on_call || 0} on a call · ${counts.meeting || 0} in a meeting · ${counts.break || 0} on break`} className="table-card live-board">
      {message && <p className="notice" role="status">{message}</p>}
      <DataTable
        view={table}
        rowKey={row => row.user_id}
        columns={[
          { id: "person", label: "Person", cell: row => row.name },
          { id: "now", label: "Now", cell: row => <><Badge tone={STATUS_TONES[row.status]}>{STATUS_WORDS[row.status] || row.status}</Badge>{row.since && row.status !== "off" && <small className="status-for"> {forHowLong(row.since)}</small>}</> },
          { id: "calls", label: "Calls today", cell: row => numbers[row.user_id]?.dials ?? 0 },
          { id: "reached", label: "Reached today", cell: row => numbers[row.user_id]?.connects ?? 0 },
          { id: "live", label: "Live call", cell: row => (row.call ? <>{row.call.answered_at ? "Talking" : "Ringing"} · {since(row.call.answered_at || row.call.created_at)}</> : "—") },
        ]}
        trailing={{
          head: <span className="sr-only">Join</span>,
          cell: row => row.call && row.call.answered_at && (
            <span className="row-actions">
              <button type="button" className="text-button" onClick={() => void join(row.call, "listen")}>Listen</button>
              <button type="button" className="text-button" onClick={() => void join(row.call, "whisper")}>Whisper</button>
              <button type="button" className="text-button" onClick={() => void join(row.call, "takeover")}>Take over</button>
            </span>
          ),
        }}
      />
    </Card>
  );
}
