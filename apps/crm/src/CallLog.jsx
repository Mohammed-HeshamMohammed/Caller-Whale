import { shownAt } from "./data.ts";
import { useEffect, useState } from "react";
import { ArrowUpRight, Phone, PhoneIncoming, PhoneOutgoing } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { useCallSession } from "./callSession.ts";
import { calling } from "./calling.ts";
import { callAgainTarget } from "./dialer.ts";
import { callAgent, callDirection, callDuration, callMoment, matchingCalls, talkSeconds, visibleCallLog } from "./callLog.ts";
import { Recording } from "./Recording.jsx";
import { SkeletonRows } from "./Skeleton.jsx";
import { usePeriod } from "./Period.jsx";
import { Button, DataTable, Empty, Search, Select, downloadCsv, useTableView } from "./ui.jsx";
import { capability } from "./model.ts";
import { knownAs } from "./remote/names.ts";
import { usePage } from "./usePage.js";

const DIRECTIONS = { incoming: ["Incoming", PhoneIncoming], outgoing: ["Outgoing", PhoneOutgoing] };
const ROWS = 200; // asked for at a time
const MOST = 1000; // the most one answer sends
const whenText = call => shownAt(callMoment(call), { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" }, "en-US");
const directionText = call => DIRECTIONS[callDirection(call)]?.[0] || "";

export function CallLog({ onCall }) {
  const { state, navigate, notify } = useCrm();
  const session = useCallSession();
  const [search, setSearch] = useState("");
  const [term, setTerm] = useState("");
  const { from, to, asked: dates, chooser } = usePeriod("all");
  const [outcome, setOutcome] = useState("");
  const [agent, setAgent] = useState("");
  const [direction, setDirection] = useState("");
  const [asked, setAsked] = useState(ROWS);
  useEffect(() => {
    const timer = setTimeout(() => setTerm(search.trim()), 350);
    return () => clearTimeout(timer);
  }, [search]);
  useEffect(() => setAsked(ROWS), [from, to, outcome, agent, direction, term]);
  // This device holds only some of a big workspace's leads, so the server is asked for the calls of all of them.
  const { answer, waiting, partial } = usePage("calls", { ...dates, outcome, agent, direction, q: term, rows: asked });
  const all = visibleCallLog(state);
  // Beyond what the server sent, the calls held here have gaps: nothing older than its oldest one is listed. (Rows are timed to the minute.)
  const complete = partial && answer.oldest ? Math.floor(Date.parse(answer.oldest) / 60000) * 60000 : 0;
  const matching = matchingCalls(all, { from, to, outcome, agent, direction, term: search });
  const entries = matching.filter(call => callMoment(call) >= complete);
  const total = partial ? Math.max(entries.length, answer.total + matching.filter(call => !call.leadId).length) : entries.length;
  const outcomes = [...new Set([...(answer?.outcomes || []), ...all.map(call => call.outcome)].filter(Boolean))].sort();
  const people = state.remote?.people || [];
  const agents = new Map([
    ...(answer?.callers || []).map(item => [item.id, knownAs(item.id, item.name) || people.find(person => person.id === item.id)?.name || "Former member"]),
    ...all.filter(callAgent).map(call => [callAgent(call), call.agent]),
  ]);
  const choices = [...agents].sort((a, b) => a[1].localeCompare(b[1]));
  const filtering = Boolean(from || to || outcome || agent || direction || search.trim());
  const busy = session.active || session.awaitingOutcome;
  const table = useTableView(
    entries,
    {
      when: { value: callMoment },
      lead: { value: call => call.name || call.phone || "" },
      direction: { value: directionText },
      outcome: { value: call => call.outcome || "" },
      talk: { value: call => talkSeconds(call) || 0 },
      caller: { value: call => call.agent || "" },
      recording: { value: call => (call.recordingId ? 1 : 0) },
    },
    "calls-log",
  );
  const download = () => {
    downloadCsv("call-log.csv", [["When", "Lead", "Number", "Direction", "Outcome", "Talk time", "Handled by", "Notes"], ...entries.map(call => [new Date(callMoment(call)).toISOString(), call.name || "", call.phone || "", directionText(call), call.outcome || "", callDuration(call), call.agent || "", call.notes || ""])]);
  };
  const callAgain = async call => {
    const target = callAgainTarget(state, call);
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
      {chooser}
      <Select aria-label="Direction" value={direction} onChange={event => setDirection(event.target.value)}><option value="">Incoming and outgoing</option><option value="incoming">Incoming</option><option value="outgoing">Outgoing</option></Select>
      {outcomes.length > 1 && <Select aria-label="Outcome" value={outcome} onChange={event => setOutcome(event.target.value)}><option value="">Every outcome</option>{outcomes.map(item => <option key={item} value={item}>{item}</option>)}</Select>}
      {choices.length > 1 && <Select aria-label="Handled by" value={agent} onChange={event => setAgent(event.target.value)}><option value="">Everyone</option>{choices.map(([id, name]) => <option key={id} value={id}>{name}</option>)}</Select>}
      {capability(state, "export") && <Button onClick={download} disabled={!entries.length}>{total > entries.length ? `Download these ${entries.length.toLocaleString()} (CSV)` : "Download CSV"}</Button>}
    </div>
    {entries.length === 0 ? (
      waiting ? <SkeletonRows rows={6} columns={7} /> : <Empty title={filtering ? "No matching calls" : "No calls yet"}>{filtering ? "Change the search or filters." : "Calls you finish appear here, including numbers without a lead."}</Empty>
    ) : (
      <DataTable
        view={table}
        paged
        rowKey={call => call.id}
        columns={[
          { id: "when", label: "When", cell: call => whenText(call) },
          { id: "lead", label: "Lead", cell: call => <>{call.name || call.phone}{call.name && call.phone && <small className="muted call-log-note">{call.phone}</small>}{call.notes && <small className="muted call-log-note">{call.notes}</small>}</> },
          {
            id: "direction",
            label: "Direction",
            cell: call => {
              const [label, Icon] = DIRECTIONS[callDirection(call)] || [];
              return label ? <span className="call-log-direction"><Icon size={15} aria-hidden="true" />{label}</span> : "—";
            },
          },
          { id: "outcome", label: "Outcome", cell: call => <>{call.outcome}{call.endedBy === "contact" && <small className="muted call-log-note">Contact hung up</small>}{call.source === "readymode" && <small className="muted call-log-note">ReadyMode</small>}</> },
          { id: "talk", label: "Talk time", cell: call => callDuration(call) || "—" },
          { id: "caller", label: "Handled by", cell: call => call.agent || "—" },
          { id: "recording", label: "Recording", cell: call => (call.recordingId ? <Recording id={call.recordingId} label={call.details?.voicemail ? "Play message" : "Play"} /> : "—") },
        ]}
        trailing={{
          head: <span className="sr-only">Actions</span>,
          cell: call => {
            const target = callAgainTarget(state, call);
            return <span className="row-actions">
              <Button icon={Phone} disabled={busy || !state.online || Boolean(target.error)} title={busy ? "Finish the current call and its outcome first" : target.error} onClick={() => void callAgain(call)}>Call again</Button>
              {call.leadId && <Button icon={ArrowUpRight} aria-label="Open the lead" title="Open the lead" onClick={() => navigate("work/leads/" + call.leadId)} />}
            </span>;
          },
        }}
      />
    )}
    {total > entries.length && (
      <div className="show-more">
        <span>Showing the latest {entries.length.toLocaleString()} of {total.toLocaleString()} calls{asked >= MOST ? ". Choose dates or a filter to see the others." : ""}</span>
        {asked < MOST && <Button onClick={() => setAsked(asked + ROWS)}>Show more</Button>}
      </div>
    )}
  </div>;
}
