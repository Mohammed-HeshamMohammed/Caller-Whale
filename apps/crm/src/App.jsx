import { flushSync } from "react-dom";
import { Fragment, Suspense, lazy, useCallback, useEffect, useMemo, useReducer, useRef, useState } from "react";
import { Bell, CalendarBlank, ChatCircle, CheckCircle, HouseLine, List, MagnifyingGlass, Target, WarningCircle, WifiSlash, X } from "@phosphor-icons/react";
import { ROLES, setWorkspaceTimeZone, shownAt, today } from "./data.ts";
import { loadPersonalPreferences, savePersonalPreferences, START_PAGES } from "./personal-preferences.ts";
import { loadWorkspace, saveWorkspace } from "./workspace-store.ts";
import { setLearnedHeaders } from "./skiptrace-fields.ts";
import { usePage } from "./usePage.js";
import { byDue, callbackLabel, capability, conversationPath, countSince, dayLabel, loadState, navCounts, personalProfile, reducer, visibleLeads, visibleTasks, visibleThreads } from "./model.ts";
import { api, apiBase, auth, setApiBase, setOrganization } from "./remote/api.ts";
import { SNAPSHOT_PAGE, SyncEngine } from "./remote/engine.ts";
import { Messaging, messagingBase } from "./remote/messaging.ts";
import { LeadTalk } from "./remote/leadtalk.ts";
import { MemoryVault, Vault } from "./remote/vault.ts";
import { dropWork, heldCount, holdWork, screenBusy, takeWork } from "./remote/held-work.ts";
import { LOCAL_ONLY, refusedNow, remoteReducer, sendCheck, syncAction } from "./remote/session.ts";
import { goOff, phoneState, stopPhone } from "./remote/phone.ts";
import { distinctPeople, knownAs, withKnownNames } from "./remote/names.ts";
import { textFinds } from "./search.ts";
import { applyIdentity, labelFor, operationFor } from "./remote/translate.ts";
import { importPath, importStatusMessage, needsImportAction } from "./remote/source-list-imports.js";
import { saveWorkspaceChoice } from "./remote/workspace-choice.ts";
import { loadNotices, readAllNotices, readNotice, startNotices, useNotices } from "./remote/notices.ts";
import { loadGoals, needsGoal, openGoals, startGoals, useGoals } from "./remote/goals.ts";
import { CrmContext } from "./context.jsx";
import { clearDrafts } from "./handoff-draft.ts";
import { Button, CountBadge, counted, Empty, Modal, PageTransition, Search, money, useHeld, usePresence } from "./ui.jsx";
import { LiveCaptions } from "./LiveCaptions.jsx";
import { PhoneDialer } from "./PhoneDialer.jsx";
import { StatusWatch } from "./StatusWatch.jsx";
import { captionsFor, getCallSession, subscribeCallLog } from "./callSession.ts";
import { calling } from "./calling.ts";
import { ErrorBoundary } from "./ErrorBoundary.jsx";
import { Sidebar } from "./Sidebar.jsx";
import { WindowStrip, windowDrag } from "./WindowStrip.jsx";
import { CallerWhaleMenu } from "./CallerWhaleMenu.jsx";
import { PersonalMenu, PersonalPage } from "./Personal.jsx";
import { Opening } from "./Opening.jsx";
import { PageSkeleton } from "./Skeleton.jsx";
import { TeamSwitch } from "./TeamSwitch.jsx";
import { activeTeam, rememberTeam, rememberedTeam } from "./team-switch.ts";

// Pages load on demand, so the first screen only carries what it shows; the rest are fetched quietly once the app is idle.
const lazyPage = (load, name) => lazy(() => load().then(module => ({ default: module[name] })));
const loadDashboard = () => import("./Dashboard.jsx");
const loadLeads = () => import("./Leads.jsx");
const loadWork = () => import("./Work.jsx");
const loadData = () => import("./DataPages.jsx");
const loadManagement = () => import("./Management.jsx");
const loadTeam = () => import("./Team.jsx");
const Dashboard = lazyPage(loadDashboard, "Dashboard");
const LeadDetail = lazyPage(loadLeads, "LeadDetail");
const Leads = lazyPage(loadLeads, "Leads");
const NewLead = lazyPage(loadLeads, "NewLead");
const Calendar = lazyPage(loadWork, "Calendar");
const Calls = lazyPage(loadWork, "Calls");
const Deals = lazyPage(loadWork, "Deals");
const Handoffs = lazyPage(loadWork, "Handoffs");
const Inbox = lazyPage(loadWork, "Inbox");
const Mail = lazyPage(loadWork, "Mail");
const Tasks = lazyPage(loadWork, "Tasks");
const Lists = lazyPage(loadData, "Lists");
const SkipTracing = lazyPage(loadData, "SkipTracing");
const Reports = lazyPage(loadManagement, "Reports");
const Settings = lazyPage(loadManagement, "Settings");
const Sync = lazyPage(loadManagement, "Sync");
const Team = lazyPage(loadTeam, "Team");
const loadGate = () => import("./RemoteGate.jsx");
const RemoteGate = lazyPage(loadGate, "RemoteGate");
const Approvals = lazyPage(() => import("./SecondStep.jsx"), "Approvals");
const PhonePanel = lazyPage(() => import("./PhonePanel.jsx"), "PhonePanel");
const GoalPrompt = lazyPage(() => import("./Goals.jsx"), "GoalPrompt");
/** What a bell section holds beyond the lines it shows, so its lines add up to the number on the bell. */
const MoreNotices = ({ left, word, onOpen }) => (left > 0 ? <button type="button" className="notification-more" onClick={onOpen}>{counted(left, "more " + word)}</button> : null);
const preloadPages = () => [loadLeads, loadWork, loadData, loadManagement, loadTeam, loadDashboard].forEach(load => load());

// The product (the desktop app, or a build made with VITE_CALLERWHALE_REQUIRE_SIGN_IN=true) cannot be used without signing in
// to a Caller Whale server. Only the public demo build keeps the sample workspace. Developers can run the desktop app on the
// sample workspace with VITE_CALLERWHALE_SAMPLE=true (npm run desktop:sample).
const REQUIRE_SIGN_IN =
  import.meta.env?.VITE_CALLERWHALE_SAMPLE !== "true" &&
  (import.meta.env?.VITE_CALLERWHALE_REQUIRE_SIGN_IN === "true" || (typeof window !== "undefined" && "__TAURI_INTERNALS__" in window));

// Signing in and the first page are asked for at once, not when React first draws them.
if (REQUIRE_SIGN_IN) for (const load of [loadGate, loadDashboard]) load().catch(() => {});

