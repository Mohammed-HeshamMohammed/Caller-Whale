import { useCallback, useEffect, useState } from "react";
import type { Auth, Me } from "@callerwhale/auth-client";
import { PutIn, SideBar, usePhone, type BarItem } from "./DashboardBars.tsx";
import type { Access } from "./RoleBadges.tsx";
import { InviteManager, PendingInvitations, WorkspaceManager } from "./AccessManagement.tsx";
import { AccessHistory } from "./AccessHistory.tsx";
import { Settings } from "./Settings.tsx";
import { chooseWorkspace, chosenWorkspace, useAsked } from "./dashboard-link.ts";
import { authCall, endsSoon, isWorking, loadActivity, makesCalls, minutesWords, percent, planWords, takesSeat, type Members, type Person, type Plan, type Totals } from "./workspace-data.ts";
import { profilePath } from "./profile-path.ts";
import { crmUrl, openCrm } from "./crm-url.ts";
import { SurveyCard } from "./StaffTools.tsx";
import { MyPhoneNumbers } from "./MyPhoneNumbers.tsx";
import { SeatChoice } from "./Ownership.tsx";
import { ChoosePlan, PaymentNotes, PlanActions, plansToChoose, usePayment } from "./PlanPayment.tsx";
import { EarlyFeatures, FeedbackButton, SupportChats, WhatsNew } from "./Help.tsx";
import { Loading } from "./ui.tsx";

type View = "overview" | "team" | "numbers" | "invitations" | "activity" | "support" | "account";

