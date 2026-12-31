import { useEffect, useMemo, useState } from "react";
import { CheckCircle, Clock, Handshake, Phone, Pulse, Star, Target, UserPlus, UsersThree } from "@phosphor-icons/react";
import { ROLES, SIGN_IN, today } from "./data.ts";
import { assignableNames, capability, leadCounts, teamNames, visibleLeads, visibleTasks } from "./model.ts";

const ROLE_NAMES = { owner: "Agency owner", solo: "Solo operator", admin: "Admin", manager: "Team lead", caller: "Caller", closer: "Acquisitions / closer", researcher: "Data researcher", client: "Client" };
// Each person's status from the phone service (D427).
const STATUS_WORDS = { available: "Taking calls", working: "Working", on_call: "On a call", meeting: "In a meeting", break: "On break", off: "Off" };
const STATUS_TONES = { available: "good", working: "good", on_call: "good", meeting: "peach", break: "peach", off: "" };
const pad = n => String(n).padStart(2, "0");
const isoDay = date => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;

/** What the server knows about each person that the workspace copy does not: their status now and their calls over the last 7
 * days, counted the same way as the Activity tab. Empty in the sample workspace. */
function usePeopleNow(remote) {
  const [statuses, setStatuses] = useState({});
  const [calls, setCalls] = useState(null);
  const [onlyManage, setOnlyManage] = useState(() => new Set()); // they make no calls: at work, not taking calls
  useEffect(() => {
    if (!remote) return undefined;
    let live = true;
    const to = new Date(today() + "T12:00:00"); // the agency's day, not the device's
    const from = new Date(to);
    from.setDate(to.getDate() - 6);
    api.memberStats(isoDay(from), isoDay(to)).then(answer => {
      if (!live) return;
      setCalls(Object.fromEntries((answer.totals || []).map(row => [row.user_id, row.dials || 0])));
      setOnlyManage(new Set((answer.people || []).filter(person => person.no_calls).map(person => person.user_id)));
    }, () => undefined);
    if (!phoneConnected()) return () => { live = false; };
    const load = () => phoneApi.status().then(answer => live && setStatuses(Object.fromEntries((answer.people || []).map(person => [person.user_id, person.status]))), () => undefined);
    void load();
    const timer = setInterval(load, 30000);
    return () => { live = false; clearInterval(timer); };
  }, [remote]);
  return { statuses, calls, onlyManage };
}
import { useCrm } from "./context.jsx";
import { SITE, api } from "./remote/api.ts";
import { phoneApi, phoneConnected } from "./remote/phone.ts";
import { Avatar, Badge, Button, Card, PageHeader, SubTabs, figure, money } from "./ui.jsx";
import { SignInMark } from "./SignInMarks.jsx";
import { TeamMonitor } from "./TeamMonitor.jsx";
import { Goals } from "./Goals.jsx";
import { Quality } from "./Quality.jsx";
import { Attendance } from "./Attendance.jsx";

/** The Activity tab's two sections: who is where right now (when the phone is connected), and what people got done over a range. */
function TeamActivity() {
  const live = phoneConnected();
  const [section, setSection] = useState(live ? "live" : "results");
  if (!live) return <TeamMonitor />;
  return (
    <>
      <SubTabs label="Activity sections" value={section} onChange={setSection} options={[{ id: "live", label: "Live now" }, { id: "results", label: "Results" }]} />
      {section === "live" ? <LiveBoard /> : <TeamMonitor />}
    </>
  );
}
import { LiveBoard } from "./LiveBoard.jsx";

/** A count, or a dash when it is nothing only because this person's work is outside the viewer's teams. */
const seen = (person, number) => (person.outside && !number ? <span title="Outside your teams">—</span> : number);

/** Everyone on the team, in tabs: the people and what they own (the default), what they are doing now, goals, call quality, and time
 * and shifts. The owner's phone-number switch is in Settings · People & permissions. The sample workspace has only People, so it
 * shows no tabs. */