// The page lives in the app, never in the address bar: a route in the URL from an old link is read once and removed.
const openedWithRoute = typeof window !== "undefined" && window.location.hash.length > 1 && !window.location.hash.startsWith("#/captions-window");
const readRoute = () => (openedWithRoute ? window.location.hash.slice(1).replace(/^\//, "") : "") || "dashboard";

export function App() {
  const [state, apply] = useReducer(remoteReducer, undefined, () => loadState(window.localStorage));
  // today() reads the workspace's zone; setting it while rendering keeps every screen on the same day.
  setWorkspaceTimeZone(state.settings?.timezone);
  // Headers mapped by hand before are used for every list (skiptrace-fields.js). Set during render so the first
  // render of a page already uses them.
  setLearnedHeaders(state.settings?.learnedHeaders);
  // The saved workspace is read from IndexedDB once; nothing is saved (or shown) before that, so it is never overwritten.
  const [restored, setRestored] = useState(false);
  useEffect(() => {
    let live = true;
    loadWorkspace().then(saved => {
      if (!live) return;
      if (saved) apply({ type: "HYDRATE", state: saved });
      setRestored(true);
    });
    return () => {
      live = false;
    };
  }, []);
  // "local": the sample workspace; "gate": signing in to a server; "remote": connected.
  const [connection, setConnection] = useState(() => (REQUIRE_SIGN_IN || apiBase() ? "gate" : "local"));
  const engine = useRef(null);
  const latest = useRef(state);
  latest.current = state;
  useEffect(() => {
    if (connection !== "remote") return;
    const refreshProfile = async () => {
      try {
        // They may have signed out, or somebody else in, on callerwhale.com: this page follows.
        await auth.shareSignIn().catch(() => {});
        if (!auth.signedIn()) return void signOutRef.current?.();
        const profile = await auth.me({ fresh: true });
        const shown = latest.current.remote?.user.id;
        if (profile.id === shown) apply({ type: "REMOTE_PROFILE", profile });
        else if (shown) window.location.reload();
      } catch {
        // Keep the profile already shown until auth can be reached again.
      }
    };
    const onVisible = () => { if (document.visibilityState === "visible") void refreshProfile(); };
    void refreshProfile();
    window.addEventListener("focus", refreshProfile);
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      window.removeEventListener("focus", refreshProfile);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [connection]);
  const [route, setRoute] = useState(readRoute);
  const routeRef = useRef(route);
  const [toast, setToast] = useState("");
  const [query, setQuery] = useState("");
  const [mobileNav, setMobileNav] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(() => {
    try {
      return window.localStorage.getItem("callerwhale.full-crm.sidebar-minimized") === "true";
    } catch {
      return false;
    }
  });
  const [notifications, setNotifications] = useState(false);
  const [importJobs, setImportJobs] = useState([]);
  const importSeen = useRef(null);
  const [reset, setReset] = useState(false);
  const [cacheError, setCacheError] = useState(false);
  // One switch for every note that only exists to explain the demo ("sample photo", "no number is dialled" and so on).
  const [demoNotes, setDemoNotesState] = useState(() => {
    try {
      return window.localStorage.getItem("callerwhale.full-crm.demo-notes") === "on";
    } catch {
      return false;
    }
  });
  const setDemoNotes = useCallback(next => {
    setDemoNotesState(next);
    try {
      window.localStorage.setItem("callerwhale.full-crm.demo-notes", next ? "on" : "off");
    } catch {
      /* Still applies for this session. */
    }
  }, []);
  useEffect(() => {
    document.documentElement.classList.toggle("demo-quiet", !demoNotes);
  }, [demoNotes]);
  const timer = useRef(null);
  const main = useRef(null);
  useEffect(() => {
    const page = main.current;
    if (!page) return undefined;
    const keepLeft = () => page.scrollLeft && (page.scrollLeft = 0);
    page.addEventListener("scroll", keepLeft, { passive: true });
    return () => page.removeEventListener("scroll", keepLeft);
  });
  const role = ROLES[state.role];
  const profile = personalProfile(state);
  const queue = state.queue.filter(item => item.actor === role.person);
  const refusedCount = queue.filter(item => item.status === "Conflict" || item.status === "Rejected").length;
  const current = route.split("?")[0];
  const parts = current.split("/");
  const page = parts[0] === "work" ? parts[1] : parts[0];
  const accessible = ["sync", "personal"].includes(page) || role.pages.includes(page);
  const leads = useMemo(() => visibleLeads(state), [state]);
  const tasks = useMemo(() => visibleTasks(state).filter(item => !item.done), [state]);
  // Due means due on the workspace's day, the same day the overview and the task list use.
  const dueBy = today();
  const replyNotices = useMemo(
    () => (profile.replyReminders && role.pages.includes("inbox") ? visibleThreads(state).filter(thread => thread.unread) : []),
    [state, profile.replyReminders, role],
  );
  const importActionNotices = connection === "remote" && role.pages.includes("lists") ? importJobs.filter(needsImportAction) : [];
  // A goal still to be set: not one of the personal reminders that can be paused, and gone only when a goal is saved.
  const goals = useGoals();
  const goalMissing = connection === "remote" && needsGoal(goals.data);
  const goalScope = connection === "remote" && state.remote?.organizationId && state.role !== "client" ? state.remote.organizationId + "." + state.remote.user.id : "";
  useEffect(() => { void startGoals(goalScope); }, [goalScope]);
  // What this person was told while away, by the notification service and the phone.
  const told = useNotices();
  const toldTo = connection === "remote" && state.remote?.organizationId ? state.remote.organizationId + "." + state.remote.user.id : "";
  useEffect(() => startNotices(toldTo), [toldTo]);
  useEffect(() => {
    if (!goalMissing) return;
    // Someone else may have set it meanwhile.
    const onVisible = () => { if (document.visibilityState === "visible") void loadGoals(); };
    document.addEventListener("visibilitychange", onVisible);
    return () => document.removeEventListener("visibilitychange", onVisible);
  }, [goalMissing]);
  const shownQuery = useHeld(query.trim());
  const searchPanel = usePresence(Boolean(query));
  const notePanel = usePresence(notifications);
  const bell = useRef(null);
  useEffect(() => {
    if (!notifications) return undefined;
    const escape = event => {
      if (event.key !== "Escape") return;
      setNotifications(false);
      bell.current?.focus();
    };
    document.addEventListener("keydown", escape);
    return () => document.removeEventListener("keydown", escape);
  }, [notifications]);
  const toastPanel = usePresence(Boolean(toast));
  const shownToast = useHeld(toast);
  const searchResults = useMemo(() => {
    if (!shownQuery) return [];
    const needle = shownQuery.toLowerCase();
    const has = (...parts) => parts.join(" ").toLowerCase().includes(needle);
    const people = leads
      .filter(lead => (state.role === "client" ? textFinds(shownQuery, [lead.name, lead.address, lead.city]) : textFinds(shownQuery, [lead.name, lead.address, lead.city, lead.email], lead.phone)))
      .slice(0, 5)
      .map(lead => ({ key: "lead-" + lead.id, group: "Leads", icon: "lead", title: lead.name, detail: lead.address, path: "work/leads/" + lead.id }));
    const found = [...people];
    if (role.pages.includes("deals") && capability(state, "finance")) {
      const ids = new Set(leads.map(lead => lead.id));
      state.deals
        .filter(deal => ids.has(deal.leadId))
        .forEach(deal => {
          const lead = leads.find(item => item.id === deal.leadId);
          if (has(lead.address, lead.name, deal.stage, "deal"))
            found.push({
              key: "deal-" + deal.id,
              group: "Deals",
              icon: "deal",
              title: lead.address,
              detail: deal.stage + " · " + money(deal.amount),
              path: "work/deals/" + deal.id,
            });
        });
    }
    if (role.pages.includes("tasks"))
      tasks
        .filter(task => has(task.title))
        .slice(0, 3)
        .forEach(task =>
          found.push({
            key: "task-" + task.id,
            group: "Tasks",
            icon: "task",
            title: task.title,
            detail: callbackLabel(task.date, task.time),
            path: "work/leads/" + task.leadId,
          }),
        );
    if (role.pages.includes("lists"))
      state.datasets
        .filter(set => has(set.name))
        .slice(0, 3)
        .forEach(set => found.push({ key: "list-" + set.id, group: "Lists", icon: "list", title: set.name, detail: set.status, path: "lists/" + set.id }));
    const pages = [
      ["dashboard", "Overview", "dashboard"],
      ["leads", "Leads", "work/leads"],
      ["calls", "Calls", "work/calls"],
      ["deals", "Deals", "work/deals"],
      ["handoffs", "Handoffs", "work/handoffs"],
      ["tasks", "Tasks", "work/tasks"],
      ["calendar", "Calendar", "work/calendar"],
      ["inbox", "Inbox", "work/inbox"],
      ["mail", "Mail", "work/mail"],
      ["lists", "Source lists", "lists"],
      ["skip", "Skip Tracing", "skip"],
      ["team", "Team", "team"],
      ["reports", "Reports", "reports"],
      ["settings", "Settings", "settings"],
    ];
    pages
      .filter(([id, label]) => role.pages.includes(id) && has(label))
      .slice(0, 3)
      .forEach(([id, label, path]) => found.push({ key: "page-" + id, group: "Go to", icon: "page", title: label, detail: "Open this page", path }));
    return found.slice(0, 10);
  }, [shownQuery, leads, tasks, state, role]);
  // notify("Saved") or notify("Lead archived", { undo: () => ... }): a reversible change offers Undo instead of asking first.
  const notify = useCallback((message, options = {}) => {
    setToast({ message, undo: options.undo || null, problem: options.problem || null });
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setToast(""), options.problem ? 12000 : options.undo ? 7000 : 4500);
  }, []);
  const refreshImports = useCallback(async () => {
    const jobs = await api.imports.list();
    setImportJobs(jobs);
    return jobs;
  }, []);
  useEffect(() => {
    if (connection !== "remote" || !state.remote?.organizationId) {
      importSeen.current = null;
      setImportJobs([]);
      return;
    }
    importSeen.current = null;
    let active = true;
    let timerId;
    const poll = async () => {
      try {
        const jobs = await api.imports.list();
        if (!active) return;
        const previous = importSeen.current;
        if (previous) for (const job of jobs) {
          const before = previous.get(job.id);
          const message = importStatusMessage(job);
          if (message && before !== job.status && !routeRef.current.includes(`/imports/${job.id}`)) notify(message);
        }
        importSeen.current = new Map(jobs.map(job => [job.id, job.status]));
        setImportJobs(jobs);
      } catch {
        // Keep the last known import status while the connection recovers.
      } finally {
        if (active) timerId = window.setTimeout(poll, 5000);
      }
    };
    void poll();
    return () => { active = false; window.clearTimeout(timerId); };
  }, [connection, state.remote?.organizationId, state.remote?.user?.id, notify]);
  // Every exported file says where it went (the desktop window saves to Downloads and shows it in the file manager).
  useEffect(() => {
    const saved = event => {
      const { path, error, browser } = event.detail || {};
      if (error) notify("The file could not be saved: " + error);
      else notify(browser ? "Download started: " + path : "Saved to " + path);
    };
    window.addEventListener("callerwhale-saved", saved);
    return () => window.removeEventListener("callerwhale-saved", saved);
  }, [notify]);
  const chat = useRef(null);
  const notifyRef = useRef(null);
  notifyRef.current = notify;
  const navigateRef = useRef(null);
  const leadTalk = useRef(null);
  const stopChat = () => {
    chat.current?.stop();
    chat.current = null;
    leadTalk.current?.stop();
    leadTalk.current = null;
  };
  // A new time zone in the settings: the records on this device are read again by its clock.
  const timezone = state.settings?.timezone;
  useEffect(() => engine.current?.emit(), [timezone]);
  // Connected: changes apply on screen at once and queue as operations for the server, which has the last word.
  const dispatch = useCallback(
    action => {
      const sync = engine.current;
      if (action.type === "REFRESH_COUNTS") return void sync?.refreshCounts().catch(() => undefined); // counts come from the server
      if (action.type === "OVERVIEW") return void sync?.loadOverview(action);
      if (action.type === "PAGE") return void sync?.loadPage(action.name, action.params);
      if (!sync) return apply(action);
      // Team chats and groups live in the messaging service: what is done to one goes there, and comes back as its new state.
      const talk = chat.current;
      if (talk && action.type === "CHAT_CREATE") return talk.create(action.kind, action.memberIds, action.title);
      if (talk && action.type === "CHAT_MEMBERS") return talk.setMembers(action.id, action.add, action.remove);
      if (talk?.has(action.id)) {
        if (action.type === "MESSAGE") {
          if (action.attach && action.attach.kind !== "poll") return void notify("Photos, files and GIFs are not available in chats yet.");
          return void talk.send(action.id, action.text || "", { replyTo: action.replyTo, poll: action.attach?.poll });
        }
        if (action.type === "REACT") return void talk.react(action.id, action.index, action.emoji);
        if (action.type === "VOTE") return void talk.vote(action.id, action.index, action.option);
        if (action.type === "ARCHIVE") return void talk.archive(action.id, Boolean(action.archived));
        if (action.type === "MARK_READ") return void (action.unread === true ? talk.markUnread(action.id) : talk.markRead(action.id));
      }
      // Texts and emails with leads live on their servers too. Sending one is asked of state.talk.client, which answers how it went.
      const lead = leadTalk.current;
      if (lead?.has(action.id)) {
        if (action.type === "ARCHIVE") return void lead.archive(action.id, Boolean(action.archived));
        if (action.type === "MARK_READ") return void (action.unread === true ? lead.markUnread(action.id) : lead.markRead(action.id));
        if (action.type === "EMAIL_DRAFT") return void lead.draft(action.id, action.draft);
      }
      if (action.type === "SYNC") return void sync.sync();
      if (action.type === "RELOAD_ALL") return void sync.reloadEverything().then(() => notify("Everything was loaded again."), error => notify(error.message));
      if (action.type === "REFRESH_LISTS") return void sync.refreshProjects().catch(error => notify("Lists could not be refreshed: " + error.message));
      if (action.type === "BROWSE_LEADS") return sync.browseLeads(action);
      if (action.type === "LEAD_DETAILS") return sync.leadDetails(action.id);
      if (action.type === "SEARCH_LEADS") return void sync.searchLeads(action.term).catch(() => {});
      if (action.type === "RESOLVE") return void sync.resolve(action.id, action.discard ? "discard" : "keep");
      if (["CONFLICT", "ROLE", "RESET"].includes(action.type)) return;
      if (action.type === "CONNECT") {
        sync.setOnline(action.online);
        return apply(action);
      }
      if (action.type === "CHECK") {
        // A real check's verdicts go to the server, one per lead, and the check shows as saved once they are queued (DAT-09).
        return void sendCheck(action, latest.current, operation => sync.enqueue(operation)).then(
          saved => saved && apply(action),
          error => notify("The check's verdicts could not be saved on this device: " + error.message),
        );
      }
      if (LOCAL_ONLY.has(action.type)) {
        if (action.type === "SET_TEAM" && latest.current.remote?.user.id) rememberTeam(latest.current.remote.user.id, latest.current.remote.organizationId, action.team || "");
        if (action.type === "PERSONAL" && latest.current.remote?.user.id) {
          const current = personalProfile(latest.current);
          savePersonalPreferences(latest.current.remote.user.id, { ...current, ...action.profile });
        }
        return apply(action);
      }
      const before = latest.current;
      const operation = operationFor(action, before, sync.store || {});
      if (!operation) return apply(action);
      if (operation.online && !before.online) {
        notify("This change needs a connection. Reconnect and try again.");
        return;
      }
      if (reducer(before, action) === before) return;
      sync.enqueue({ ...operation, action, label: labelFor(operation, before) });
      apply(action);
    },
    [notify],
  );
  useEffect(() => subscribeCallLog(call => apply({ type: "CALL_LOG", call })), []);
  const connect = useCallback(async ({ me, vault }) => {
    const role = applyIdentity(me);
    // On the web nothing is kept on the device, so the records are always taken again: they are asked for now, beside the lists and the
    // people, instead of after them.
    const firstPage = vault instanceof MemoryVault ? api.snapshot({ limit: SNAPSHOT_PAGE }) : null;
    firstPage?.catch(() => {}); // the engine asks again if this failed
    // The teams the person is in or leads, for the team switch (team-switch.ts); it opens on the last one they used here.
    const teamIds = [...new Set([...(me.team_ids || []), ...(me.managed_team_ids || [])])];
    const lastTeam = rememberedTeam(me.user.id, me.organization_id);
    const team = activeTeam({ teamFilter: lastTeam, remote: { teamIds } });
    const firstOverview = ["client", "admin"].includes(role) ? null : { team, answer: api.overview({ team }) };
    firstOverview?.answer.catch(() => {});
    // My account's picture goes to the CRM first, so the team list (and everyone else's screens) carry the same face.
    if (typeof me.user.avatar === "string") await api.setPicture(me.user.avatar).catch(() => {});
    const [everyone, teams, projects, targets] = await Promise.all([api.directory(), api.teams(), api.projects(), api.assignTargets().catch(() => ({ targets: [] }))]);
    const directory = distinctPeople(everyone);
    ROLES[role].person = knownAs(me.user.id, me.user.name);
    const selectedWorkspace = me.organizations.find(item => item.id === me.organization_id);
    const organization = selectedWorkspace?.name || "";
    // `people`: the workspace's members from the server, with how each signs in.
    const preferences = loadPersonalPreferences(me.user.id);
    setWorkspaceTimeZone(selectedWorkspace?.timezone); // before the records are read into it: their times are kept by the workspace's clock
    const teamList = (Array.isArray(teams) ? teams : []).map(team => ({ id: team.id, name: team.name }));
    apply({ type: "REMOTE_START", role, preferences, team: lastTeam, remote: { user: me.user, capabilities: me.capabilities, organization, organizationId: me.organization_id, organizations: me.organizations, roles: me.roles, people: directory, assignTargets: withKnownNames(targets?.targets || []), timezone: selectedWorkspace?.timezone || "UTC", missedCallDays: selectedWorkspace?.missed_call_days, managedTeamIds: me.managed_team_ids || [], teamIds, teams: teamList } });
    setSidebarCollapsed(preferences.sidebarCollapsed);
    if (!openedWithRoute) {
      const preferred = START_PAGES.find(page => page.id === preferences.startPage && ROLES[role].pages.includes(page.id));
      if (preferred) setRoute(preferred.path);
    }
    // The web keeps one agency in memory: changes the person could not send there before switching away come back with it.
    if (vault instanceof MemoryVault) for (const op of takeWork(me.organization_id)) await vault.enqueue(op);
    // The refresh never re-reads the records while the person types, has a dialog open or is on a call.
    const isBusy = () => screenBusy(document, Boolean(getCallSession().active || getCallSession().awaitingOutcome));
    let changes = 0;
    const told = new Set(); // changes the server did not take, already said
    const sync = new SyncEngine({
      vault,
      isBusy,
      firstPage,
      firstOverview,
      onChange: snapshot => {
        apply(syncAction(snapshot, ROLES[role].person));
        const refused = refusedNow(snapshot.ops, told);
        if (refused) notifyRef.current(refused, { problem: () => navigateRef.current("sync") });
        // A lead's email arrives with a change in the records.
        if (snapshot.overviewChanges !== changes) leadTalk.current?.recordsChanged();
        changes = snapshot.overviewChanges;
      },
    });
    engine.current = sync;
    try {
      await sync.start({ directory, teams, projects, organizationId: me.organization_id });
      setConnection("remote");
      // A call that was going on when the page was refreshed is put back on screen, with its lead.
      if (role !== "client") void calling.resume(async id => {
        const held = () => latest.current.leads.find(lead => lead.id === id);
        if (!held()) await sync.leadDetails(id);
        for (let left = 20; left > 0 && !held(); left -= 1) await new Promise(resolve => setTimeout(resolve, 50)); // until it is drawn
        return held();
      }).then(back => {
        if (!back || engine.current !== sync) return;
        const { lead, active } = getCallSession();
        if (!lead.adHoc) setRoute("work/calls/" + lead.id);
        notifyRef.current?.(active ? "You are still on your call with " + (lead.adHoc ? lead.phone : lead.name) : "Say how your last call went.");
      });
      stopChat(); // two connections started together leave one set of conversations, not two that take turns on the screen
      // Team chat is its own service and the CRM works without it: if it cannot be reached, the Inbox simply has no team chats.
      // A client's person has one conversation there, with the agency (D137), and no directory: only their own name is known here.
      if (messagingBase() && (role === "client" || me.capabilities.includes("message"))) {
        const talk = new Messaging({
          me: me.user.id,
          people: role === "client" ? [{ id: me.user.id, name: me.user.name }] : directory,
          agency: role === "client" ? organization || "the agency" : "",
          clients: role === "client" ? undefined : api.clients,
          onThreads: (threads, status) => apply({ type: "CHAT_THREADS", threads, status }),
          onError: message => notifyRef.current?.(message),
          onNotice: () => void loadNotices(),
        });
        chat.current = talk;
        void talk.start().catch(() => {});
      }
      if (role !== "client" && me.capabilities.includes("message")) {
        const talk = new LeadTalk({
          me: me.user.id,
          people: directory,
          leadOf: id => sync.store?.leads?.[id],
          onRecords: records => sync.hold(records),
          onChange: (threads, status) => apply({ type: "LEAD_THREADS", threads, status, client: talk }),
        });
        leadTalk.current = talk;
        void talk.start().catch(() => {});
      }
    } catch (error) {
      sync.stop();
      engine.current = null;
      apply({ type: "REMOTE_END" });
      throw error;
    }
  }, []);
  const signOutRef = useRef(null);
  const signOut = useCallback(async () => {
    // Their working time stops with them. A client has none.
    const off = latest.current.remote && latest.current.role !== "client" ? goOff() : null;
    stopPhone();
    stopChat();
    clearDrafts();
    engine.current?.stop();
    engine.current = null;
    Vault.clearSession();
    await off;
    // Signing out ends the session at the auth service; the organization is chosen again at the next sign-in.
    await auth.signOut().catch(() => {});
    setOrganization("");
    apply({ type: "REMOTE_END" });
    setConnection("gate");
  }, []);
  const switchWorkspace = useCallback(async id => {
    const current = latest.current.remote;
    if (!current || !current.organizations?.some(item => item.id === id) || current.organizationId === id) return;
    const sync = engine.current;
    if (sync) {
      await sync.sync();
      if (sync.status !== "synced" || sync.ops.length) {
        // On the web nothing is kept on the device: the agency's records leave memory, its unsent changes wait in this tab.
        if (!(sync.vault instanceof MemoryVault)) {
          notify(sync.error || "Sync or resolve the pending changes before switching workspaces.");
          return;
        }
        holdWork(current.organizationId, sync.ops);
        const waiting = sync.ops.length;
        notify(`${waiting === 1 ? "1 change waits" : `${waiting} changes wait`} in ${current.organization || "the other agency"} until you go back to it.`);
      }
    }
    sync?.stop();
    stopChat();
    engine.current = null;
    saveWorkspaceChoice(current.user.id, id);
    setOrganization(id);
    apply({ type: "REMOTE_END" });
    setConnection("gate");
  }, [notify]);
  const useSample = useCallback(() => {
    stopChat();
    engine.current?.stop();
    engine.current = null;
    setApiBase("");
    apply({ type: "REMOTE_END" });
    setConnection("local");
  }, []);
  signOutRef.current = signOut;
  const signedInAs = state.remote?.user.id || "";
  const workspace = state.remote?.organizationId || "";
  useEffect(() => captionsFor(signedInAs), [signedInAs]);
  useEffect(() => {
    if (state.remoteStatus === "signed-out") signOut();
  }, [state.remoteStatus, signOut]);
  // Losing access to the open agency (removed or suspended) clears it from memory at once and goes back to the person's other
  // agencies, or the "not invited" screen when there are none.
  useEffect(() => {
    if (state.remoteStatus !== "removed") return;
    const current = latest.current.remote;
    const message = latest.current.remoteError || "You no longer have access to this agency.";
    stopChat();
    engine.current?.stop();
    engine.current = null;
    if (current?.organizationId) dropWork(current.organizationId);
    setOrganization("");
    apply({ type: "REMOTE_END" });
    setConnection("gate");
    notify(message);
  }, [state.remoteStatus, notify]);
  // Nothing is saved in the browser (D194): closing the tab with changes not yet sent loses them, and closing or refreshing it on a call
  // cuts the lead off for a moment or for good, so the browser asks first (D287).
  useEffect(() => {
    if (!state.remote) return;
    const unsent = state.queue.filter(item => item.status === "Pending").length + heldCount();
    const warn = event => {
      const call = getCallSession();
      if (!unsent && !call.active && !call.awaitingOutcome && !phoneState().call && !phoneState().wrapUp) return;
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [state.remote, state.queue]);
  const navigate = navigateRef.current = useCallback(path => {
    const apply = () => {
      setRoute(path.replace(/^\//, ""));
      setQuery("");
      setMobileNav(false);
    };
    // Opening a lead: its name in the list glides into the page title (a shared-element transition). Everything else just switches.
    const shared = document.querySelector("[data-shared]");
    if (shared && document.startViewTransition && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
      shared.style.viewTransitionName = shared.dataset.shared;
      document.startViewTransition(() => flushSync(apply)).finished.finally(() => { shared.style.viewTransitionName = ""; delete shared.dataset.shared; });
    } else {
      shared?.removeAttribute("data-shared");
      apply();
    }
  }, []);
  useEffect(() => {
    routeRef.current = route;
    setNotifications(false);
    main.current?.scrollTo({ top: 0 });
  }, [route]);
  useEffect(() => {
    // Take any route an old link left in the address bar out of it.
    if (window.location.hash && !window.location.hash.startsWith("#/captions-window")) window.history.replaceState(window.history.state, "", window.location.pathname + window.location.search);
  }, []);
  // Every page opened is a step in the browser's history, so Back and Forward move between the CRM's pages instead of leaving it. The page
  // is kept in the step itself and never in the address, which stays bare. A step taken in another workspace opens the Overview: its
  // records are not here.
  const inside = connection !== "gate";
  const stepped = useRef(false);
  useEffect(() => {
    if (!inside) return;
    const step = window.history.state?.crmPage;
    if (stepped.current && step?.route === route && step.workspace === workspace) return;
    const next = [{ crmPage: { route, workspace } }, ""];
    if (stepped.current && step?.workspace === workspace) window.history.pushState(...next);
    else window.history.replaceState(...next); // the page it opens on takes the place of the step it was opened with
    stepped.current = true;
  }, [inside, route, workspace]);
  useEffect(() => {
    const onStep = event => {
      const step = event.state?.crmPage;
      if (!step || !inside) return;
      setRoute(step.workspace === workspace ? step.route : "dashboard");
      setQuery("");
      setMobileNav(false);
    };
    window.addEventListener("popstate", onStep);
    return () => window.removeEventListener("popstate", onStep);
  }, [inside, workspace]);
  useEffect(() => {
    // Server records are kept only in the encrypted offline copy, never in plain browser storage.
    if (state.remote || !restored) return;
    const save = () => saveWorkspace(state).then(saved => setCacheError(!saved));
    // Serialising the whole workspace is the heaviest thing a click does, so wait for a quiet moment and flush on the way out.
    const timer = setTimeout(save, 350);
    window.addEventListener("pagehide", save);
    return () => {
      clearTimeout(timer);
      window.removeEventListener("pagehide", save);
    };
  }, [state, restored]);
  useEffect(() => {
    // Not while signing in: reading every page's code then held up the requests that open the workspace.
    if (connection === "gate" || state.remoteLoading) return;
    const idle = window.requestIdleCallback || (callback => setTimeout(callback, 1200));
    const handle = idle(preloadPages);
    return () => (window.cancelIdleCallback || clearTimeout)(handle);
  }, [connection, state.remoteLoading]);
  useEffect(() => () => clearTimeout(timer.current), []);
  const setSidebarPreference = useCallback(next => {
    setSidebarCollapsed(next);
    if (state.remote) dispatch({ type: "PERSONAL", profile: { sidebarCollapsed: next } });
    else {
      dispatch({ type: "PERSONAL", profile: { sidebarCollapsed: next } });
      try { window.localStorage.setItem("callerwhale.full-crm.sidebar-minimized", String(next)); } catch { /* Applies for this session. */ }
    }
  }, [dispatch, state.remote]);
  function toggleSidebar() { setSidebarPreference(!sidebarCollapsed); }
  // The menu's and the bell's open tasks and waiting handoffs, counted by the server: this device may hold only some of them.
  const { answer: menu } = usePage("menu", role.pages.includes("tasks") || role.pages.includes("handoffs") ? { team_id: activeTeam(state) } : null, { state, dispatch });
  const waitingHandoffs = useMemo(() => {
    const leadIds = new Set(leads.map(lead => lead.id));
    return state.handoffs.filter(item => item.status === "Requested" && leadIds.has(item.leadId));
  }, [state.handoffs, leads]);
  const dueTasks = useMemo(() => tasks.filter(task => task.date && task.date <= dueBy), [tasks, dueBy]);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- what was open here when that answer came
  const before = useMemo(() => ({ tasks, due: dueTasks, handoffs: waitingHandoffs }), [menu]);
  const openTasks = menu ? countSince(menu.tasks, before.tasks, tasks) : tasks.length;
  const openDue = menu ? countSince(menu.tasks_due, before.due, dueTasks) : dueTasks.length;
  const openHandoffs = menu ? countSince(menu.handoffs, before.handoffs, waitingHandoffs) : waitingHandoffs.length;
  const taskNotices = !profile.taskReminders || !role.pages.includes("tasks") ? [] : profile.taskNoticeScope === "due" ? dueTasks : tasks;
  const taskNoticeCount = !profile.taskReminders || !role.pages.includes("tasks") ? 0 : profile.taskNoticeScope === "due" ? openDue : openTasks;
  const handoffNotices = profile.handoffReminders && role.pages.includes("handoffs") ? waitingHandoffs : [];
  const handoffNoticeCount = profile.handoffReminders && role.pages.includes("handoffs") ? openHandoffs : 0;
  const noticeCount = told.unread + (goalMissing ? 1 : 0) + taskNoticeCount + replyNotices.length + handoffNoticeCount + importActionNotices.length;
  const counts = useMemo(() => {
    const own = navCounts(state, role);
    return { ...own, ...("tasks" in own && { tasks: openTasks }), ...("handoffs" in own && { handoffs: openHandoffs }) };
  }, [state, role, openTasks, openHandoffs]);
  // The most used sections, also in the top bar. The sidebar keeps the full list.
  const topSections = [
    { id: "dashboard", label: "Overview", path: "dashboard" },
    { id: "leads", label: state.role === "client" ? "Properties" : "Leads", path: "work/leads" },
    { id: "calls", label: "Calls", path: "work/calls" },
    { id: "deals", label: "Deals", path: "work/deals" },
    { id: "tasks", label: "Tasks", path: "work/tasks" },
    { id: "inbox", label: "Inbox", path: "work/inbox" },
  ]
    .filter(item => item.id === "dashboard" || role.pages.includes(item.id))
    .slice(0, 5);
  const showGate = useCallback(() => setConnection("gate"), []);
  // Memoised so typing in search, opening a panel or a toast does not re-render every page.
  const context = useMemo(
    () => ({ state, dispatch, counts, navigate, notify, route, connection, importJobs, refreshImports, connect: showGate, signOut, switchWorkspace, sidebarCollapsed, setSidebarPreference }),
    [state, dispatch, counts, navigate, notify, route, connection, importJobs, refreshImports, showGate, signOut, switchWorkspace, sidebarCollapsed, setSidebarPreference],
  );
  // Until the first records of a signed-in workspace have arrived, a page that shows them is its grey skeleton, not a page of zeros.
  // The Overview has its own answer from the server, and shows as soon as that is here.
  const waitingForRecords = Boolean(state.remote && state.remoteLoading) && !(page === "dashboard" && state.overview) && !["settings", "personal", "sync"].includes(current.split("/")[0] === "work" ? current.split("/")[1] : current.split("/")[0]);
  // The bar at the bottom (workspace name, "saved", "connected") is for the desktop app, where there is no browser to tell the person. In the
  // web CRM, signed in, it only appears when there is something to know: offline, changes waiting, or a sync problem.
  const inDesktop = typeof window !== "undefined" && "__TAURI_INTERNALS__" in window;
  const needsAttention = !state.online || queue.length > 0 || state.remoteStatus === "offline" || state.remoteStatus === "error";
  const showFooter = !state.remote || inDesktop || needsAttention;
  const pageElement = useMemo(() => {
    if (!accessible)
      return (
        <Empty title="This page is outside your role" action={<Button onClick={() => navigate("dashboard")}>Return to your workspace</Button>}>
          Your role determines the records and actions you can access in this preview.
        </Empty>
      );
    const parts = current.split("/");
    const section = parts[0] === "work" ? parts[1] : parts[0];
    const last = parts[2];
    switch (section) {
      case "dashboard":
        return <Dashboard />;
      case "leads":
        return last === "new" ? <NewLead /> : last ? <LeadDetail key={last} id={last} /> : <Leads />;
      case "calls":
        return <Calls target={last} />;
      case "deals":
        return <Deals id={last} />;
      case "handoffs":
        return <Handoffs />;
      case "tasks":
        return <Tasks create={last === "new"} />;
      case "calendar":
        return <Calendar />;
      case "inbox":
        return <Inbox />;
      case "mail":
        return <Mail />;
      case "lists":
        return <Lists id={parts[1]} importId={parts[2] === "imports" ? parts[3] : null} />;
      case "skip":
        return <SkipTracing />;
      case "reports":
        return <Reports />;
      case "settings":
        return <Settings section={parts[1]} />;
      case "team":
        return <Team section={parts[1]} />;
      case "sync":
        return <Sync />;
      case "personal":
        return <PersonalPage section={parts[1]} />;
      default:
        return <Empty title="Choose a workspace page" action={<Button onClick={() => navigate("dashboard")}>Open overview</Button>} />;
    }
  }, [accessible, current, navigate]);
  async function beforeUpdate() {
    const call = getCallSession();
    if (call.active || call.awaitingOutcome) throw new Error("Finish the call and save its outcome before installing the update.");
    const sync = engine.current;
    if (sync && (sync.running || sync.ops.length)) throw new Error("Sync pending changes before installing the update.");
    if (!latest.current.remote && !(await saveWorkspace(latest.current))) throw new Error("Your workspace could not be saved. Try again before installing the update.");
  }
  // A moment while the saved workspace is read, so the sample data never flashes in its place.
  if (connection === "local" && !restored) return <Opening />;
  if (connection === "gate")
    return (
      <div className="gate-window">
        {/* The desktop window has no system title bar, so the sign-in screen keeps the app's own controls. */}
        <WindowStrip title="Caller Whale" />
        <Suspense fallback={<Opening />}>
          <RemoteGate onReady={connect} onLeave={REQUIRE_SIGN_IN ? undefined : useSample} />
        </Suspense>
      </div>
    );
  return (
    <CrmContext.Provider value={context}>
      {/* Option B: the other side's voice on a real call plays here (realCall.ts). */}
      <audio id="callerwhale-remote-audio" autoPlay hidden />
      <div className={"crm-window" + (profile.reduceMotion ? " reduce-motion" : "")}>
        {state.remote && (
          <Suspense fallback={null}>
            {state.remote.user?.mfa_passed && <Approvals auth={auth} />}
          </Suspense>
        )}
        <a className="skip-link" href="#main-content" onClick={event => (event.preventDefault(), main.current?.focus())}>
          Skip to content
        </a>
        <WindowStrip title="Caller Whale" beforeUpdate={beforeUpdate} />
        <header className="app-header" {...windowDrag}>
          <div className="brand">
            <button className="mobile-menu round-button" aria-label="Toggle navigation" onClick={() => setMobileNav(!mobileNav)}>
              <List size={22} />
            </button>
            <CallerWhaleMenu
              collapsed={sidebarCollapsed}
              onToggleSidebar={toggleSidebar}
              onReset={() => setReset(true)}
              onOpen={() => setNotifications(false)}
              demoNotes={demoNotes}
              onDemoNotes={setDemoNotes}
            />
            <strong>Caller Whale</strong>
            <div className="header-workspace" title={state.settings.workspace}>
              <HouseLine size={18} weight="light" />
              <div>
                <strong>{state.settings.workspace}</strong>
                <small>{state.role === "client" ? "Partner workspace" : state.role === "solo" ? "Personal workspace" : "Acquisitions workspace"}</small>
              </div>
            </div>
            <TeamSwitch />
          </div>
          <nav className="top-nav" aria-label="Main sections">
            {topSections.map(item => (
              <button key={item.id} type="button" aria-current={page === item.id ? "page" : undefined} onClick={() => navigate(item.path)}>
                {item.label}
                <CountBadge count={counts[item.id] || 0} label={item.label.toLowerCase() + " needing attention"} />
              </button>
            ))}
          </nav>
          <div className="header-tools">
            <div className="header-search">
              <div className="global-search">
                <Search value={query} onChange={setQuery} placeholder="Find a person or property" label="Search workspace" />
                {searchPanel.mounted && (
                  <div className={"search-results" + (searchPanel.leaving ? " leaving" : "")}>
                    <small>{role.scope}</small>
                    {searchResults.map((result, index) => (
                      <Fragment key={result.key}>
                        {(index === 0 || searchResults[index - 1].group !== result.group) && <small className="search-group">{result.group}</small>}
                        <button onClick={() => navigate(result.path)}>
                          <MagnifyingGlass size={16} />
                          <div>
                            <strong>{result.title}</strong>
                            <span>{result.detail}</span>
                          </div>
                        </button>
                      </Fragment>
                    ))}
                    {!searchResults.length && <p>No records match in your view.</p>}
                  </div>
                )}
              </div>
            </div>
            <div className="notification-anchor">
              <button className="round-button" ref={bell} aria-label="Notifications" aria-expanded={notifications} onClick={() => setNotifications(!notifications)}>
                <Bell size={21} />
                <CountBadge count={noticeCount} className="on-bell" />
              </button>
              {notePanel.mounted && (
                <div className={"notification-panel" + (notePanel.leaving ? " leaving" : "")}>
                  <header>
                    <strong>Your notifications</strong>
                    {told.unread > 0 && <button type="button" className="text-link" onClick={() => void readAllNotices()}>Mark all as read</button>}
                    <button aria-label="Close notifications" onClick={() => setNotifications(false)}>
                      <X size={16} />
                    </button>
                  </header>
                  {goalMissing && (
                    <button onClick={() => { setNotifications(false); openGoals(); }}>
                      <Target size={19} />
                      <div><strong>{state.role === "solo" ? "Set your goal" : "Set your team's goal"}</strong><small>This stays here until a goal is set</small></div>
                    </button>
                  )}
                  {told.list.slice(0, 5).map(notice => {
                    const lead = notice.leadID && leads.find(item => item.id === notice.leadID)?.name;
                    return (
                      <button key={notice.id} onClick={() => { void readNotice(notice); if (notice.link) { navigate(notice.link); setNotifications(false); } }}>
                        <Bell size={19} />
                        <div><strong>{notice.text}</strong><small>{[lead, shownAt(notice.at, { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" }, "en-US")].filter(Boolean).join(" · ")}</small></div>
                      </button>
                    );
                  })}
                  {told.unread > 5 && <small className="muted">{told.unread - 5} more: these come up as you read the ones above.</small>}
                  {[...taskNotices].sort(byDue).slice(0, 4).map(task => (
                    <button
                      key={task.id}
                      onClick={() => {
                        navigate(task.leadId ? "work/leads/" + task.leadId : "work/tasks");
                        setNotifications(false);
                      }}
                    >
                      <ClockLabel />
                      <div>
                        <strong>{task.title}</strong>
                        <small>
                          {callbackLabel(task.date, task.time) || dayLabel(task.date)}
                        </small>
                      </div>
                    </button>
                  ))}
                  <MoreNotices left={taskNoticeCount - Math.min(4, taskNotices.length)} word="open task" onOpen={() => { navigate("work/tasks"); setNotifications(false); }} />
                  {replyNotices.slice(0, 2).map(thread => (
                    <button
                      key={thread.id}
                      onClick={() => {
                        navigate(conversationPath(thread));
                        setNotifications(false);
                      }}
                    >
                      <ChatCircle size={19} />
                      <div>
                        <strong>Unread {thread.channel.toLowerCase()} conversation</strong>
                        <small>{thread.preview}</small>
                      </div>
                    </button>
                  ))}
                  <MoreNotices left={replyNotices.length - 2} word="unread conversation" onOpen={() => { navigate("work/inbox"); setNotifications(false); }} />
                  {handoffNotices.slice(0, 2).map(handoff => (
                    <button key={handoff.id} onClick={() => { navigate("work/handoffs"); setNotifications(false); }}>
                      <CheckCircle size={19} />
                      <div><strong>Handoff waiting</strong><small>{handoff.from} · {handoff.note || "Review this handoff"}</small></div>
                    </button>
                  ))}
                  <MoreNotices left={handoffNoticeCount - Math.min(2, handoffNotices.length)} word="waiting handoff" onOpen={() => { navigate("work/handoffs"); setNotifications(false); }} />
                  {importActionNotices.slice(0, 4).map(job => (
                    <button key={job.id} onClick={() => { navigate(importPath(job)); setNotifications(false); }}>
                      <List size={19} />
                      <div><strong>{job.name}</strong><small>{importStatusMessage(job)}</small></div>
                    </button>
                  ))}
                  <MoreNotices left={importActionNotices.length - 4} word="list" onOpen={() => { navigate("lists"); setNotifications(false); }} />
                  {!noticeCount && (
                    <p>{!profile.taskReminders && !profile.replyReminders && !profile.handoffReminders ? "Your personal notifications are paused." : "You're all caught up."}</p>
                  )}
                </div>
              )}
            </div>
            <PersonalMenu onOpen={() => setNotifications(false)} />
          </div>
        </header>
        <div className={"workspace-body " + (sidebarCollapsed ? "sidebar-minimized" : "")}>
          <Sidebar collapsed={sidebarCollapsed} onToggle={toggleSidebar} mobileOpen={mobileNav} page={page} />
          {mobileNav && <button className="nav-backdrop" aria-label="Close navigation" onClick={() => setMobileNav(false)} />}
          <main className="main-content" ref={main} id="main-content" tabIndex={-1}>
            {state.remoteError && state.remoteStatus === "error" && (
              <p className="notice" role="alert">
                {state.remoteError}
              </p>
            )}
            {cacheError && (
              <p className="notice" role="alert">
                Browser storage is full or unavailable. Current edits work in this session but cannot survive a refresh.
              </p>
            )}
            {!state.online && (
              <div className="offline-banner">
                <WifiSlash size={18} />
                <span>{state.remote ? "You're offline. You can keep working: your changes are sent when you reconnect." : "You're viewing cached records. CRM edits will queue; local Skip Tracing stays available."}</span>
              </div>
            )}
            <PageTransition key={(current === "lists" || current.startsWith("lists/")) ? "lists:" + state.role : current + ":" + state.role}>
              <ErrorBoundary>
                <Suspense fallback={<PageSkeleton route={current} />}>{waitingForRecords ? <PageSkeleton route={current} /> : pageElement}</Suspense>
              </ErrorBoundary>
            </PageTransition>
          </main>
        </div>
        {state.remote && state.role !== "client" && (
          <Suspense fallback={null}>
            <ErrorBoundary quiet><PhonePanel /></ErrorBoundary>
            <ErrorBoundary quiet><StatusWatch /></ErrorBoundary>
            <ErrorBoundary quiet>{goals.editing && <GoalPrompt solo={state.role === "solo"} notify={notify} />}</ErrorBoundary>
          </Suspense>
        )}
        {showFooter && (
        <footer className="app-footer">
          <span>{state.settings.workspace}</span>
          <span className="footer-status">
            <span className={"status-dot " + (!state.online || refusedCount ? "amber" : "")} />
            {state.online
              ? refusedCount
                ? <button type="button" className="text-link" onClick={() => navigate("sync")}>{refusedCount === 1 ? "1 change was not saved" : refusedCount + " changes were not saved"}</button>
              : queue.length
                ? queue.length + (queue.length === 1 ? " change being saved" : " changes being saved")
                : state.remote
                  ? "All changes saved to the server"
                  : "All changes saved locally"
              : "Offline · " + queue.length + (queue.length === 1 ? " change waiting" : " changes waiting")}
          </span>
          <span>
            {state.remote ? (
              state.remoteStatus === "syncing" ? (
                "Syncing with the server"
              ) : state.remoteStatus === "offline" ? (
                "Server unreachable"
              ) : state.remoteStatus === "error" ? (
                "Sync problem"
              ) : (
                "Connected to the server"
              )
            ) : (
              <>
                Sample workspace<span className="demo-note"> · no live outreach</span>
              </>
            )}
          </span>
        </footer>
        )}
        <ErrorBoundary quiet><PhoneDialer /></ErrorBoundary>
        <ErrorBoundary quiet><LiveCaptions /></ErrorBoundary>
        {toastPanel.mounted && (
          <div className={"toast" + (toastPanel.leaving ? " leaving" : "")} role="status">
            {shownToast?.problem ? <WarningCircle size={20} /> : <CheckCircle size={20} />}
            <span>{shownToast?.message ?? shownToast}</span>
            {shownToast?.problem && (
              <button
                type="button"
                className="toast-undo"
                onClick={() => {
                  shownToast.problem();
                  setToast("");
                }}
              >
                Open Sync
              </button>
            )}
            {shownToast?.undo && (
              <button
                type="button"
                className="toast-undo"
                onClick={() => {
                  shownToast.undo();
                  setToast("");
                }}
              >
                Undo
              </button>
            )}
            <button aria-label="Dismiss notification" onClick={() => setToast("")}>
              <X size={16} />
            </button>
          </div>
        )}
        {reset && (
          <Modal title="Start fresh with the sample workspace?" onClose={() => setReset(false)}>
            <p className="body-copy">
              This clears this prototype's saved edits, imported preview rows, drafts, and pending changes. The main Caller Whale application is not affected.
            </p>
            <div className="row">
              <Button onClick={() => setReset(false)}>Keep my preview</Button>
              <Button
                variant="primary"
                onClick={() => {
                  dispatch({ type: "RESET" });
                  setReset(false);
                  navigate("dashboard");
                  notify("Sample workspace restored");
                }}
              >
                Reset sample workspace
              </Button>
            </div>
          </Modal>
        )}
      </div>
    </CrmContext.Provider>
  );
}
function ClockLabel() {
  return <CalendarBlank size={19} />;
}