const ROLE_NAMES: Record<string, string> = { owner: "Agency owner", solo: "Solo operator", manager: "Team lead", admin: "Admin", researcher: "Data researcher", caller: "Caller", closer: "Acquisitions / closer", client: "Client" };
const initials = (text: string) => (text.split("@")[0].split(/[\s._-]+/).filter(Boolean).slice(0, 2).map(word => word[0]).join("") || "?").toUpperCase();
const firstNameOf = (me: Me) => String(me.first_name || "").trim() || (me.name || "").trim().split(/\s+/)[0] || me.email;
const viewFromHash = (hash: string): View => (["team", "numbers", "invitations", "activity", "support", "account"].includes(hash.slice(1)) ? (hash.slice(1) as View) : "overview");
const when = (value?: string) => (value ? new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");

/** The workspace's plan as its owner sees it, the people in it, and what is waiting. `pays` is the agency's owner, who alone pays for it. */
function WorkspaceOverview({ auth, authBase, orgId, owner, pays, open }: { auth: Auth; authBase: string; orgId: string; owner: boolean; pays: boolean; open: (view: View) => void }) {
  const [plan, setPlan] = useState<Plan | null>(null);
  const [planError, setPlanError] = useState("");
  const [people, setPeople] = useState<Members | null>(null);
  const [asked, setAsked] = useState(false); // they asked to see the plans
  const [toApprove, setToApprove] = useState(0); // team leads' invitations, which are sent only once the owner says yes
  const loadPlan = useCallback(() => { authCall(auth, authBase, `/v1/orgs/${orgId}/standing`).then(found => { setPlan(found); setPlanError(""); }, error => setPlanError(error.message)); }, [auth, authBase, orgId]);
  useEffect(() => {
    loadPlan();
    authCall(auth, authBase, `/v1/orgs/${orgId}/members`).then(setPeople, () => setPeople(null));
    if (owner) authCall(auth, authBase, `/v1/orgs/${orgId}/overview-card`).then(card => setToApprove(card.invitations_waiting_approval || 0), () => setToApprove(0));
  }, [auth, authBase, orgId, owner, loadPlan]);
  const payment = usePayment(auth, authBase, orgId, pays, plan, loadPlan);
  const canBuy = Boolean(payment.billing?.open && payment.billing.buy);
  // The plans open by themselves for an agency that has none, needs to pay or has a trial about to end; otherwise when asked for.
  const choosing = Boolean(plan) && plansToChoose(payment).length > 0 && (asked || (canBuy && (!plan?.plan || plan.payment_required || (plan.status === "trialing" && endsSoon(plan)))));
  const working = people?.members.filter(isWorking) || [];
  const calling = people?.seats_used ?? working.filter(takesSeat).length; // a team lead's list holds only their own people
  const free = working.filter(person => !person.suspended_at && !takesSeat(person)).length;
  // A plan for one caller, held by an owner who would rather give the seat to a caller.
  const holdsSeat = pays && Boolean(plan?.seats) && calling >= (plan?.seats || 0) && Boolean(people?.members.some(person => person.roles.includes("owner") && makesCalls(person)));
  const clients = (people?.members.length || 0) - working.length;
  const suspended = people?.members.filter(person => person.suspended_at).length || 0;
  return <div className="dashboard-page">
    <PendingInvitations auth={auth} authBase={authBase} />
    <PaymentNotes payment={payment} />
    {toApprove > 0 && <p className="notice" role="status"><strong>{toApprove === 1 ? "1 invitation waits" : `${toApprove} invitations wait`} for your approval.</strong> A team lead sent {toApprove === 1 ? "it" : "them"}; nothing is emailed before you say yes. <button type="button" className="staff-text-button" onClick={() => open("invitations")}>Review {toApprove === 1 ? "it" : "them"} →</button></p>}
    {pays && <SeatChoice key={plan?.seats} auth={auth} authBase={authBase} orgId={orgId} />}
    {choosing && <ChoosePlan payment={payment} plan={plan} calling={calling} asked={asked} />}
    {owner && <SurveyCard auth={auth} authBase={authBase} orgId={orgId} />}
    <div className="dashboard-panels">
      <section className="card" aria-labelledby="ws-plan">
        <h2 id="ws-plan">Plan</h2>
        {planError ? <p className="muted">{planError}</p> : !plan ? <Loading rows={2} /> : !plan.plan ? <p className="muted">{canBuy ? "No plan yet. Choose one above to start." : "No plan yet. Caller Whale gives your workspace its plan."}</p> : <>
          <p><strong>{plan.plan_name || plan.plan}</strong><br /><span className="muted">{planWords(plan, canBuy || payment.billing?.manage)}</span></p>
          <p className="muted">{plan.seats ? `${calling} of ${plan.seats} ${plan.seats === 1 ? "seat" : "seats"} used` : `${calling} ${calling === 1 ? "person makes" : "people make"} calls`}{free ? ` · ${free} ${free === 1 ? "manages" : "manage"} without a seat` : ""}</p>
          {minutesWords(plan) && <p className="muted">{minutesWords(plan)}</p>}
          {holdsSeat && <p className="muted">You use a seat because you make calls. If you only manage, <button type="button" className="staff-text-button" onClick={() => open("team")}>stop making calls</button> to give it to a caller.</p>}
        </>}
        <PlanActions payment={payment} choosing={choosing} onChoose={() => setAsked(true)} />
      </section>
      <section className="card" aria-labelledby="ws-people">
        <h2 id="ws-people">People</h2>
        {!people ? <Loading rows={1} /> : <p><strong>{working.length}</strong> working{owner ? ` · ${people.teams.length} ${people.teams.length === 1 ? "team" : "teams"}` : ""}{clients ? ` · ${clients} ${clients === 1 ? "client" : "clients"}` : ""}{suspended ? ` · ${suspended} suspended` : ""}</p>}
        <button type="button" className="staff-text-button" onClick={() => open("team")}>{owner ? "Manage teams and members →" : "See your team →"}</button>
      </section>
      <section className="card" aria-labelledby="ws-work">
        <h2 id="ws-work">Work</h2>
        <p className="muted">Leads, calls, tasks and lists are in the CRM.</p>
        <a className="button primary" href={crmUrl} onClick={event => { event.preventDefault(); void openCrm(auth); }}>Open the CRM</a>
        <button type="button" className="staff-text-button" onClick={() => open("activity")}>See what everyone did →</button>
      </section>
    </div>
  </div>;
}

/** What each person did over a range of days, from the CRM: the owner sees everyone, a team manager their own callers and closers. */
function TeamActivity({ auth, orgId }: { auth: Auth; orgId: string }) {
  const [days, setDays] = useState(7);
  useAsked("activity", asked => { if ([1, 7, 30].includes(asked.days)) setDays(asked.days); });
  const [data, setData] = useState<(Person & Partial<Totals>)[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    setError(""); setData(null);
    loadActivity(auth, orgId, days).then(body => live && setData(body), cause => live && setError(cause instanceof Error ? cause.message : "The team's numbers could not be loaded."));
    return () => { live = false; };
  }, [auth, orgId, days]);
  const rows = data || [];
  const n = (value?: number) => (value || 0).toLocaleString();
  return <section className="admin-manage card" aria-labelledby="ws-activity">
    <div className="admin-section-heading"><div><h2 id="ws-activity">What everyone did</h2><p className="muted">Counted from calls, notes and tasks in the CRM.</p></div>
      <div className="settings-tabs" role="tablist" aria-label="Range">{[[1, "Today"], [7, "7 days"], [30, "30 days"]].map(([value, label]) => <button key={value} type="button" role="tab" aria-selected={days === value} className={days === value ? "is-current" : ""} onClick={() => setDays(Number(value))}>{label}</button>)}</div></div>
    {error ? <p className="notice bad" role="alert">{error}</p> : !data ? <Loading kind="table">Counting…</Loading> : rows.length === 0 ? <p className="muted">Nobody to show yet.</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Person</th><th>Calls</th><th>Reached</th><th>Qualified</th><th>Callbacks</th><th>Wrong / DNC</th><th>Leads held</th><th>Tasks done</th><th>Open tasks</th><th>Last active</th></tr></thead><tbody>{rows.map(row => <tr key={row.user_id}>
      <td>{row.name}<small className="admin-member-email">{row.roles.map(role => ROLE_NAMES[role] || role).join(", ")}{row.team_name ? ` · ${row.team_name}` : ""}{row.suspended ? " · Suspended" : ""}</small></td>
      <td>{n(row.dials)}</td><td>{n(row.connects)} <small>{percent(row.connects || 0, row.dials || 0)}</small></td><td>{n(row.qualified)}</td><td>{n(row.callbacks)}</td>
      <td>{n(row.bad_numbers)} / {n(row.do_not_call)}</td><td>{n(row.leads_held)}</td><td>{n(row.tasks_done)}</td><td>{n(row.tasks_open)}{row.tasks_overdue ? <small> {row.tasks_overdue} overdue</small> : null}</td><td>{when(row.last_active)}</td>
    </tr>)}</tbody></table></div>}
  </section>;
}