export function Team({ section = "people" }) {
  const { state, navigate, notify } = useCrm();
  const finance = capability(state, "finance");
  // A solo operator who wants to add callers makes the same workspace an agency (D59, D203).
  const solo = Boolean(state.remote?.roles?.includes("solo"));
  const owner = Boolean(state.remote?.roles?.includes("owner"));
  const [upgrading, setUpgrading] = useState(false);
  const upgrade = async () => {
    if (!window.confirm("Make this workspace an agency? You stay its owner and also lead a first team named after you, which takes all your leads. Nothing is copied or lost, and you can then invite callers.")) return;
    setUpgrading(true);
    try {
      const result = await api.upgradeToAgency();
      notify(`Your workspace is now an agency. ${result.leads_moved} leads are in ${result.team?.name || "your first team"}.`);
      // The new roles and the first team come with a fresh start of the workspace.
      setTimeout(() => window.location.reload(), 1500);
    } catch (error) {
      notify(error.message || "The workspace could not be upgraded.");
    } finally {
      setUpgrading(false);
    }
  };

  const manages = owner || Boolean(state.remote?.roles?.includes("manager"));
  const now = usePeopleNow(Boolean(state.remote));
  const counts = leadCounts(state);
  const people = useMemo(() => {
    const leads = visibleLeads(state).filter(lead => lead.stage !== "Closed");
    const ids = new Set(visibleLeads(state).map(lead => lead.id));
    const tasks = visibleTasks(state).filter(task => !task.done);
    const calls = visibleLeads(state).flatMap(lead => lead.calls || []);
    // Somebody outside this person's teams (the owner, for a team lead): what they hold is not visible here, which is not the same as none.
    const known = new Set([...assignableNames(state), state.remote?.user?.name]);
    const partial = Boolean(state.remote?.assignTargets?.length);
    return teamNames(state).map(name => {
      const member = state.remote ? (state.remote.people || []).find(person => person.name === name) : null;
      const id = member?.id || "";
      const role = member ? { name: (member.roles || []).map(key => ROLE_NAMES[key] || key).join(", "), title: "" } : Object.values(ROLES).find(item => item.person === name);
      const owned = leads.filter(lead => lead.assignee === name);
      const ownedCount = counts.owned(name);
      const ownedIds = new Set(owned.map(lead => lead.id));
      return {
        name,
        // From the server when connected; the sample workspace has its own.
        signIn: state.remote ? state.remote.people?.find(person => person.name === name)?.sign_in : SIGN_IN[name],
        title: role?.name || "Team member",
        group: role?.title || "",
        leads: ownedCount,
        tasks: tasks.filter(task => task.assignee === name).length,
        // Connected: the last 7 days from the server, as on the Activity tab. The sample workspace counts its own calls.
        calls: state.remote ? (now.calls ? now.calls[id] || 0 : null) : calls.filter(call => call.agent === name).length,
        status: now.statuses[id] === "available" && now.onlyManage.has(id) ? "working" : now.statuses[id] || "",
        outside: partial && !known.has(name),
        waiting: state.handoffs.filter(item => item.to === name && item.status === "Requested" && ids.has(item.leadId)).length,
        pipeline: state.deals.filter(deal => ownedIds.has(deal.leadId) && !deal.stage.startsWith("Closed")).reduce((sum, deal) => sum + deal.amount, 0),
      };
    });
  // eslint-disable-next-line react-hooks/exhaustive-deps -- everything counted comes from state and the server's numbers
  }, [state, now.statuses, now.calls]);

  const tabs = [
    { id: "people", label: "People", icon: UsersThree },
    ...(state.remote
      ? [
          { id: "activity", label: "Activity", icon: Pulse },
          { id: "goals", label: "Goals", icon: Target },
          { id: "quality", label: "Call quality", icon: Star },
          { id: "time", label: "Time & shifts", icon: Clock },
        ]
      : []),
  ];
  const tab = tabs.some(item => item.id === section) ? section : "people";

  const unassigned = counts.unassigned;
  const openTasks = people.reduce((sum, person) => sum + person.tasks, 0);
  const activeLeads = people.reduce((sum, person) => sum + person.leads, 0);

  return (
    <>
      <PageHeader title="Team" description="Your people, their work and how it is going.">
        {manages && state.remote && (
          // Members, teams and invitations are kept on the website (Manage access), where sign-ins live.
          <a className="button" href={`${SITE}/dashboard#team`} target="_blank" rel="noopener noreferrer">
            <UserPlus size={17} /> Invite & manage people
          </a>
        )}
        {solo && <Button variant="primary" disabled={upgrading} onClick={upgrade}>{upgrading ? "Upgrading…" : "Make this an agency"}</Button>}
      </PageHeader>
      {tabs.length > 1 && (
        <div className="settings-tabs team-tabs" role="tablist" aria-label="Team sections">
          {tabs.map(item => (
            <Button
              key={item.id}
              role="tab"
              aria-selected={tab === item.id}
              icon={item.icon}
              variant={tab === item.id ? "primary" : ""}
              onClick={() => navigate(item.id === "people" ? "team" : "team/" + item.id)}
            >
              {item.label}
            </Button>
          ))}
        </div>
      )}
      {tab !== "people" && (
        // A section with nothing for this role shows a line instead of a blank page (.team-tab-panel:empty).
        <div className="team-tab-panel" key={tab}>
          {tab === "activity" && (
            <TeamActivity />
          )}
          {tab === "goals" && <Goals solo={solo} />}
          {tab === "quality" && <Quality />}
          {tab === "time" && <Attendance />}
        </div>
      )}
      {tab === "people" && <>
      <div className="metrics-grid">
        {[
          ["People", people.length, "On this workspace", UsersThree],
          ["Active leads", activeLeads, "Owned across the team", Phone],
          ["Open next steps", openTasks, "Assigned and not completed", CheckCircle],
          ["Unassigned", unassigned, unassigned ? "Waiting for an owner" : "Every lead has an owner", Handshake],
        ].map(([label, value, detail, Icon]) => (
          <Card key={label} className={"metric" + (label === "Unassigned" ? " metric-plain" : "")}>
            <div className="metric-label">
              <span>{label}</span>
              <Icon size={20} weight="light" />
            </div>
            <strong style={figure(value)}>{value}</strong>
            <small>{detail}</small>
          </Card>
        ))}
      </div>
      {unassigned > 0 && (
        <p className="notice">
          {unassigned} {unassigned === 1 ? "lead has" : "leads have"} no owner yet.{" "}
          <button type="button" className="text-link" onClick={() => navigate("work/leads?assignee=Unassigned")}>
            Assign {unassigned === 1 ? "it" : "them"}
          </button>
        </p>
      )}
      <div className="team-grid">
        {people.map(person => (
          <Card key={person.name} className="team-person">
            <div className="team-person-head">
              <Avatar name={person.name} large />
              <div>
                <h2 className="named">
                  {person.name}
                  <SignInMark method={person.signIn} />
                </h2>
                <small>{person.group}</small>
                <Badge>{person.title}</Badge>
                {person.status && <Badge tone={STATUS_TONES[person.status]}>{STATUS_WORDS[person.status] || person.status}</Badge>}
              </div>
            </div>
            <div className="team-stats">
              <button type="button" onClick={() => navigate("work/leads?assignee=" + encodeURIComponent(person.name))}>
                <span className="stat-label">Active leads</span>
                <span className="stat-value">{seen(person, person.leads)}</span>
              </button>
              <button type="button" onClick={() => navigate("work/tasks?assignee=" + encodeURIComponent(person.name))}>
                <span className="stat-label">Open steps</span>
                <span className="stat-value">{seen(person, person.tasks)}</span>
              </button>
              <div>
                <span className="stat-label">{state.remote ? "Calls, 7 days" : "Calls logged"}</span>
                <span className="stat-value">{person.calls ?? "…"}</span>
              </div>
              <button type="button" onClick={() => navigate("work/handoffs?to=" + encodeURIComponent(person.name))}>
                <span className="stat-label">Handoffs waiting</span>
                <span className="stat-value">{seen(person, person.waiting)}</span>
              </button>
            </div>
            {finance && (
              <div className="team-pipeline">
                <small>Pipeline on their leads</small>
                <strong>{money(person.pipeline)}</strong>
              </div>
            )}
            <div className="row">
              <Button onClick={() => navigate("work/leads?assignee=" + encodeURIComponent(person.name))}>See leads</Button>
              <Button onClick={() => navigate("work/tasks?assignee=" + encodeURIComponent(person.name))}>See tasks</Button>
            </div>
          </Card>
        ))}
      </div>
      </>}
    </>
  );
}
