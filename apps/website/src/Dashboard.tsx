import { ReviewsInbox, reviewsWaiting } from "./ReviewsInbox.tsx";
import { Agencies } from "./Agencies.tsx";
import { StaffSearch } from "./StaffSearch.tsx";
import type { Found } from "./staff-search.ts";
import { Switches } from "./Switches.tsx";
import { Person } from "./Person.tsx";
import { StaffWork } from "./StaffWork.tsx";
import { PlatformOps } from "./PlatformOps.tsx";
import { AccessReview, Health, Signals, Usage } from "./StaffInsight.tsx";
import { useEffect, useState } from "react";
import type { Auth, Me } from "@callerwhale/auth-client";
import { Link } from "./nav.tsx";
import { RoleBadges, type Access } from "./RoleBadges.tsx";
import { PLATFORM_ROLES } from "./roles.ts";
import { ApiError, needsSecondStep, refuseWaiting, useSecondStep } from "./SecondStep.tsx";
import { AnnouncementManager } from "./AnnouncementManager.tsx";
import { PlatformOverview } from "./OwnerViews.tsx";
import { MembersPage } from "./Members.tsx";
import { CostsPage } from "./Debts.tsx";
import { InviteManager, PendingInvitations, WorkspaceManager, WorkspaceSecondStep, activeWords, askAccessDays, idleDays, isIdle, lengthWords } from "./AccessManagement.tsx";
import { AccessHistory } from "./AccessHistory.tsx";
import { AIRequests, AgencyStanding, HandOver, SeatChoice, SupportAccess, SupportedAgencies, OfferedAgencies, OwnerlessAgencies, askTakeover } from "./Ownership.tsx";
import { Monitor } from "./Monitor.tsx";
import { Settings } from "./Settings.tsx";
import { Profile } from "./Profile.tsx";
import { profilePath } from "./profile-path.ts";
import { WorkspaceDashboard } from "./WorkspaceDashboard.tsx";
import { crmUrl, openCrm } from "./crm-url.ts";
import { PutIn, SideBar, TopLinks, usePhone, type BarItem } from "./DashboardBars.tsx";
import { DAILY, EVERYONE, MANAGEMENT } from "./staff-layout.ts";
import { VIEW_TITLES } from "./staff-places.ts";
import { FeedbackButton, StaffHelp, WhatsNew } from "./Help.tsx";
import { Loading } from "./ui.tsx";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

let looking: ReturnType<typeof setTimeout> | undefined;
/** Opens a part of the page just opened, as the page names it: each tab is picked, and the heading brought into view. Pages load first, so it
 * looks for up to eight seconds. */
function showPart(names: string[]) {
  clearTimeout(looking);
  const until = Date.now() + 8000;
  const look = ([name, ...rest]: string[]) => {
    const named = [...document.querySelectorAll<HTMLElement>(".admin-main [role=tab], .admin-main h2, .admin-main h3")].filter(item => item.textContent?.trim().startsWith(name));
    const found = named.find(item => item.getAttribute("role") === "tab") || named[0];
    if (!found) { if (Date.now() < until) looking = setTimeout(look, 100, [name, ...rest]); return; }
    if (found.getAttribute("role") === "tab") { found.click(); found.focus(); } else found.scrollIntoView({ block: "center" });
    if (rest.length) looking = setTimeout(look, 0, rest);
  };
  looking = setTimeout(look, 0, names);
}

type StaffMember = { name: string; email?: string; role: string; user_id?: string; access_ends_at?: number; last_active_at?: number };
/** Up to two capital letters from a name or an email address: "Mohammed Hesham" is MH. */
const initials = (text: string) => (text.split("@")[0].split(/[\s._-]+/).filter(Boolean).slice(0, 2).map(word => word[0]).join("") || "?").toUpperCase();
/** Only the first name goes under the role in the sidebar: the saved one, or the first word of the display name. */
const firstNameOf = (me: { first_name?: unknown; name?: string; email: string }) => String(me.first_name || "").trim() || (me.name || "").trim().split(/\s+/)[0] || me.email;
const roleNames: Record<string, string> = Object.fromEntries(PLATFORM_ROLES.map(role => [role.key, role.name]));

