import { useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { PLATFORM_ROLES, prettyRole, workspaceRoleName } from "./roles.ts";
import { Loading } from "./ui.tsx";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

/** One change to who can get in: an invitation, a role, a suspension, a team, a staff role or a membership. */
export type HistoryEntry = { id: string | number; at: number; actor_id: string; actor_name?: string; target_id?: string; target_name?: string; target_email?: string; action: string; detail?: Record<string, unknown> };

const kinds = { all: "Everything", invitations: "Invitations", people: "People and roles", teams: "Teams", staff: "Staff roles and memberships", actions: "Staff actions", ends: "Access end dates" } as const;
type Kind = keyof typeof kinds;
const kindOf = (action: string): Kind => action.startsWith("access.") ? "ends" : action.startsWith("invitation.") ? "invitations" : action.startsWith("team.") ? "teams" : action === "staff.role_set" || action.startsWith("membership.") ? "staff" : /^(staff|feature|review)\./.test(action) ? "actions" : "people";

const list = (value: unknown) => Array.isArray(value) ? value.map(String).filter(Boolean) : [];
const roleWords = (roles: string[]) => roles.map(role => workspaceRoleName(role)).join(", ");
const text = (value: unknown) => typeof value === "string" ? value : "";

/** The change in one sentence, in the words people use: "Rana withdrew the invitation for sam@example.com (Tester)". */
export function describeEntry(e: HistoryEntry, scope: "platform" | "workspace"): string {
  const d = e.detail || {};
  const actor = e.actor_name || "Someone";
  const target = e.target_name || e.target_email || (d.open_link ? "an open link" : "someone");
  const roleName = (role: string) => scope === "platform" ? PLATFORM_ROLES.find(entry => entry.key === role)?.name || prettyRole(role) : workspaceRoleName(role);
  const roles = list(d.roles).length ? roleWords(list(d.roles)) : text(d.role) ? roleName(text(d.role)) : "";
  const as = roles ? ` (${roles})` : "";
  const invited = d.open_link && !e.target_email ? `an open link${as}` : `the invitation for ${target}${as}`;
  switch (e.action) {
    case "invitation.sent": return d.open_link && !e.target_email ? `${actor} made an open invitation link${as}` : `${actor} invited ${target}${as}`;
    case "invitation.withdrawn": return `${actor} withdrew ${invited}`;
    case "invitation.resent": return `${actor} resent ${invited}`;
    case "invitation.link_copied": return `${actor} copied the link for ${invited} again`;
    case "invitation.extended": return `${actor} extended ${invited}${typeof d.until === "number" ? ` until ${new Date(d.until * 1000).toLocaleString()}` : ""}`;
    case "invitation.accepted": return `${actor} accepted an invitation${as}`;
    case "invitation.claimed": return `${actor} opened an open link and claimed it${as}`;
    case "invitation.declined": return `${actor} declined an invitation${as}`;
    case "invitation.requested": return `${actor} asked to invite ${target}${as}`;
    case "invitation.approved": return `${actor} approved ${invited}`;
    case "invitation.denied": return `${actor} denied ${invited}`;
    case "access.end_set": return `${actor} set ${target}'s access to end on ${typeof d.ends_at === "number" ? new Date(d.ends_at * 1000).toLocaleString() : "a date"}`;
    case "access.end_cleared": return `${actor} removed the end date from ${target}'s access`;
    case "staff.viewed_agency": return `${actor} opened an agency's page`;
    case "staff.approval_asked": return `${actor} asked for approval: ${text(d.what)}`;
    case "staff.approval_approved": return `${actor} approved: ${text(d.what)}`;
    case "staff.approval_refused": return `${actor} refused: ${text(d.what)}`;
    case "staff.approval_failed": return `Approved, but it could not be done: ${text(d.what)}`;
    case "staff.pause_set": return `${actor} ${d.on ? "paused" : "ended the pause of"} ${text(d.org_name) || "an agency"}`;
    case "staff.account_disabled": return `${actor} disabled ${target}'s account`;
    case "staff.account_enabled": return `${actor} enabled ${target}'s account`;
    case "staff.signed_out": return `${actor} signed ${target} out everywhere`;
    case "staff.confirmation_sent": return `${actor} sent ${target} a new confirmation link`;
    case "staff.reset_sent": return `${actor} sent ${target} a password-reset link`;
    case "staff.person_note": return `${actor} added a note about ${target}`;
    case "staff.members_exported": return `${actor} exported the members list`;
    case "staff.viewed_person": return `${actor} opened ${target}'s page`;
    case "staff.app_disconnected": return `${actor} disconnected ${text(d.app)} from ${target}'s account`;
    case "staff.access_review": return `${actor} signed the staff access review: ${d.people} looked at, ${d.removed} removed`;
    case "staff.maintenance_planned": return `${actor} planned maintenance: ${text(d.title)}`;
    case "staff.maintenance_cancelled": return `${actor} cancelled maintenance: ${text(d.title)}`;
    case "staff.record_added": return `${actor} added ${prettyRole(text(d.kind)).toLowerCase()}: ${text(d.title)}`;
    case "staff.record_changed": return `${actor} changed ${prettyRole(text(d.kind)).toLowerCase()}: ${text(d.title)} (${prettyRole(text(d.status)).toLowerCase()})`;
    case "staff.reset_approve": return `${actor} approved ${target}'s account reset`;
    case "staff.reset_refuse": return `${actor} refused ${target}'s account reset`;
    case "staff.incident_opened": return `${actor} posted an incident: ${text(d.title)}`;
    case "staff.incident_updated": return `${actor} posted an update on: ${text(d.title)}`;
    case "staff.incident_resolved": return `${actor} resolved: ${text(d.title)}`;
    case "staff.cost_added": return `${actor} added the cost ${text(d.label)}`;
    case "staff.cost_removed": return `${actor} removed the cost ${text(d.label)}`;
    case "staff.income_added": return `${actor} added the income ${text(d.label)}`;
    case "staff.income_removed": return `${actor} removed the income ${text(d.label)}`;
    case "staff.rate_added": return `${actor} added the rate ${text(d.label)}`;
    case "staff.rate_removed": return `${actor} removed the rate ${text(d.label)}`;
    case "staff.note_added": return `${actor} published what's new: ${text(d.title)}`;
    case "staff.note_removed": return `${actor} removed what's new: ${text(d.title)}`;
    case "staff.takeover_approved": return `${actor} approved ${target}'s takeover of ${text(d.org_name) || "an agency"}`;
    case "staff.takeover_rejected": return `${actor} rejected ${target}'s takeover of ${text(d.org_name) || "an agency"}`;
    case "staff.announcement_set": return d.on ? `${actor} set the announcement for ${d.audience === "trial" ? "agencies on a trial" : d.audience === "plan" ? `the ${prettyRole(text(d.plan))} plan` : d.audience === "agencies" ? `${d.agencies} chosen ${d.agencies === 1 ? "agency" : "agencies"}` : "everyone"}: ${text(d.message)}` : `${actor} turned the announcement off`;
    case "staff.feature_set":
    case "feature.set_by_owner": return `${actor} turned ${prettyRole(text(d.name))} ${d.on ? "on" : "off"} for ${text(d.org_name) || "an agency"}${e.action === "feature.set_by_owner" ? " (its owner)" : ""}`;
    case "staff.breach_notice": return `${actor} sent breach notices to ${d.agencies === 1 ? "1 agency" : `${d.agencies} agencies`}`;
    case "review.invitation_report": return `${actor} closed a reported invitation`;
    case "access.ended": return `${target}'s access ended on its date`;
    case "staff.role_set": return text(d.role) ? `${actor} made ${target} ${roleName(text(d.role))}` : `${actor} took away ${target}'s staff role`;
    case "membership.given": return `${actor} gave ${target} a membership (${prettyRole(text(d.plan))}, ${text(d.payment)})`;
    case "joined": return `${actor} added ${target}${list(d.roles).length ? ` as ${roleWords(list(d.roles))}` : ""}`;
    case "changed": return `${actor} changed ${target}'s access${list(d.roles).length ? ` to ${roleWords(list(d.roles))}` : ""}`;
    case "restricted": return `${actor} changed what ${target} may do`;
    case "calls_on": return e.target_id && e.target_id === e.actor_id ? `${actor} started making calls, which takes a seat` : `${actor} let ${target} make calls, which takes a seat`;
    case "calls_off": return e.target_id && e.target_id === e.actor_id ? `${actor} stopped making calls, which freed a seat` : `${actor} turned off ${target}'s calls, which freed a seat`;
    case "removed": return `${actor} removed ${target}`;
    case "left": return `${target} left`;
    case "suspended": return `${actor} suspended ${target}`;
    case "restored": return `${actor} restored ${target}`;
    case "team.saved": return text(d.name) ? `${actor} saved the team ${text(d.name)}` : `${actor} saved a team`;
    case "role.saved": return `${actor} saved the role ${text(d.name)}`;
    case "role.removed": return `${actor} removed the role ${text(d.name)}`;
    case "team.deputies": return `${actor} changed the deputies of ${text(d.name) || "a team"}`;
    case "ownership_handed_over": return `${actor} handed the workspace over to ${target}`;
    case "upgraded_to_agency": return `${actor} turned their team into an agency`;
    case "support_granted": return `${actor} let Caller Whale support in${typeof d.hours === "number" ? ` for ${d.hours} hours` : ""}`;
    case "support_visited": return "Caller Whale support opened the workspace";
    case "support_ended": return `${actor} ended Caller Whale support's access`;
    default: return `${actor}: ${prettyRole(e.action)}`;
  }
}

/** The access history: who did what to whose access, and when. The owner sees everything; others see what they may (D58). */
export function AccessHistory({ auth, authBase, scope, orgId = "" }: { auth: Auth; authBase: string; scope: "platform" | "workspace"; orgId?: string }) {
  const [entries, setEntries] = useState<HistoryEntry[]>([]);
  const [state, setState] = useState<"loading" | "ready" | "error">("loading");
  const [days, setDays] = useState(30);
  const [kind, setKind] = useState<Kind>("all");
  const [search, setSearch] = useState("");
  const [shown, setShown] = useState(50);
  const [again, setAgain] = useState(0);
  const path = scope === "platform" ? `/v1/admin/access-log?days=${days}` : `/v1/orgs/${orgId}/people-log?days=${days}`;
  useEffect(() => {
    let live = true;
    setState("loading");
    (async () => {
      try {
        const token = await auth.accessToken();
        const response = await steadyFetch(`${authBase}${path}`, { headers: { Authorization: `Bearer ${token}` } });
        if (!response.ok) throw new Error("unavailable");
        const result = await response.json();
        if (live) { setEntries(result.entries || []); setState("ready"); }
      } catch { if (live) setState("error"); }
    })();
    return () => { live = false; };
  }, [auth, authBase, path, again]);
  const words = search.trim().toLowerCase();
  const matching = entries.filter(e => (kind === "all" || kindOf(e.action) === kind) && (!words || `${e.actor_name || ""} ${e.target_name || ""} ${e.target_email || ""} ${describeEntry(e, scope)}`.toLowerCase().includes(words)));
  const choices = (Object.keys(kinds) as Kind[]).filter(key => scope === "platform" ? key !== "teams" && key !== "people" : key !== "staff" && key !== "actions");
  return <section className="admin-manage card access-history" aria-label="Access history">
    <div><h2>Access history</h2><p className="muted">Who changed whose access, and when. Kept for two years.{scope === "workspace" ? " Team leads see their own teams; everyone sees what was done to them." : ""}</p></div>
    <div className="access-history-tools">
      <label>Show<select value={kind} onChange={event => { setKind(event.target.value as Kind); setShown(50); }}>{choices.map(key => <option key={key} value={key}>{kinds[key]}</option>)}</select></label>
      <label>From the last<select value={days} onChange={event => { setDays(Number(event.target.value)); setShown(50); }}>{[7, 30, 90, 365, 730].map(n => <option key={n} value={n}>{n === 365 ? "year" : n === 730 ? "two years" : `${n} days`}</option>)}</select></label>
      <label>Person<input maxLength={200} type="search" value={search} onChange={event => { setSearch(event.target.value); setShown(50); }} placeholder="Name or email" /></label>
    </div>
    {state === "loading" ? <Loading>Loading the history…</Loading>
      : state === "error" ? <p role="alert">The history is unavailable. <button type="button" className="staff-text-button" onClick={() => setAgain(n => n + 1)}>Retry</button></p>
      : matching.length === 0 ? <p className="muted">{entries.length ? "Nothing matches." : "Nothing has changed in this time."}</p>
      : <>
        <ol className="access-history-list">{matching.slice(0, shown).map(e => <li key={String(e.id)}>
          <time dateTime={new Date(e.at * 1000).toISOString()}>{new Date(e.at * 1000).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" })}</time>
          <span>{describeEntry(e, scope)}{text(e.detail?.reason) && <small className="muted"> Reason: {text(e.detail?.reason)}</small>}</span>
        </li>)}</ol>
        {matching.length > shown && <button type="button" className="button raised" onClick={() => setShown(n => n + 50)}>Show more ({matching.length - shown} left)</button>}
      </>}
  </section>;
}
