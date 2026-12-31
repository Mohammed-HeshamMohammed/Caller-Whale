// Connected mode for the prototype: state built from the server's records with the person's pending changes replayed
// on top, and the actions that become API operations.

import { reducer, visibleLeads } from "../model.ts";
import { seedState } from "../data.ts";
import { checkOperations, collectionsFromStore, labelFor } from "./translate.ts";
import { mergeAuthProfile } from "./profile.ts";

/** The prototype reducer, plus the actions that bring server state in. */
export function remoteReducer(state, action) {
  switch (action.type) {
    case "REMOTE_START":
      return {
        ...state,
        role: action.role,
        remote: action.remote,
        teamFilter: action.team || "",
        personal: { ...state.personal, [action.remote.user.id]: action.preferences || {} },
        online: true,
        settings: { ...state.settings, workspace: action.remote.organization || state.settings.workspace, timezone: action.remote.timezone || state.settings.timezone, missedCallDays: action.remote.missedCallDays },
        remoteLoading: true,
        overview: null,
        overviewChanges: 0,
        pages: {},
        chat: [],
        chatStatus: "",
        talk: null,
        leads: [],
        tasks: [],
        deals: [],
        handoffs: [],
        threads: [],
        callLog: [],
        activities: [],
        datasets: [],
        queue: [],
        conflicts: [],
      };
    case "REMOTE_SYNC": {
      if (!state.remote) return state;
      // Server state first, then what this person changed and the server has not confirmed yet.
      let next = { ...state, ...action.collections, online: action.online, remoteLoading: action.loading, remoteProgress: action.progress || null, remoteBehind: Boolean(action.behind), remoteCheckedAt: action.checkedAt || 0, overview: action.overview || null, overviewChanges: action.overviewChanges || 0, pages: action.pages || {} };
      for (const pending of action.pending) next = reducer(next, pending);
      return { ...next, queue: action.queue, remoteStatus: action.status, remoteError: action.error };
    }
    case "SET_TEAM":
      // The team switch (team-switch.ts): which of the person's teams the screens show, "" for all of them. Kept on the device only.
      return state.remote ? { ...state, teamFilter: action.team || "" } : state;
    case "CHAT_THREADS":
      // Team chats and groups from the messaging service (remote/messaging.ts); kept apart from the synced records, which each sync replaces.
      return state.remote ? { ...state, chat: action.threads, chatStatus: action.status, chatOn: state.chatOn || action.status === "ready" } : state;
    case "LEAD_THREADS":
      // Texts and emails with leads (remote/leadtalk.ts), kept apart from the synced records in the same way. `client` is what sends them.
      return state.remote ? { ...state, talk: { threads: action.threads, status: action.status, client: action.client } } : state;
    case "REMOTE_WORKSPACE": {
      // What the owner or an admin just saved in Settings: the header, the clock and the next tries follow at once.
      if (!state.remote) return state;
      const { workspace = state.settings.workspace, timezone = state.settings.timezone, missedCallDays = state.settings.missedCallDays } = action.settings;
      const organizations = (state.remote.organizations || []).map(item => (item.id === state.remote.organizationId ? { ...item, name: workspace, timezone, missed_call_days: missedCallDays } : item));
      return { ...state, settings: { ...state.settings, workspace, timezone, missedCallDays }, remote: { ...state.remote, organization: workspace, timezone, missedCallDays, organizations } };
    }
    case "REMOTE_PROFILE":
      return state.remote ? { ...state, remote: { ...state.remote, user: mergeAuthProfile(state.remote.user, action.profile) } } : state;
    case "REMOTE_END":
      return seedState();
    default:
      return reducer(state, action);
  }
}

/** The changes the server did not take that the person has not been told about yet, and in what words. `told` holds the ids they were. */
export function refusedNow(ops, told) {
  const refused = ops.filter(op => op.status === "Conflict" || op.status === "Rejected");
  const fresh = refused.filter(op => !told.has(op.id));
  told.clear();
  for (const op of refused) told.add(op.id);
  if (!fresh.length) return "";
  if (fresh.length > 1) return `${fresh.length} changes were not saved.`;
  const [op] = fresh;
  return `Not saved: ${op.label || op.kind}. ${op.status === "Conflict" ? "Someone changed it first" : String(op.message || "The server did not take it").replace(/[.]+$/, "")}.`;
}

/** The REMOTE_SYNC action for an engine snapshot. */
export function syncAction(snapshot, person) {
  // Before the records have arrived, the few the Overview came with are enough to show it.
  const store = snapshot.store || snapshot.preview;
  const collections = store
    ? { ...collectionsFromStore(store), threads: [] }
    : { leads: [], tasks: [], deals: [], handoffs: [] };
  return {
    type: "REMOTE_SYNC",
    collections,
    pending: snapshot.ops.filter(op => op.status === "Pending" && op.action).map(op => op.action),
    queue: snapshot.ops.map(op => ({
      id: op.id,
      // A change to a deal, a task or a handoff names that: its lead is on the record, and waits with it.
      leadId: op.payload.lead_id || ["deals", "tasks", "handoffs"].map(kind => store?.[kind]?.[op.payload.id]?.lead_id).find(Boolean) || op.payload.id || null,
      label: op.label || op.kind,
      kind: op.kind,
      actor: person,
      role: "",
      status: op.status,
      serverValue: op.message || "",
      text: op.payload.body || "", // a note's words, which would be lost if it is not taken
      fields: op.fields,
      at: op.claimed_at,
    })),
    online: snapshot.online,
    progress: snapshot.progress || null,
    behind: Boolean(snapshot.behind),
    checkedAt: snapshot.checkedAt || 0,
    overview: snapshot.overview || null,
    overviewChanges: snapshot.overviewChanges || 0,
    pages: snapshot.pages || {},
    loading: !snapshot.store && snapshot.status !== "error" && snapshot.status !== "offline",
    status: snapshot.status,
    error: snapshot.error,
  };
}

/** Actions that only change this device's view and never reach the server. (CHECK is sent per lead: App.jsx, checkOperations.) */
export const LOCAL_ONLY = new Set([
  "SET_TEAM",
  "REMOTE_WORKSPACE",
  "LOCATE",
  "PERSONAL",
  "MARK_READ",
  "SOURCE_MAPPING",
  "IMPORT",
  "SETTINGS",
  "INTEGRATION",
  "PERMISSION",
  "REPORT_SCHEDULE",
  "RULE",
  "NEW_THREAD",
]);

/**
 * Saves a check (CHECK) in a session backed by the CRM server (DAT-09): only when this person may save it (the reducer accepts it),
 * each changed verdict is queued for the server, and only once they are all queued is the check shown as saved. Answers whether it
 * was saved; a check that could not be queued is not applied, so nothing is shown as saved that would be lost.
 */
export async function sendCheck(action, before, enqueue) {
  if (reducer(before, action) === before) return false;
  const visible = new Set(visibleLeads(before).map(item => item.id));
  for (const operation of checkOperations(action, before, visible)) await enqueue({ ...operation, label: labelFor(operation, before) });
  return true;
}