/** The dashboard of an agency owner, solo operator or team manager: a sidebar with their workspace's overview, team, invitations
 * (owner), activity, profile and settings. */
export function WorkspaceDashboard({ access, auth, authBase, me, onSaved }: { access: Access; auth: Auth; authBase: string; me: Me; onSaved: () => void }) {
  const spaces = access.workspaces.filter(space => space.business_owner || space.roles.includes("manager") || space.roles.includes("admin"));
  const [orgId, setOrgId] = useState(() => spaces.find(item => item.org_id === chosenWorkspace())?.org_id || spaces[0]?.org_id || "");
  const [view, setView] = useState<View>(() => (typeof window === "undefined" ? "overview" : viewFromHash(window.location.hash)));
  useEffect(() => {
    const follow = () => setView(viewFromHash(window.location.hash));
    window.addEventListener("hashchange", follow);
    window.addEventListener("popstate", follow); // the chat opens a section by its address (nav.tsx go)
    return () => { window.removeEventListener("hashchange", follow); window.removeEventListener("popstate", follow); };
  }, []);
  const space = spaces.find(item => item.org_id === orgId) || spaces[0];
  const owner = Boolean(space?.business_owner) || Boolean(space?.roles.includes("admin"));
  // The owner and admins invite anyone; a team lead invites callers, closers and researchers into the teams they lead.
  const canInvite = owner || Boolean(space?.roles.includes("manager"));
  const solo = Boolean(space?.roles.includes("solo"));
  const open = (next: View) => { window.history.replaceState(null, "", next === "overview" ? window.location.pathname : `#${next}`); setView(next); window.scrollTo(0, 0); };
  const titles: Record<View, string> = { overview: "Overview", team: owner ? (solo ? "Clients" : "Teams and members") : "Your team", numbers: "Phone numbers", invitations: "Invitations", activity: "Activity", support: "Support", account: "Settings" };
  const phone = usePhone();
  const item = (key: View): BarItem => ({ key, label: titles[key], current: view === key, onOpen: () => open(key) });
  const crm = <a href={crmUrl} onClick={event => { event.preventDefault(); void openCrm(auth); }}>Open the CRM</a>;
  return <div className="admin-layout">
    {!phone && <PutIn place="dash-top">{crm}</PutIn>}
    <SideBar side="left" label="Workspace" before={phone ? crm : undefined} groups={[{ items: [item("overview"), item("team"), ...(owner ? [item("numbers")] : []), ...(canInvite ? [item("invitations")] : []), item("activity"), ...(owner ? [item("support")] : [])] }]}
      head={<><span className="admin-sidebar-mark" aria-hidden="true">{me.avatar ? <img src={String(me.avatar)} alt="" /> : initials(me.name || me.email)}</span><span><strong>{space?.business_owner ? (solo ? "Solo operator" : "Agency owner") : space?.roles.includes("admin") ? "Admin" : "Team lead"}</strong><small>{firstNameOf(me)}</small></span></>}>
      {spaces.length > 1 && <label className="admin-sidebar-note">Workspace<select value={space?.org_id} onChange={event => { setOrgId(event.target.value); chooseWorkspace(event.target.value); }}>{spaces.map((item, index) => <option key={item.org_id} value={item.org_id}>{item.name || `Workspace ${index + 1}`}</option>)}</select></label>}
    </SideBar>
    <div className="admin-main"><section className={`admin-workspace admin-view-${view}`} aria-labelledby="ws-title">
      <header className={`admin-view-header${view === "account" ? "" : " is-named"}`}><h1 id="ws-title">{titles[view]}</h1></header>
      {!space ? <p className="muted">You do not run a workspace yet.</p> : <>
        {view === "overview" && <WhatsNew key={`news-${space.org_id}`} auth={auth} authBase={authBase} orgId={space.org_id} />}
        {view === "overview" && <WorkspaceOverview key={space.org_id} auth={auth} authBase={authBase} orgId={space.org_id} owner={owner} pays={Boolean(space.business_owner)} open={open} />}
        {view === "team" && <WorkspaceManager key={space.org_id} auth={auth} authBase={authBase} orgId={space.org_id} myId={me.id} lead={!owner} solo={solo} />}
        {view === "numbers" && owner && <MyPhoneNumbers key={space.org_id} auth={auth} authBase={authBase} orgId={space.org_id} owner={Boolean(space.business_owner)} />}
        {view === "invitations" && canInvite && <InviteManager key={space.org_id} auth={auth} authBase={authBase} scope="workspace" orgId={space.org_id} leadId={owner ? "" : me.id} solo={solo} />}
        {view === "invitations" && canInvite && <AccessHistory key={`history-${space.org_id}`} auth={auth} authBase={authBase} scope="workspace" orgId={space.org_id} />}
        {view === "activity" && <TeamActivity key={space.org_id} auth={auth} orgId={space.org_id} />}
        {view === "support" && owner && <SupportChats key={space.org_id} auth={auth} authBase={authBase} orgId={space.org_id} />}
        {/* Today's only early feature is new rules for teams, which someone working alone has none of. */}
        {view === "account" && !solo && <EarlyFeatures key={`early-${space.org_id}`} auth={auth} authBase={authBase} orgId={space.org_id} owner={Boolean(space.business_owner)} />}
        {view === "account" && <Settings embedded me={me} auth={auth} authBase={authBase} onSaved={onSaved} />}
        <FeedbackButton auth={auth} authBase={authBase} orgId={space.org_id} />
      </>}
    </section></div>
  </div>;
}