const managerRoles = new Set(["owner", "cofounder", "system_admin"]); // manage staff and the platform; system admins do what the founders do (D391)
const staffRoles = new Set([...managerRoles, "support", "viewer"]); // the staff dashboard: support works in it, a viewer only reads it
export type AdminView = "overview" | "team" | "members" | "person" | "agencies" | "work" | "operations" | "health" | "usage" | "signals" | "switches" | "reviews" | "access" | "costs" | "announcement" | "help" | "monitoring" | "profile" | "account";
const viewFromHash = (hash: string): AdminView => {
  if (hash === "#team" || hash === "#admin-team") return "team";
  if (hash === "#access" || hash === "#admin-manage") return "access";
  if (hash === "#members") return "members";
  if (hash === "#person") return "person";
  if (hash === "#reviews") return "reviews";
  if (hash === "#agencies") return "agencies";
  if (hash === "#switches") return "switches";
  if (hash === "#work") return "work";
  if (hash === "#health") return "health";
  if (hash === "#usage") return "usage";
  if (hash === "#signals") return "signals";
  if (hash === "#operations") return "operations";
  if (hash === "#costs") return "costs";
  if (hash === "#announcement") return "announcement";
  if (hash === "#help") return "help";
  if (hash === "#monitoring") return "monitoring";
  if (hash === "#profile") return "profile";
  if (hash === "#account" || hash === "#admin-account") return "account";
  return "overview";
};
const resetDashboardScroll = () => {
  document.querySelector<HTMLElement>(".dashboard-shell > main")?.scrollTo(0, 0);
  window.scrollTo(0, 0);
};

/** Leaving an agency (D25): access ends at once, and the person's leads stay with their teams for the owner to hand on. */
async function leave(auth: Auth, authBase: string, orgId: string) {
  if (!confirm("Leave this agency? You lose access to it at once. Your leads stay with your team, and the agency can invite you again later.")) return;
  const token = await auth.accessToken();
  const response = await steadyFetch(`${authBase}/v1/orgs/${orgId}/leave`, { method: "POST", headers: token ? { Authorization: `Bearer ${token}` } : {} });
  const result = await response.json().catch(() => null);
  if (!response.ok) { alert(result?.error || "You could not leave the agency right now."); return; }
  location.reload();
}

/** What any signed-in person sees as their overview: their account, memberships, platform role, invitations and (for a workspace owner) the people in the workspace. */
function UsageOverview({ access, auth, authBase, me }: { access: Access; auth: Auth; authBase: string; me: Me }) {
  return <div className="dashboard-page">
    <PendingInvitations auth={auth} authBase={authBase} />
    <OfferedAgencies auth={auth} authBase={authBase} />
    <AIRequests auth={auth} authBase={authBase} />
    {access.workspaces.map(space => <WhatsNew key={`news-${space.org_id}`} auth={auth} authBase={authBase} orgId={space.org_id} />)}
    {access.workspaces.map(space => <AgencyStanding key={space.org_id} auth={auth} authBase={authBase} orgId={space.org_id} />)}
    <div className="dashboard-panels">
      {access.workspaces.length > 0 && <section className="card" aria-labelledby="dashboard-work">
        <h2 id="dashboard-work">Work</h2>
        <p className="muted">{access.workspaces.every(space => space.roles.every(role => role === "client")) ? "What the agency shares with you is in the CRM." : "Your leads, calls and tasks are in the CRM."}</p>
        <a className="button primary" href={crmUrl} onClick={event => { event.preventDefault(); void openCrm(auth); }}>Open the CRM</a>
      </section>}
      <section className="card" aria-labelledby="dashboard-account">
        <h2 id="dashboard-account">Account</h2>
        <p><strong>{me.name || me.email}</strong><br /><span className="muted">{me.email}</span></p>
        <Link to={profilePath(me)}>Your profile →</Link>
      </section>
      <section className="card" aria-labelledby="dashboard-memberships">
        <h2 id="dashboard-memberships">Memberships</h2>
        {access.workspaces.length === 0 && <p>You do not belong to a workspace yet.</p>}
        {access.workspaces.length > 0 && <ul className="membership-list">
          {access.workspaces.map((workspace, index) => <li key={workspace.org_id}>
            <strong>{workspace.name || `Workspace ${index + 1}`}</strong>
            <RoleBadges access={{ platform_role: "", workspaces: [workspace] }} />
            {!workspace.business_owner && <button type="button" className="staff-text-button" onClick={() => void leave(auth, authBase, workspace.org_id)}>Leave</button>}
            {workspace.roles.includes("admin") && <button type="button" className="staff-text-button" onClick={() => void askTakeover(auth, authBase, workspace.org_id)}>Owner unreachable?</button>}
          </li>)}
        </ul>}
      </section>
      <section className="card" aria-labelledby="dashboard-platform">
        <h2 id="dashboard-platform">Platform role</h2>
        <RoleBadges access={{ ...access, workspaces: [] }} />
      </section>
    </div>
    {access.workspaces.filter(space => space.business_owner).map(space => <div className="workspace-access" key={space.org_id}><h2>Workspace access</h2><p className="muted">Manage the people in your workspace.</p>{me.mfa_passed === false ? <WorkspaceSecondStep auth={auth} me={me} /> : <><WorkspaceManager auth={auth} authBase={authBase} orgId={space.org_id} /><InviteManager auth={auth} authBase={authBase} scope="workspace" orgId={space.org_id} /><SeatChoice auth={auth} authBase={authBase} orgId={space.org_id} /><HandOver auth={auth} authBase={authBase} orgId={space.org_id} /><SupportAccess auth={auth} authBase={authBase} orgId={space.org_id} /><AccessHistory auth={auth} authBase={authBase} scope="workspace" orgId={space.org_id} /></>}</div>)}
    {access.workspaces.filter(space => !space.business_owner && space.roles.includes("manager")).map(space => <div className="workspace-access" key={space.org_id}><h2>Your team</h2><p className="muted">Track and manage the callers and closers you run.</p><WorkspaceManager auth={auth} authBase={authBase} orgId={space.org_id} lead /></div>)}
  </div>;
}

