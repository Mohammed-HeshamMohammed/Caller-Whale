import { useState } from "react";
import { ArrowUpRight, Phone } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { useCallSession } from "./callSession.ts";
import { calling } from "./calling.ts";
import { dialerTarget } from "./dialer.ts";
import { callDuration, visibleCallLog } from "./callLog.ts";
import { Button, DataTable, Empty, Search, Segmented, Select, useTableView } from "./ui.jsx";
import { capability } from "./model.ts";

const DAY = 86400000;
const RANGES = [["all", "All"], ["today", "Today"], ["week", "7 days"], ["month", "30 days"]];
const when = call => call.startedAt || new Date(call.at).getTime();
const whenText = call => new Date(when(call)).toLocaleString("en-US", { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" });
const seconds = call => (Number.isFinite(call.startedAt) && Number.isFinite(call.endedAt) ? Math.max(0, Math.floor((call.endedAt - call.startedAt) / 1000)) : 0);

export function CallLog({ onCall }) {
  const { state, navigate, notify } = useCrm();
  const session = useCallSession();
  const [search, setSearch] = useState("");
  const [range, setRange] = useState("all");
  const [outcome, setOutcome] = useState("");
  const [caller, setCaller] = useState("");
  const all = visibleCallLog(state);
  const start = range === "today" ? new Date().setHours(0, 0, 0, 0) : range === "week" ? Date.now() - 7 * DAY : range === "month" ? Date.now() - 30 * DAY : 0;
  const entries = all.filter(call =>
    when(call) >= start &&
    (!outcome || call.outcome === outcome) &&
    (!caller || call.agent === caller) &&
    [call.name, call.phone, call.outcome, call.notes].join(" ").toLowerCase().includes(search.toLowerCase()));
  const outcomes = [...new Set(all.map(call => call.outcome).filter(Boolean))].sort();
  const callers = [...new Set(all.map(call => call.agent).filter(Boolean))].sort();
  const busy = session.active || session.awaitingOutcome;
  const table = useTableView(
    entries,
    {
      when: { value: when },
      lead: { value: call => call.name || call.phone || "" },
      outcome: { value: call => call.outcome || "" },
      talk: { value: seconds },
      caller: { value: call => call.agent || "" },
    },
    "calls-log",
  );
  const download = () => {
    const quote = value => `"${String(value ?? "").replace(/"/g, '""')}"`;
    const lines = [["When", "Lead", "Number", "Outcome", "Talk time", "Caller", "Notes"], ...entries.map(call => [new Date(when(call)).toISOString(), call.name || "", call.phone || "", call.outcome || "", callDuration(call), call.agent || "", call.notes || ""])];
    const url = URL.createObjectURL(new Blob([lines.map(line => line.map(quote).join(",")).join("\r\n")], { type: "text/csv" }));
    const link = Object.assign(document.createElement("a"), { href: url, download: "call-log.csv" });
    link.click();
    URL.revokeObjectURL(url);
  };
  const callAgain = async call => {
    const target = dialerTarget(state, call.phone || "");
    // Called again the way the Calls page calls: through the dialer when this workspace has one.
    const started = await calling.start(state, target.lead);
    if (!started.ok) { notify(started.error || "The call did not start"); return; }
    notify(started.mode === "demo" ? "Demo call started — no real number is dialed" : "Calling " + (target.lead.name || target.lead.phone));
    onCall?.();
  };
  return <div className="call-log">
    {state.remote && capability(state, "import") && <div className="import-actions"><Button onClick={() => navigate("work/calls?view=import")}>Import ReadyMode history</Button></div>}
    <div className="call-log-tools">
      <Search label="Search call log" placeholder="Search calls…" value={search} onChange={setSearch} />
      <Segmented label="Period" value={range} options={RANGES.map(([id, label]) => ({ id, label }))} onChange={setRange} />
      {outcomes.length > 1 && <Select aria-label="Outcome" value={outcome} onChange={event => setOutcome(event.target.value)}><option value="">Every outcome</option>{outcomes.map(item => <option key={item} value={item}>{item}</option>)}</Select>}
      {callers.length > 1 && <Select aria-label="Caller" value={caller} onChange={event => setCaller(event.target.value)}><option value="">Every caller</option>{callers.map(item => <option key={item} value={item}>{item}</option>)}</Select>}
      <Button onClick={download} disabled={!entries.length}>Download CSV</Button>
    </div>
    {entries.length === 0 ? (
      <Empty title={all.length ? "No matching calls" : "No calls yet"}>{all.length ? "Change the search or filters." : "Calls you finish appear here, including numbers without a lead."}</Empty>
    ) : (
      <DataTable
        view={table}
        paged
        rowKey={call => call.id}
        columns={[
          { id: "when", label: "When", cell: call => whenText(call) },
          { id: "lead", label: "Lead", cell: call => <>{call.name || call.phone}{call.name && call.phone && <small className="muted call-log-note">{call.phone}</small>}{call.notes && <small className="muted call-log-note">{call.notes}</small>}</> },
          { id: "outcome", label: "Outcome", cell: call => <>{call.outcome}{call.endedBy === "contact" && <small className="muted call-log-note">Contact hung up</small>}{call.source === "readymode" && <small className="muted call-log-note">ReadyMode</small>}</> },
          { id: "talk", label: "Talk time", cell: call => callDuration(call) || "—" },
          { id: "caller", label: "Caller", cell: call => call.agent || "—" },
        ]}
        trailing={{
          head: <span className="sr-only">Actions</span>,
          cell: call => {
            const target = dialerTarget(state, call.phone || "");
            return <span className="row-actions">
              <Button icon={Phone} disabled={busy || !state.online || Boolean(target.error)} title={busy ? "Finish the current call and its outcome first" : target.error} onClick={() => void callAgain(call)}>Call again</Button>
              {call.leadId && <Button icon={ArrowUpRight} aria-label="Open the lead" title="Open the lead" onClick={() => navigate("work/leads/" + call.leadId)} />}
            </span>;
          },
        }}
      />
    )}
  </div>;
}
