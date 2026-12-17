import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { joinCall, phoneApi, phoneConnected } from "./remote/phone.ts";
import { Badge, Card } from "./ui.jsx";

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

  if (!phoneConnected() || !people || people.length <= 1) return null;
  const join = async (call, mode) => {
    setMessage("");
    try { await joinCall(call.id, mode); setMessage(mode === "listen" ? "Connecting you to listen. Your browser phone answers by itself." : mode === "whisper" ? "Connecting you: only the caller hears you." : "Connecting you: you take the call over."); }
    catch (reason) { setMessage(reason?.message || "Could not join the call."); }
  };
  const counts = people.reduce((all, person) => ({ ...all, [person.status]: (all[person.status] || 0) + 1 }), {});
  return (
    <Card title="Live board" subtitle={`${counts.available || 0} taking calls · ${counts.on_call || 0} on a call · ${counts.meeting || 0} in a meeting · ${counts.break || 0} on break`} className="table-card live-board">
      {message && <p className="notice" role="status">{message}</p>}
      <div className="table-scroll">
        <table>
          <thead><tr><th>Person</th><th>Now</th><th>Calls today</th><th>Reached today</th><th>Live call</th><th><span className="sr-only">Join</span></th></tr></thead>
          <tbody>
            {people.map(person => {
              const call = calls.find(item => item.user_id === person.user_id);
              return (
                <tr key={person.user_id}>
                  <td>{names[person.user_id] || "Member"}</td>
                  <td><Badge tone={STATUS_TONES[person.status]}>{STATUS_WORDS[person.status] || person.status}</Badge>{person.since && person.status !== "off" && <small className="status-for"> {forHowLong(person.since)}</small>}</td>
                  <td>{numbers[person.user_id]?.dials ?? 0}</td>
                  <td>{numbers[person.user_id]?.connects ?? 0}</td>
                  <td>{call ? <>{call.answered_at ? "Talking" : "Ringing"} · {since(call.answered_at || call.created_at)}</> : "—"}</td>
                  <td>{call && call.answered_at && <span className="row-actions"><button type="button" className="text-button" onClick={() => void join(call, "listen")}>Listen</button><button type="button" className="text-button" onClick={() => void join(call, "whisper")}>Whisper</button><button type="button" className="text-button" onClick={() => void join(call, "takeover")}>Take over</button></span>}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