function StaffDashboard({ access, auth, authBase, me, onSaved }: { access: Access; auth: Auth; authBase: string; me: Me; onSaved: () => void }) {
  const [staff, setStaff] = useState<StaffMember[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error" | "verify">(me.mfa_passed === false ? "verify" : "loading");
  const [loadProblem, setLoadProblem] = useState(""); // why the staff list could not be shown, in the service's own words
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("tester");
  const [query, setQuery] = useState("");
  const [roleFilter, setRoleFilter] = useState("all");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [setupDetails, setSetupDetails] = useState<{ secret: string; otpauth_url: string } | null>(null);
  const [qrCode, setQrCode] = useState("");
  const [qrError, setQrError] = useState(false);
  const [copyMessage, setCopyMessage] = useState("");
  const [useRecoveryCode, setUseRecoveryCode] = useState(false);
  const [code, setCode] = useState("");
  const [recovery, setRecovery] = useState<string[]>([]);
  const canManage = managerRoles.has(access.platform_role);
  const canAct = access.platform_role !== "viewer"; // a viewer's changes would all be refused, so their buttons are off
  const [view, setView] = useState<AdminView>("overview");
  const [overviewTab, setOverviewTab] = useState<"management" | "usage">("management");
  useEffect(() => {
    const sync = () => {
      // Support lands on its work; everyone else on the overview.
      const next = !location.hash && access.platform_role === "support" ? "work" : viewFromHash(location.hash);
      if (MANAGEMENT.includes(next) && !canManage) {
        history.replaceState(null, "", "#overview");
        setView("overview");
      } else setView(next);
      resetDashboardScroll();
    };
    sync();
    addEventListener("popstate", sync);
    addEventListener("hashchange", sync);
    return () => { removeEventListener("popstate", sync); removeEventListener("hashchange", sync); };
  }, [canManage]);
  const openView = (next: AdminView) => {
    if (recovery.length) return;
    if (view === next && location.hash === `#${next}`) return;
    history.pushState(null, "", `#${next}`);
    setView(next);
    resetDashboardScroll();
  };
  const visibleStaff = staff.filter(person => {
    const matchesText = `${person.name} ${person.email || ""}`.toLowerCase().includes(query.trim().toLowerCase());
    return matchesText && (roleFilter === "all" || person.role === roleFilter);
  }).sort((a, b) => (a.name || a.email || "").localeCompare(b.name || b.email || ""));
  // The access check-up: managed staff not active for a while, and testers with no end date.
  const idleStaff = staff.filter(person => !["owner", "cofounder"].includes(person.role) && person.user_id && isIdle(person.last_active_at));
  const openTesters = staff.filter(person => person.role === "tester" && person.user_id && !person.access_ends_at);
  const editRole = (person: StaffMember) => {
    if (!person.email) return;
    setEmail(person.email);
    setRole(person.role);
    setMessage("");
    requestAnimationFrame(() => document.getElementById("staff-role-form")?.scrollIntoView({ block: "center", behavior: "smooth" }));
  };
  const request = async (method: string, path: string, body?: object) => {
    const token = await auth.accessToken();
    if (!token) throw new Error("Sign in again to continue.");
    const response = await steadyFetch(`${authBase}${path}`, {
      method, headers: { Authorization: `Bearer ${token}`, ...(body ? { "Content-Type": "application/json" } : {}) },
      body: body ? JSON.stringify(body) : undefined,
    });
    if (!response.ok) {
      const problem = await response.json().catch(() => null) as { error?: string; code?: string } | null;
      // A second step done just now is asked for in place, so the screen keeps the code (step_up_required) and lets the person act on it.
      if (problem?.code === "step_up_required") throw new ApiError(problem.error || "Confirm it's you with your authenticator code.", problem.code);
      // Every refusal says its own reason (no second step yet, not staff, a founder's role, an account not found): shown as it is.
      throw new ApiError(problem?.error || (response.status === 403 ? "You do not have access to this." : "Staff information is unavailable. Try again."), problem?.code || "");
    }
    return refuseWaiting(response.status, await response.json());
  };
  const load = async () => {
    setStatus("loading");
    try {
      const data = await request("GET", "/v1/admin/staff") as { staff: StaffMember[] };
      setStaff(data.staff);
      setStatus("ready");
    } catch (error) {
      setStatus(error instanceof ApiError && (error.code === "mfa_required" || error.code === "step_up_required") ? "verify" : "error");
      setLoadProblem(error instanceof Error ? error.message : "");
    }
  };
  useEffect(() => {
    if (me.mfa_passed === false) { setStatus("verify"); return; }
    void load();
  }, [authBase, auth, access.platform_role, me.mfa_passed]);
  useEffect(() => {
    if (!setupDetails) { setQrCode(""); setQrError(false); return; }
    let active = true;
    setQrError(false);
    import("qrcode").then(({ toDataURL }) => toDataURL(setupDetails.otpauth_url, {
      errorCorrectionLevel: "M", margin: 2, width: 224, color: { dark: "#171d1a", light: "#ffffff" },
    })).then(url => { if (active) setQrCode(url); }, () => { if (active) setQrError(true); });
    return () => { active = false; };
  }, [setupDetails]);
  const copy = async (value: string, label: string) => {
    try { await navigator.clipboard.writeText(value); setCopyMessage(`${label} copied.`); }
    catch { setCopyMessage("Copy is unavailable here. Select and copy the text instead."); }
  };
  const downloadRecovery = () => {
    const url = URL.createObjectURL(new Blob([`Caller Whale recovery codes\n\n${recovery.join("\n")}\n`], { type: "text/plain" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = "caller-whale-recovery-codes.txt";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  const second = useSecondStep(auth, "Changing a staff role needs a code entered just now.");
  const assign = (event: React.FormEvent) => {
    event.preventDefault();
    return second.guard(async () => {
      setBusy(true); setMessage("");
      try {
        await request("POST", "/v1/admin/staff", { email: email.trim(), role });
        setEmail("");
        setMessage(role ? "Staff role saved." : "Staff role removed.");
        await load();
      } catch (error) {
        if (needsSecondStep(error)) { setBusy(false); throw error; }
        setMessage(error instanceof Error ? error.message : "Could not save the role.");
        if (error instanceof ApiError && error.code === "approval_waiting") setEmail("");
      }
      setBusy(false);
    });
  };
  const endStaffAccess = (person: StaffMember) => {
    const days = askAccessDays(person.name || person.email || "This person", person.access_ends_at);
    if (days === null || !person.user_id) return Promise.resolve();
    return second.guard(async () => {
      setBusy(true); setMessage("");
      try {
        await request("PUT", `/v1/admin/access-ends/${person.user_id}`, { days });
        setMessage(days ? `End date saved: ${person.name || person.email}'s role ends in ${lengthWords(days)}. They and you get an email two days before.` : `End date removed: ${person.name || person.email}'s role has no end now.`);
        await load();
      } catch (error) {
        if (needsSecondStep(error)) { setBusy(false); throw error; }
        setMessage(error instanceof Error ? error.message : "Could not set the end.");
      }
      setBusy(false);
    });
  };
  const setup = async () => {
    setMessage(""); setBusy(true);
    try { setSetupDetails(await auth.setupMfa()); }
    catch (error) { setMessage(error instanceof Error ? error.message : "Could not start authenticator setup."); }
    setBusy(false);
  };
  const confirm = async (event: React.FormEvent) => { event.preventDefault(); await confirmCode(code.trim()); };
  const confirmCode = async (value: string) => {
    setMessage(""); setBusy(true);
    try {
      if (setupDetails) setRecovery((await auth.confirmMfa(value)).recovery_codes);
      else await auth.verifyMfa(value);
      setCode(""); setSetupDetails(null); setCopyMessage("");
      await load();
    } catch (error) { setMessage(error instanceof Error ? error.message : "That code could not be confirmed."); }
    setBusy(false);
  };
  // How many things wait in Reviews, for the sidebar.
  const [waitingReviews, setWaitingReviews] = useState(0);
  const [openAgency, setOpenAgency] = useState("");
  useEffect(() => { if (status === "ready") reviewsWaiting(request, auth).then(setWaitingReviews, () => setWaitingReviews(0)); }, [status, view]);
  // Where a search result opens: its own page, or its view with the person already searched for.
  const [findMember, setFindMember] = useState("");
  const [openChat, setOpenChat] = useState("");
  const [openPerson, setOpenPerson] = useState("");
  const showPerson = (user: string) => { setOpenPerson(user); openView("person"); };
  const [openWork, setOpenWork] = useState({ tab: "today", query: "", at: 0 });
  const showWork = (tab: string, title = "") => { setOpenWork(last => ({ tab, query: title, at: last.at + 1 })); openView("work"); };
  const openFound = (found: Found) => {
    if (found.place) {
      const { view: next, part, work } = found.place;
      if (next === "work") showWork(work || "today");
      else {
        if (next === "agencies") setOpenAgency("");
        if (next === "members") setFindMember("");
        if (next === "help") setOpenChat("");
        openView(next);
        if (part.length) showPart(part);
      }
      return;
    }
    if (found.kind === "work") { showWork(found.kindKey || "today", found.title); return; }
    if (found.kind === "article") { openView("help"); showPart(["Help articles"]); return; }
    if (found.kind === "agency") { setOpenAgency(found.id); openView("agencies"); }
    else if (found.kind === "person") showPerson(found.id);
    else if (found.kind === "staff") { setQuery(found.detail); setRoleFilter("all"); openView("team"); }
    else if (found.kind === "chat") { setOpenChat(found.id); openView("help"); }
    else openView("access");
  };
  const shownView = recovery.length ? "recovery" : view;
  const viewTitles = { ...VIEW_TITLES, recovery: "Save your recovery codes" };
  const phone = usePhone();
  const locked = recovery.length > 0; // the recovery codes are saved before anything else opens
  const shownLink = view === "person" ? "members" : view; // one person's page belongs to Members
  const items = (keys: AdminView[]): BarItem[] => keys.filter(key => canManage || !MANAGEMENT.includes(key)).map(key => ({
    key, label: viewTitles[key], current: shownLink === key, badge: key === "reviews" ? waitingReviews : 0,
    onOpen: () => {
      // Opened from a bar, a page starts fresh, not on what a search or a link left there.
      if (key === "members") setFindMember("");
      if (key === "agencies") setOpenAgency("");
      if (key === "help") setOpenChat("");
      if (key === "work") setOpenWork(last => ({ tab: "today", query: "", at: last.at + 1 }));
      openView(key);
    },
  }));
  const managing = items(MANAGEMENT);
  // A page named in a bar needs no title of its own (it is still read out). On a phone, management is in the menu, so its pages keep theirs.
  const named = !locked && shownLink !== "profile" && shownLink !== "account" && !(phone && MANAGEMENT.includes(shownLink));
  const search = status === "ready" && !locked && <StaffSearch request={request} canManage={canManage} onOpen={openFound} />;
  return <div className="admin-layout">
    {!phone && !locked && <PutIn place="dash-top"><TopLinks items={items(DAILY)} />{search}</PutIn>}
    {phone && !locked && managing.length > 0 && <PutIn place="dash-mobile"><p>Management</p><TopLinks items={managing} /></PutIn>}
    <SideBar side="left" label="Dashboard" before={phone ? search : undefined} groups={locked ? [] : [...(phone ? [{ items: items(DAILY) }] : []), { items: items(EVERYONE) }]}
      head={<><span className="admin-sidebar-mark" aria-hidden="true">{me.avatar ? <img src={String(me.avatar)} alt="" /> : initials(me.name || me.email)}</span><span><strong>{access.platform_role === "owner" ? "Owner" : roleNames[access.platform_role] || access.platform_label || "Staff"}</strong><small>{firstNameOf(me)}</small></span></>}>
      {locked && <p className="admin-sidebar-note">Save your recovery codes to continue.</p>}
    </SideBar>
    <div className="admin-main"><section className={`admin-workspace admin-view-${shownView}`} aria-labelledby="dashboard-administration">
    <header className={`admin-view-header${named ? " is-named" : ""}`}><h1 id="dashboard-administration">{viewTitles[shownView]}</h1></header>
    {shownView !== "account" && shownView !== "profile" && !recovery.length && status === "loading" && <Loading kind="page">Loading platform staff…</Loading>}
    {shownView !== "account" && shownView !== "profile" && !recovery.length && status === "verify" && <div className="staff-verify">
      <span className="eyebrow">Two-step security</span>
      <h3>{setupDetails ? "Connect your authenticator" : me.mfa_enrolled ? "Confirm it’s you" : "Protect your staff access"}</h3>
      <p className="muted">{setupDetails ? "Scan this QR code in your authenticator app, then enter its six-digit code below." : me.mfa_enrolled ? "Enter a code from your authenticator app to open the staff dashboard." : "Set up an authenticator app to open the staff dashboard. This takes about a minute."}</p>
      {!me.mfa_enrolled && !setupDetails && <button type="button" className="button primary" onClick={() => void setup()} disabled={busy}>{busy ? "Starting…" : "Set up authenticator"}</button>}
      {setupDetails && <div className="staff-setup">
        <div className="staff-qr">{qrCode ? <img src={qrCode} width="224" height="224" alt="QR code to add Caller Whale to your authenticator app" /> : <span role="status">{qrError ? "QR unavailable. Use the setup key instead." : "Preparing QR code…"}</span>}</div>
        <div className="staff-setup-instructions"><strong>Using the same phone?</strong><p>Choose “Enter a setup key” in your authenticator app. Use Caller Whale as the account name.</p><div className="staff-secret"><code>{setupDetails.secret}</code><button type="button" className="button raised" onClick={() => void copy(setupDetails.secret, "Setup key")}>Copy key</button></div><p className="fine">Keep this key private. The QR code contains the same key.</p></div>
      </div>}
      {(me.mfa_enrolled || setupDetails) && <form className="staff-code-form" onSubmit={confirm}>
        <label htmlFor="staff-auth-code">{useRecoveryCode && !setupDetails ? "Recovery code" : "Six-digit code"}</label>
        <div className="staff-code-row"><input id="staff-auth-code" inputMode={useRecoveryCode && !setupDetails ? "text" : "numeric"} autoComplete="one-time-code" required minLength={setupDetails || !useRecoveryCode ? 6 : undefined} maxLength={setupDetails || !useRecoveryCode ? 6 : undefined} pattern={setupDetails || !useRecoveryCode ? "[0-9]{6}" : undefined} placeholder={useRecoveryCode && !setupDetails ? "Enter a recovery code" : "000000"} value={code} onChange={event => { const digits = setupDetails || !useRecoveryCode; const value = digits ? event.target.value.replace(/\D/g, "").slice(0, 6) : event.target.value; setCode(value); if (digits && value.length === 6 && !busy) void confirmCode(value); }} /><button className="button primary" disabled={busy}>{busy ? "Checking…" : setupDetails ? "Finish setup" : "Verify and continue"}</button></div>
        {!setupDetails && <button type="button" className="staff-text-button" onClick={() => { setUseRecoveryCode(value => !value); setCode(""); }}>{useRecoveryCode ? "Use authenticator code instead" : "Use a recovery code instead"}</button>}
      </form>}
      {copyMessage && <p className="fine" role="status">{copyMessage}</p>}
      {message && <p className="notice bad" role="alert">{message}</p>}
    </div>}
    {recovery.length > 0 && <div className="staff-recovery" role="status"><span className="eyebrow">One-time backup</span><h3>Save your recovery codes</h3><p>These codes can restore staff access if you lose your authenticator. Each code works once. They will not be shown again after you leave this page.</p><ol>{recovery.map(value => <li key={value}><code>{value}</code></li>)}</ol><div className="staff-recovery-actions"><button type="button" className="button raised" onClick={() => void copy(recovery.join("\n"), "Recovery codes")}>Copy codes</button><button type="button" className="button raised" onClick={downloadRecovery}>Download text file</button></div>{copyMessage && <p className="fine" role="status">{copyMessage}</p>}<button type="button" className="button primary" onClick={() => { setRecovery([]); setCopyMessage(""); }}>I saved my codes</button></div>}
    {shownView !== "account" && shownView !== "profile" && !recovery.length && status === "error" && <div className="admin-feedback card" role="alert"><h2>Staff information is unavailable</h2><p>{loadProblem || "Check your connection and try again."}</p><button type="button" className="button primary" onClick={() => void load()}>Try again</button></div>}
    {status === "ready" && shownView === "overview" && (canManage
      ? <>
        <div className="overview-top"><div className="settings-tabs" role="tablist" aria-label="Overview">
          {([["management", "Caller Whale"], ["usage", "My account"]] as const).map(([key, label]) => <button key={key} type="button" role="tab" id={`overview-tab-${key}`} aria-selected={overviewTab === key} aria-controls={`overview-panel-${key}`} className={overviewTab === key ? "is-current" : ""} onClick={() => setOverviewTab(key)}>{label}</button>)}
        </div><div id="overview-todo" /></div>
        <div role="tabpanel" id={`overview-panel-${overviewTab}`} aria-labelledby={`overview-tab-${overviewTab}`}>
          {overviewTab === "management"
            ? <PlatformOverview request={request} openCosts={() => openView("costs")} waiting={waitingReviews} openReviews={() => openView("reviews")} />
            : <UsageOverview access={access} auth={auth} authBase={authBase} me={me} />}
        </div>
      </>
      : <UsageOverview access={access} auth={auth} authBase={authBase} me={me} />)}
    {status === "ready" && shownView === "members" && <MembersPage request={request} auth={auth} role={access.platform_role} find={findMember} onOpen={showPerson} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {status === "ready" && shownView === "person" && (openPerson ? <Person request={request} auth={auth} role={access.platform_role} canManage={canManage} user={openPerson} onAgency={org => { setOpenAgency(org); openView("agencies"); }} onBack={() => openView("members")} /> : <MembersPage request={request} auth={auth} role={access.platform_role} onOpen={showPerson} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />)}
    {canManage && status === "ready" && shownView === "costs" && <CostsPage openUsage={() => openView("usage")} request={request} auth={auth} saved={String(me.currency || "")} />}
    {canManage && status === "ready" && shownView === "announcement" && <AnnouncementManager request={request} auth={auth} />}
    {status === "ready" && shownView === "help" && <StaffHelp auth={auth} authBase={authBase} canAct={canAct} open={openChat} />}
    {status === "ready" && shownView === "work" && <StaffWork key={openWork.at} start={openWork} request={request} auth={auth} canManage={canManage} canAct={canAct} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {status === "ready" && shownView === "health" && <Health request={request} auth={auth} canAct={canAct} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {canManage && status === "ready" && shownView === "usage" && <Usage openCosts={() => openView("costs")} request={request} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {canManage && status === "ready" && shownView === "signals" && <Signals request={request} auth={auth} onAgency={org => { setOpenAgency(org); openView("agencies"); }} onPerson={showPerson} />}
    {status === "ready" && shownView === "operations" && <PlatformOps request={request} auth={auth} canManage={canManage} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {canManage && status === "ready" && shownView === "switches" && <Switches request={request} auth={auth} onAgency={org => { setOpenAgency(org); openView("agencies"); }} />}
    {status === "ready" && shownView === "agencies" && <Agencies request={request} auth={auth} canManage={canManage} canAct={canAct} openOrg={openAgency} onOpen={setOpenAgency} onPerson={showPerson} />}
    {status === "ready" && shownView === "reviews" && <ReviewsInbox request={request} auth={auth} canManage={canManage} canAct={canAct} />}
    {canManage && status === "ready" && shownView === "monitoring" && <Monitor request={request} auth={auth} />}
    {status === "ready" && shownView === "team" && <section className="admin-team card" aria-labelledby="admin-team-title"><div className="admin-section-heading"><div><h2 id="admin-team-title">Staff</h2></div><span className="admin-count">{query || roleFilter !== "all" ? `${visibleStaff.length} of ${staff.length}` : staff.length} {staff.length === 1 ? "person" : "people"}</span></div>
        <div className="admin-toolbar"><label>Search people<input maxLength={200} type="search" placeholder="Name or email" value={query} onChange={event => setQuery(event.target.value)} /></label><label>Role<select value={roleFilter} onChange={event => setRoleFilter(event.target.value)}><option value="all">All roles</option><option value="owner">Owner</option><option value="cofounder">Cofounder</option><option value="system_admin">System admin</option><option value="support">Support</option><option value="viewer">Viewer</option><option value="tester">Tester</option></select></label></div>
        {canManage && (idleStaff.length > 0 || openTesters.length > 0) && <p className="notice" role="note"><strong>Access check-up:</strong> {idleStaff.length > 0 ? `${idleStaff.length === 1 ? "1 staff member has" : `${idleStaff.length} staff members have`} not been active for ${idleDays} days or more (${idleStaff.slice(0, 5).map(person => person.name || person.email).join(", ")}). ` : ""}{openTesters.length > 0 ? `${openTesters.length === 1 ? "1 tester has" : `${openTesters.length} testers have`} no end date. ` : ""}Remove the role or set an end date for anyone who no longer needs it.</p>}{staff.length === 0 ? <div className="admin-empty"><h3>No staff to show yet</h3><p>When an account receives platform access, it will appear here.</p>{canManage && <button type="button" className="button primary" onClick={() => document.getElementById("staff-role-form")?.scrollIntoView({ block: "center", behavior: "smooth" })}>Assign a role</button>}</div> : visibleStaff.length === 0 ? <div className="admin-empty"><h3>No matches</h3><p>Try a different name, email, or role.</p><button type="button" className="button raised" onClick={() => { setQuery(""); setRoleFilter("all"); }}>Clear filters</button></div> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th scope="col">Person</th><th scope="col">Role</th><th scope="col">Access</th><th scope="col"><span className="sr-only">Action</span></th></tr></thead><tbody>{visibleStaff.map((person, index) => <tr key={person.email || `${person.role}-${index}`}><td data-label="Person"><span className="admin-person"><span className="admin-person-avatar" aria-hidden="true">{(person.name || person.email || "?").charAt(0).toUpperCase()}</span><span><strong>{person.name || person.email}</strong>{person.email && <small>{person.email}</small>}</span></span></td><td data-label="Role"><span className={`staff-role staff-role-${person.role}`}>{roleNames[person.role] || person.role}</span></td><td data-label="Access">{person.role === "owner" || person.role === "cofounder" ? "Permanent" : person.access_ends_at ? `Ends ${new Date(person.access_ends_at * 1000).toLocaleDateString()}` : "Until removed"}{person.user_id && <small className={`staff-last-active${isIdle(person.last_active_at) && person.role !== "owner" && person.role !== "cofounder" ? " idle-flag" : ""}`}>{activeWords(person.last_active_at)}</small>}</td><td data-label="Action">{canManage && person.email && (person.role === "system_admin" || person.role === "tester") && <span className="invitation-row-actions"><button type="button" className="staff-text-button" onClick={() => editRole(person)}>Edit role</button>{person.user_id && <button type="button" className="staff-text-button" disabled={busy} onClick={() => void endStaffAccess(person)}>{person.access_ends_at ? "Change end date" : "Set end date"}</button>}</span>}</td></tr>)}</tbody></table></div>}
      </section>}
    {canManage && status === "ready" && shownView === "team" && <section id="staff-role-form" className="admin-manage card" aria-labelledby="admin-manage-title"><div><h2 id="admin-manage-title">Give or change a role</h2><p className="muted">For an account that has already signed in. Owner and cofounder roles are permanent.</p></div>{second.prompt}<form className="staff-form" onSubmit={assign}><div className="staff-fields"><label>Account email<input maxLength={254} type="email" required value={email} onChange={event => setEmail(event.target.value)} placeholder="person@example.com" /></label><label>Role<select value={role} onChange={event => setRole(event.target.value)}><option value="system_admin">System admin</option><option value="support">Support</option><option value="viewer">Viewer (read-only)</option><option value="tester">Tester</option><option value="">Remove role</option></select></label><button className="button primary" disabled={busy}>{busy ? "Saving…" : "Save access"}</button></div>{message && <p className={message.includes("saved") || message.includes("removed") || message.startsWith("Sent for approval") ? "notice" : "notice bad"} role="status">{message}</p>}</form></section>}
    {canManage && status === "ready" && shownView === "access" && <InviteManager auth={auth} authBase={authBase} scope="platform" founder={access.platform_role === "owner" || access.platform_role === "cofounder"} myOrgId={access.workspaces.find(space => space.business_owner)?.org_id || ""} />}
    {canManage && status === "ready" && shownView === "access" && <AccessReview request={request} auth={auth} />}
    {canManage && status === "ready" && shownView === "access" && <AccessHistory auth={auth} authBase={authBase} scope="platform" />}
    {canManage && status === "ready" && shownView === "access" && <OwnerlessAgencies auth={auth} authBase={authBase} />}
    {status === "ready" && shownView === "access" && <SupportedAgencies auth={auth} authBase={authBase} />}
    {shownView === "account" && <Settings embedded me={me} auth={auth} authBase={authBase} onSaved={onSaved} />}
    {shownView === "profile" && <Profile me={me} auth={auth} authBase={authBase} onSaved={onSaved} />}
  </section></div>
    {!phone && !locked && managing.length > 0 && <SideBar side="right" label="Management" head={<strong>Management</strong>} groups={[{ items: managing }]} />}
  </div>;
}

export function Dashboard({ me, auth, authBase, onSaved = () => {} }: { me: Me | null | undefined; auth: Auth; authBase: string; onSaved?: () => void }) {
  const [access, setAccess] = useState<Access | null>(null);
  const [status, setStatus] = useState<"loading" | "ready" | "unavailable">("loading");
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    if (!me) return;
    const controller = new AbortController();
    setStatus("loading");
    auth.accessToken().then(async token => {
      if (!token) throw new Error("No session");
      const response = await steadyFetch(`${authBase}/v1/me/access`, {
        headers: { Authorization: `Bearer ${token}` },
        signal: controller.signal,
      });
      if (!response.ok) throw new Error("Membership unavailable");
      return response.json() as Promise<Access>;
    }).then(profile => {
      if (controller.signal.aborted) return;
      setAccess(profile);
      setStatus("ready");
    }).catch(() => {
      if (!controller.signal.aborted) setStatus("unavailable");
    });
    return () => controller.abort();
  }, [me?.id, auth, authBase, retry]);

  if (!me) return <div className="admin-feedback card"><Loading kind="page">Loading your dashboard…</Loading></div>;
  if (status === "loading") return <div className="admin-feedback card"><Loading kind="page">Checking your account and access…</Loading></div>;
  if (status === "unavailable" || !access) return <div className="admin-feedback card" role="alert"><h1>We couldn’t load your dashboard</h1><p>Your account is signed in, but access details are unavailable right now.</p><button type="button" className="button primary" onClick={() => setRetry(value => value + 1)}>Try again</button></div>;
  if (staffRoles.has(access.platform_role)) return <StaffDashboard access={access} auth={auth} authBase={authBase} me={me} onSaved={onSaved} />;
  // An agency owner, solo operator or team manager runs a workspace from a dashboard of its own, with a sidebar.
  if (access.workspaces.some(space => space.business_owner || space.roles.includes("manager"))) return <WorkspaceDashboard access={access} auth={auth} authBase={authBase} me={me} onSaved={onSaved} />;
  return <div className="dashboard-page">
    <header className="page-head">
      <h1>Your dashboard</h1>
    </header>
    <UsageOverview access={access} auth={auth} authBase={authBase} me={me} />
  </div>;
}
