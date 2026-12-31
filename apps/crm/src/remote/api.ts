// The Caller Whale API over fetch. Signing in is the auth service's job (./auth-client.js): every request here carries its
// access token, and the organization the person is working in. No cookies: the token is the session.

import { withKnownNames } from "./names.ts";
import type { MayWrite } from "./dialer.ts";
import type { Client, ClientSummary, Shares } from "../clients.ts";
import { createAuth } from "@callerwhale/auth-client";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";
import { leadFileType } from "../fileCheck.ts";
import { inDesktopApp } from "../popout.ts";

export class ApiError extends Error {
  status: number;
  code: string;
  constructor(status, code, message) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

const remembered = key => {
  try {
    return window.localStorage.getItem(key) || "";
  } catch {
    return "";
  }
};
const remember = (key, value) => {
  try {
    if (value) window.localStorage.setItem(key, value);
    else window.localStorage.removeItem(key);
  } catch {
    /* Not remembered on this device. */
  }
};

export function apiBase() {
  return (remembered("callerwhale.api.url") || import.meta.env?.VITE_CALLERWHALE_API_URL || "").replace(/\/$/, "");
}

/** Caller Whale's server. People never type it: it is fixed when the app is built (VITE_CALLERWHALE_API_URL). */
export const SERVER = (import.meta.env?.VITE_CALLERWHALE_API_URL || "http://localhost:8088").replace(/\/$/, "");

/** Caller Whale's website, where the desktop app sends people to sign in (VITE_CALLERWHALE_SITE_URL). */
export const SITE = (import.meta.env?.VITE_CALLERWHALE_SITE_URL || "https://callerwhale.com").replace(/\/$/, "");

/** The auth service, where people sign in (VITE_CALLERWHALE_AUTH_URL). */
export const AUTH_SERVER = (import.meta.env?.VITE_CALLERWHALE_AUTH_URL || "http://localhost:8101").replace(/\/$/, "");

export function setApiBase(url) {
  remember("callerwhale.api.url", url ? url.replace(/\/$/, "") : "");
}

/** Whether a call is in progress (the phone sets this), so being idle during a call never signs the person out (D244). */
let callInProgress = () => false;
export const setCallCheck = (check: () => boolean) => { callInProgress = check; };

/** Where the auth service is, for the settings it keeps. Its paths name the organization themselves. */
export const onAuth = () => ({ base: (remembered("callerwhale.auth.url") || AUTH_SERVER).replace(/\/$/, ""), includeOrganization: false });

export type FollowUpRules = { missed_call_days: number; handoff_wait_hours: number; qualified_task: boolean; can_change: boolean };
export type ReportSchedule = { id: string; frequency: "weekly" | "monthly"; team_id: string | null; client_id: string | null; to_client: boolean; created_by: string; next_at: string; last_sent_at: string | null };
export type EmailSettings = { postal_address: string; wait_minutes: number; set_up: boolean };
/** One conversation by email with a lead (myEmails in services/crm-core/email_inbox.go): one subject, and its latest email. */
export type EmailConversation = {
  id: string; lead_id: string; subject: string; direction: "incoming" | "outgoing"; user_id: string | null; body: string; status: string; at: string;
  emails: number; waiting: boolean; sent: boolean; unread: boolean; archived: boolean;
};
export type LeadEmail = {
  id: string; conversation: string; direction: "incoming" | "outgoing"; user_id: string | null; from: string; to: string; subject: string; body: string; status: string; created_at: string;
};
export type EmailDomain = { id: string; domain: string; from_local: string; status: "pending" | "verified" | "failed"; client_id: string | null; records: { type: string; name: string; value: string }[] };
export type WorkspaceRole = { key: string; name: string; source: string; capabilities: string[] | null; scope: string; second_step: boolean; assignable: boolean };

/** The signed-in person, through the auth service. Each refresh says how long the app was idle and whether a call is on. */
export const auth = createAuth({ base: remembered("callerwhale.auth.url") || AUTH_SERVER, oneBrowser: !inDesktopApp(), onCall: () => callInProgress() });

/** The organization this device works in; sent with every request as x-callerwhale-org. */
export const organization = () => remembered("callerwhale.org");
export const setOrganization = id => remember("callerwhale.org", id || "");

export async function request(method: string, path: string, body?: unknown, { base = apiBase(), timeout = 15000, retried = false, includeOrganization = true }: { base?: string; timeout?: number; retried?: boolean; includeOrganization?: boolean } = {}): Promise<any> {
  const token = await auth.accessToken().catch(() => null);
  const org = organization();
  let response;
  try {
    // The same request pressed or asked for twice goes once, and a read is tried again when the connection drops.
    response = await steadyFetch(base + path, {
      method,
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(token && org && includeOrganization ? { "x-callerwhale-org": org } : {}),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    }, { quiet: timeout });
  } catch {
    // Unreachable, broken off or timed out: the caller treats this as offline.
    throw new ApiError(0, "offline", "The server cannot be reached");
  }
  // A token that expired in flight: refresh once and try again.
  if (response.status === 401 && token && !retried) {
    const renewed = await auth.refresh().catch(() => null);
    if (renewed) return request(method, path, body, { base, timeout, retried: true, includeOrganization });
  }
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  if (!response.ok) throw new ApiError(response.status, data?.error?.code || data?.code || "error", data?.error?.message || (typeof data?.error === "string" && data.error) || "The server refused the request");
  return data;
}

/** A request whose body or answer is a file rather than JSON (a lead's documents). */
export async function sendFile(method: string, path: string, file?: Blob, type?: string): Promise<Response> {
  const token = await auth.accessToken().catch(() => null);
  const org = organization();
  let response;
  try {
    response = await fetch(apiBase() + path, {
      method,
      headers: {
        ...(type ? { "Content-Type": type } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(token && org ? { "x-callerwhale-org": org } : {}),
      },
      body: file,
    });
  } catch {
    throw new ApiError(0, "offline", "The server cannot be reached");
  }
  if (!response.ok) {
    const data = await response.json().catch(() => null);
    throw new ApiError(response.status, data?.error?.code || "error", data?.error?.message || "The server refused the request");
  }
  return response;
}

/** An answer about people, with two of the same name told apart (names.ts). */
const named = (answer: any): any => (answer?.people ? { ...answer, people: withKnownNames(answer.people) } : answer);

export const api = {
  /** A lead's documents: listed, uploaded (up to 25 MB, internal or shared with clients), downloaded and removed. */
  files: {
    list: (leadId: string): Promise<any> => request("GET", `/api/v1/leads/${encodeURIComponent(leadId)}/files`),
    upload: async (leadId: string, file: File, visibility: string): Promise<any> =>
      (await sendFile("POST", `/api/v1/leads/${encodeURIComponent(leadId)}/files?name=${encodeURIComponent(file.name)}&visibility=${encodeURIComponent(visibility)}`, file, leadFileType(file.name))).json(),
    download: async (id: string): Promise<Blob> => (await sendFile("GET", `/api/v1/files/${encodeURIComponent(id)}`)).blob(),
    remove: (id: string): Promise<any> => request("DELETE", `/api/v1/files/${encodeURIComponent(id)}`),
  },
  /** The agency's phone numbers (crm-core agency_phone_numbers.go, number_buying.go, number_moves.go). `part` of a number: "" (who calls from it), "/hold", "/give-back" or "/move". */
  phoneNumbers: {
    list: (): Promise<any> => request("GET", "/api/v1/phone-numbers"),
    change: (phone: string, part: string, ask: object): Promise<any> => request("PUT", `/api/v1/phone-numbers/${encodeURIComponent(phone)}${part}`, ask, { timeout: 60000 }),
    forSale: (query: string): Promise<any> => request("GET", `/api/v1/phone-numbers/for-sale?${query}`, undefined, { timeout: 60000 }),
    hold: (phones: string[]): Promise<any> => request("POST", "/api/v1/phone-numbers/orders", { phone_numbers: phones }, { timeout: 60000 }),
    take: (id: string): Promise<any> => request("POST", `/api/v1/phone-numbers/orders/${encodeURIComponent(id)}/buy`, {}, { timeout: 60000 }),
    letGo: (id: string): Promise<any> => request("DELETE", `/api/v1/phone-numbers/orders/${encodeURIComponent(id)}`),
    receive: (code: string): Promise<any> => request("POST", "/api/v1/phone-numbers/receive", { code }, { timeout: 60000 }),
  },
  /** The learning copy of imported lists: whether it is on for this workspace, and the administrator's choice. */
  learningStatus: (): Promise<any> => request("GET", "/api/v1/learning"),
  learningOptOut: (): Promise<any> => request("POST", "/api/v1/learning/opt-out", {}),
  learningOptIn: (): Promise<any> => request("POST", "/api/v1/learning/opt-in", {}),
  me: (select = false) => request("GET", "/api/v1/me", undefined, { includeOrganization: select }),
  /** The person's invitation from Caller Whale (activated on the first visit with a confirmed email), credits and download. */
  account: () => request("GET", "/api/v1/account"),
  /**
   * Spends credits before a metered action; refused (402) when the month's are used up. `requestId` makes a retry
   * count once. People Caller Whale did not invite this way have no credit limit ({ limited: false }).
   */
  useCredits: (kind, credits, requestId, detail = "") => request("POST", "/api/v1/credits/use", { kind, credits, request_id: requestId, detail }),
  /** A new trial workspace for the signed-in person (one per person). */
  startTrial: (organizationName, timezone) => request("POST", "/api/v1/organizations/trial", { organization: organizationName || "", timezone: timezone || "" }),
  /** Whether a new account may open its own trial on this server, or must be given access by an owner or Caller Whale. */
  signupOpen: () => request("GET", "/api/v1/auth/service").then(data => data?.signup === true),
  directory: () => request("GET", "/api/v1/directory"),
  /** The agency's AI switches; only the owner changes whether every call is captioned (crm-core scripts.go). */
  aiSettings: (): Promise<{ captions_required: boolean; ai_suggestions: boolean }> => request("GET", "/api/v1/ai-settings"),
  setCaptionsRequired: (on: boolean): Promise<any> => request("PUT", "/api/v1/ai-settings", { captions_required: on }),
  /** The agency's own handoff form; empty until the owner or an admin makes one (crm-core handoff_form.go). */
  handoffForm: (): Promise<{ questions: any[] }> => request("GET", "/api/v1/handoff-form"),
  saveHandoffForm: (questions: any[]): Promise<{ questions: any[] }> => request("PUT", "/api/v1/handoff-form", { questions }),
  /** My account's picture, kept with my name so the rest of the team sees the same face. */
  setPicture: (avatar: string): Promise<any> => request("PUT", "/api/v1/me/picture", { avatar }, { includeOrganization: false }),
  teams: () => request("GET", "/api/v1/admin/teams"),
  /** How leads are protected (owner and admins): which teams' agents see full phone numbers, and the export and view settings (D162-D165). */
  protection: () => request("GET", "/api/v1/protection"),
  /** The owner shows (or masks again) full phone numbers to one team's agents (D163). */
  setFullNumbers: (teamId: string, on: boolean) => request("PUT", `/api/v1/teams/${encodeURIComponent(teamId)}/full-numbers`, { on }),
  /** A solo operator makes the workspace an agency: a first team named after them, holding their leads. */
  upgradeToAgency: () => request("POST", "/api/v1/workspace/upgrade"),
  // Giving leads to people (crm-core assign.go): who the viewer may give leads to, starting a run, and following it.
  assignTargets: (): Promise<any> => request("GET", "/api/v1/assignments/targets"),
  assignHolders: ({ stage = "", project = "", open = false, phone = false }: { stage?: string; project?: string; open?: boolean; phone?: boolean }): Promise<any> =>
    request("GET", `/api/v1/assignments/holders?${new URLSearchParams({ stage, project, ...(open ? { open: "1" } : {}), ...(phone ? { phone: "1" } : {}) })}`),
  startAssignment: (body: unknown): Promise<any> => request("POST", "/api/v1/assignments", body),
  assignment: (id: string): Promise<any> => request("GET", `/api/v1/assignments/${encodeURIComponent(id)}`),
  goals: (): Promise<any> => request("GET", "/api/v1/goals").then(named),
  attendance: (from: string, to: string): Promise<any> => request("GET", `/api/v1/workforce/attendance?from=${from}&to=${to}`).then(named),
  myShift: (): Promise<any> => request("GET", "/api/v1/workforce/shift"),
  statusRules: (): Promise<any> => request("GET", "/api/v1/workforce/status-rules"),
  saveStatusRules: (rules: Record<string, unknown>): Promise<any> => request("PUT", "/api/v1/workforce/status-rules", rules),
  shifts: (): Promise<any> => request("GET", "/api/v1/workforce/shifts"),
  setShift: (user: string, body: Record<string, unknown>): Promise<any> => request("PUT", `/api/v1/workforce/shifts/${encodeURIComponent(user)}`, body),
  /** Many days at once, each approved as it stands. */
  approveTimesheetDays: (days: { user_id: string; day: string }[]): Promise<any> => request("POST", "/api/v1/workforce/timesheets/approve", { days }),
  setTimesheetDay: (user: string, day: string, body: Record<string, unknown>): Promise<any> => request("PUT", `/api/v1/workforce/timesheets/${encodeURIComponent(user)}/${day}`, body),
  qaScorecards: (): Promise<any> => request("GET", "/api/v1/qa/scorecards"),
  saveQaScorecard: (body: Record<string, unknown>, id = ""): Promise<any> => request(id ? "PUT" : "POST", `/api/v1/qa/scorecards${id ? "/" + encodeURIComponent(id) : ""}`, body),
  removeQaScorecard: (id: string): Promise<any> => request("DELETE", `/api/v1/qa/scorecards/${encodeURIComponent(id)}`),
  qaCalls: (reached = true): Promise<any> => request("GET", `/api/v1/qa/calls${reached ? "?reached=1" : ""}`),
  qaReviews: (agent = ""): Promise<any> => request("GET", `/api/v1/qa/reviews${agent ? "?agent=" + encodeURIComponent(agent) : ""}`),
  addQaReview: (body: Record<string, unknown>): Promise<any> => request("POST", "/api/v1/qa/reviews", body),
  seeQaReview: (id: string): Promise<any> => request("POST", `/api/v1/qa/reviews/${encodeURIComponent(id)}/seen`),
  setGoal: (body: Record<string, unknown>): Promise<any> => request("PUT", "/api/v1/goals", body),
  memberStats: (from: string, to: string): Promise<any> => request("GET", `/api/v1/stats/members?from=${from}&to=${to}`).then(named),
  memberActivity: (user: string, before = 0): Promise<any> => request("GET", `/api/v1/stats/members/${encodeURIComponent(user)}/activity${before ? `?before=${before}` : ""}`),
  projects: () => request("GET", "/api/v1/projects"),
  /** An empty source list, for a client: its leads are the client's from the start. */
  addClientList: (name: string, clientId: string): Promise<{ id: string }> => request("POST", "/api/v1/projects", { name, client_id: clientId }),
  deleteProject: (id: string): Promise<any> => request("DELETE", `/api/v1/projects/${id}`, undefined, { timeout: 120000 }),
  /** The workspace's name and time zone (crm-core identity.go changeOrg); what is left out stays. */
  changeWorkspace: (body: { name?: string; timezone?: string }): Promise<{ id: string; name: string; timezone: string }> => request("PATCH", "/api/v1/organization", body),
  /** What happens by itself after a missed call, a waiting handoff and a qualified lead (crm-core followups.go). */
  followUpRules: (): Promise<FollowUpRules> => request("GET", "/api/v1/follow-up-rules"),
  saveFollowUpRules: (rules: Partial<FollowUpRules>): Promise<FollowUpRules> => request("PUT", "/api/v1/follow-up-rules", rules),
  /** The reports emailed each week or month (crm-core overview.go): the person's own, or all of them for the owner and admins. */
  reportSchedules: (): Promise<ReportSchedule[]> => request("GET", "/api/v1/reports/schedules").then(answer => answer.schedules || []),
  addReportSchedule: (body: { frequency: string; team_id?: string; client_id?: string; to_client?: boolean }): Promise<{ id: string; next_at: string }> => request("POST", "/api/v1/reports/schedules", body),
  removeReportSchedule: (id: string): Promise<unknown> => request("DELETE", `/api/v1/reports/schedules/${encodeURIComponent(id)}`),
  /** Who the agency works for, with the people who joined for each and the teams on their work; the owner and admins change them (crm-core clients.go). */
  clients: (): Promise<Client[]> => request("GET", "/api/v1/clients").then(answer => answer.clients || []),
  addClient: (name: string): Promise<Client> => request("POST", "/api/v1/clients", { name }),
  renameClient: (id: string, name: string): Promise<Client> => request("PATCH", `/api/v1/clients/${encodeURIComponent(id)}`, { name }),
  linkClient: (id: string, kind: "members" | "teams", other: string, linked: boolean): Promise<unknown> =>
    request(linked ? "PUT" : "DELETE", `/api/v1/clients/${encodeURIComponent(id)}/${kind}/${encodeURIComponent(other)}`, linked ? {} : undefined),
  /** Who outside the agency sees a lead, for whoever may hand it out. */
  leadShares: (id: string): Promise<Shares> => request("GET", `/api/v1/leads/${encodeURIComponent(id)}/shares`),
  /** Shares a lead with one person, or (no person) with everyone of its client, or stops it. Asked for at once, not queued: it says it is done only when it is. */
  shareLead: async (id: string, userId: string, shared: boolean): Promise<void> => {
    const answer = await request("POST", "/api/v1/ops", { id: crypto.randomUUID(), kind: userId ? "lead.share" : "lead.share_client", payload: { id, shared, ...(userId && { user_id: userId }) } });
    if (!["applied", "duplicate"].includes(answer.status)) throw new Error(answer.message || "That could not be saved.");
  },
  /** Shows a deal's stage, amount and closing date to the client who sees its lead, or stops it. */
  shareDeal: async (id: string, shared: boolean): Promise<void> => {
    const answer = await request("POST", "/api/v1/ops", { id: crypto.randomUUID(), kind: "deal.share_client", payload: { id, shared } });
    if (!["applied", "duplicate"].includes(answer.status)) throw new Error(answer.message || "That could not be saved.");
  },
  /** The totals of a client's work: for the owner and admins, and for that client's own people. */
  clientSummary: (id: string): Promise<ClientSummary> => request("GET", `/api/v1/clients/${encodeURIComponent(id)}/summary`),
  /** The agency's email to leads: its postal address, how long a reply may wait, and the domains it sends from (crm-core email.go). */
  emailSettings: (): Promise<EmailSettings> => request("GET", "/api/v1/email/settings"),
  saveEmailSettings: (body: { postal_address?: string; wait_minutes?: number }): Promise<EmailSettings> => request("PUT", "/api/v1/email/settings", body),
  /** The conversations by email of the leads this person sees, with those leads, and whether the agency can email leads now (`sending`). */
  emails: (): Promise<{ conversations: EmailConversation[]; sending: MayWrite; records: any }> => request("GET", "/api/v1/emails", undefined, { timeout: 60000 }),
  /** Every email with one lead, and whether one may go to them now. */
  leadEmails: (leadId: string): Promise<{ emails: LeadEmail[]; sending: MayWrite }> => request("GET", `/api/v1/leads/${encodeURIComponent(leadId)}/emails`),
  /** Emails the lead at their own address, from the agency's domain. */
  sendLeadEmail: (leadId: string, body: { subject: string; body: string }): Promise<{ id: string }> => request("POST", `/api/v1/leads/${encodeURIComponent(leadId)}/emails`, body, { timeout: 60000 }),
  /** What this person has read, or put away until the lead writes again. */
  markEmails: (leadId: string, conversation: string, action: "read" | "archive" | "unarchive"): Promise<unknown> =>
    request("POST", `/api/v1/leads/${encodeURIComponent(leadId)}/emails/${encodeURIComponent(conversation)}/${action}`, {}),
  emailDomains: (): Promise<EmailDomain[]> => request("GET", "/api/v1/email/domains").then(answer => answer.domains || []),
  addEmailDomain: (body: { domain: string; from_local?: string }): Promise<EmailDomain> => request("POST", "/api/v1/email/domains", body),
  checkEmailDomain: (id: string): Promise<EmailDomain> => request("POST", `/api/v1/email/domains/${encodeURIComponent(id)}/check`, {}),
  /** How much of the plan's file storage the agency uses; no limit is null. */
  storage: (): Promise<{ used_bytes: number; limit_bytes: number | null }> => request("GET", "/api/v1/files/storage"),
  /** Whether each part of Caller Whale works right now: the public status page's own answer, from the auth service. */
  serviceStatus: (): Promise<{ parts: { id: string; name: string; state: string; since: number | null }[] }> => request("GET", "/v1/status", undefined, onAuth()),
  /** The agency's roles, standard and its own, with what each may do (auth invitations.go). */
  roles: (): Promise<WorkspaceRole[]> => request("GET", `/v1/orgs/${encodeURIComponent(organization())}/roles`, undefined, onAuth()).then(answer => answer.catalog || []),
  saveRole: (key: string, body: { capabilities: string[]; scope: string; second_step?: boolean }): Promise<unknown> =>
    request("PUT", `/v1/orgs/${encodeURIComponent(organization())}/roles/${encodeURIComponent(key)}`, body, onAuth()),
  removeRole: (key: string): Promise<unknown> => request("DELETE", `/v1/orgs/${encodeURIComponent(organization())}/roles/${encodeURIComponent(key)}`, undefined, onAuth()),
  /** What the Overview shows this person, counted by the server over every lead they see, with the records it names. */
  overview: ({ team = "", rows = 0 }: { team?: string; rows?: number } = {}): Promise<any> => {
    const query = new URLSearchParams();
    if (team) query.set("team_id", team);
    if (rows) query.set("rows", String(rows));
    return request("GET", "/api/v1/overview/mine" + (query.size ? "?" + query : ""), undefined, { timeout: 60000 });
  },
  /** What one page shows (usePage.js): its totals, and the records it names. `key` is pageKey's, like "tasks?status=open". */
  page: (key: string): Promise<any> => request("GET", "/api/v1/" + key, undefined, { timeout: 60000 }),
  // Not cut off at a minute: giving up and asking again made the server start the same heavy read over and over.
  /** The workspace's records; with `limit` a page of the leads, and `after` (the "next" of the page before) the page that follows. */
  snapshot: (page?: { limit?: number; after?: string }) => {
    const query = new URLSearchParams();
    if (page?.limit) query.set("limit", String(page.limit));
    if (page?.after) query.set("after", page.after);
    return request("GET", "/sync/snapshot" + (query.size ? "?" + query : ""), undefined, { timeout: 300000 });
  },
  /** One page of the workspace's leads (optionally of one stage, or matching a search), for the Leads list of a big workspace. */
  browseLeads: ({ term = "", stage = "", offset = 0, limit = 25, count = true, project = "", callable = false, due = false, email = false, sort = "", dir = "", assignee = "", team = "" }: { term?: string; stage?: string; offset?: number; limit?: number; count?: boolean; project?: string; callable?: boolean; due?: boolean; email?: boolean; sort?: string; dir?: string; assignee?: string; team?: string }): Promise<any> =>
    request("GET", `/api/v1/leads/search?q=${encodeURIComponent(term)}&stage=${encodeURIComponent(stage)}&offset=${offset}&limit=${limit}${count ? "" : "&count=0"}${project ? "&project=" + encodeURIComponent(project) : ""}${callable ? "&callable=1" : ""}${due ? "&due=1" : ""}${email ? "&email=1" : ""}${sort ? "&sort=" + encodeURIComponent(sort) : ""}${dir ? "&dir=" + encodeURIComponent(dir) : ""}${assignee ? "&assignee=" + encodeURIComponent(assignee) : ""}${team ? "&team=" + encodeURIComponent(team) : ""}`),
  /** Leads of a big workspace beyond the snapshot's window: by name, phone, email or address. */
  /** What hangs off one lead (tasks, notes, calls, handoffs, deals): asked for when a lead outside this device's window is opened. */
  leadDetails: (id: string): Promise<any> => request("GET", `/api/v1/leads/${encodeURIComponent(id)}/details`),
  /** What was changed on one lead, its deal and its handoffs (crm-core lead_history.go). */
  leadHistory: (id: string): Promise<any> => request("GET", `/api/v1/leads/${encodeURIComponent(id)}/history`),
  /** Every lead the Leads page's search and filters find, as a CSV; `cut` is how many the file holds when there were more. `team`: the only team of a team lead's file. */
  exportLeads: async ({ term = "", stage = "", assignee = "", team = "" }: { term?: string; stage?: string; assignee?: string; team?: string }): Promise<{ csv: string; cut: number }> => {
    const response = await sendFile("GET", `/api/v1/leads/export?${new URLSearchParams({ view: "1", q: term, stage, assignee, team, team_id: team })}`);
    return { csv: await response.text(), cut: Number(response.headers.get("X-Export-Cut-At")) || 0 };
  },
  searchLeads: (term: string): Promise<any> => request("GET", `/api/v1/leads/search?q=${encodeURIComponent(term)}&limit=100`),
  pull: (cursor, accessRevision) => request("GET", `/sync/pull?cursor=${cursor}&access_revision=${accessRevision}`),
  push: (operations, accessRevision) => request("POST", "/sync/push", { operations, access_revision: accessRevision }, { timeout: 60000 }),
  op: operation => request("POST", "/api/v1/ops", operation),
  /** List uploads. The pieces themselves go through remote/imports.ts. */
  imports: {
    start: (body): Promise<any> => request("POST", "/api/v1/imports", body),
    list: (kind = "lead_list"): Promise<any[]> => request("GET", `/api/v1/imports?kind=${encodeURIComponent(kind)}`),
    get: (id: string): Promise<any> => request("GET", `/api/v1/imports/${id}`),
    rows: (id: string, offset = 0): Promise<any> => request("GET", `/api/v1/imports/${id}/rows?offset=${offset}`),
    complete: (id: string): Promise<any> => request("POST", `/api/v1/imports/${id}/complete`),
    mapping: (id: string, body): Promise<any> => request("PUT", `/api/v1/imports/${id}/mapping`, body),
    duplicates: (id: string, offset = 0): Promise<any> => request("GET", `/api/v1/imports/${id}/duplicates?offset=${offset}`),
    decide: (id: string, body): Promise<any> => request("POST", `/api/v1/imports/${id}/duplicates`, body),
    merge: (id: string, showNumber: boolean | null = null): Promise<any> => request("POST", `/api/v1/imports/${id}/merge`, { show_number: showNumber }),
    preview: (id: string): Promise<any> => request("GET", `/api/v1/imports/${id}/preview`),
    cleared: (id: string, field: string, offset = 0): Promise<any> => request("GET", `/api/v1/imports/${id}/cleared?field=${encodeURIComponent(field)}&offset=${offset}`),
    columnsAgain: (id: string): Promise<any> => request("POST", `/api/v1/imports/${id}/columns-again`),
    merges: (id: string, offset = 0): Promise<any> => request("GET", `/api/v1/imports/${id}/merges?offset=${offset}`),
    undoMerge: (id: string, row: number): Promise<any> => request("POST", `/api/v1/imports/${id}/rows/${row}/undo-merge`),
    applyCalls: (id: string): Promise<any> => request("POST", `/api/v1/imports/${id}/apply-calls`),
    retry: (id: string): Promise<any> => request("POST", `/api/v1/imports/${id}/retry`),
    cancel: (id: string): Promise<any> => request("POST", `/api/v1/imports/${id}/cancel`),
    remove: (id: string): Promise<any> => request("DELETE", `/api/v1/imports/${id}`),
  },
};

/** The /events WebSocket URL for an http(s) API base. */
export function eventsUrl(base = apiBase()) {
  const url = new URL(base + "/events", window.location.href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}

/**
 * A browser cannot put headers on a WebSocket, so the token and organization travel in its subprotocol list, which
 * the server reads (and, unlike the address, does not log).
 */
export function socketProtocols(token, org = organization()) {
  return ["callerwhale.v1", ...(token ? [`bearer.${token}`] : []), ...(org ? [`org.${org}`] : [])];
}

