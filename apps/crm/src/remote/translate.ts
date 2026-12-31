// Translation between the Caller Whale API's records and this prototype's state, and from prototype actions to API
// operations. Pure functions: the sync engine and the tests use them the same way.

import { knownAs } from "./names.ts";
import { NO_ADDRESS, NO_NAME, ROLES, shownAt, wallParts, wallTimeInstant } from "../data.ts";

const STANDARD_ROLES = ["solo", "owner", "manager", "closer", "caller", "researcher", "client", "admin"];

/** The prototype role for a member's server roles; the broadest wins. `can` is what the person may do, for an agency's own roles. */
export function roleKey(roles = [], can = []) {
  const standard = STANDARD_ROLES.find(key => roles.includes(key));
  if (standard === "admin" && can.includes("edit")) return "owner"; // the agency's admin works everyone's leads, like its owner
  if (!roles.some(key => !STANDARD_ROLES.includes(key)) || ["solo", "owner", "manager"].includes(standard)) return standard || "caller";
  // An agency's own role opens the pages of the standard role closest to what it may do.
  const closest = can.includes("assign") ? "manager" : can.includes("accept") ? "closer" : can.includes("call") ? "caller" : can.includes("import") || can.includes("review") ? "researcher" : "caller";
  return STANDARD_ROLES.find(key => key === standard || key === closest);
}

// The pages an ability needs, for the roles agencies make themselves: a caller who may also import lists gets the Lists page.
const ABILITY_PAGES = { call: ["calls"], message: ["inbox", "mail"], handoff: ["handoffs"], accept: ["handoffs"], finance: ["deals", "reports"], export: ["reports"], import: ["lists"], review: ["skip"], rules: ["settings"] };
const STANDARD = Object.fromEntries(Object.entries(ROLES).map(([key, role]) => [key, { pages: [...role.pages], scope: role.scope }]));
const REACH_NAMES = { organization: "Organization records", team: "Team records", own: "My assigned leads" };

/** A server time on the workspace's clock: the date ("2026-10-16") and the time ("15:12"). */
export const localParts = iso => wallParts(iso || null);

/** A date and time on the workspace's clock back to an ISO instant, or null when either is missing. */
export const isoFromLocal = (date, time) => (date && time && wallTimeInstant(date + "T" + time)) || null;

/** Somebody the directory does not hold has left; but a client is told nobody's name at the agency, so to them it is the team. */
function nameOf(directory, id) {
  if (!id) return "Unassigned";
  const agency = directory.some(person => !person.roles?.length || person.roles.some(role => role !== "client"));
  return directory.find(person => person.id === id)?.name || (agency ? "Former member" : "Your project team");
}

export function idOf(directory, name) {
  return directory.find(person => person.name === name)?.id || null;
}

function teamName(teams, id) {
  return teams.find(team => team.id === id)?.name || "";
}

const numeric = value => {
  const parsed = Number(String(value ?? "").replace(/[$,\s]/g, ""));
  return String(value ?? "").trim() !== "" && Number.isFinite(parsed) ? parsed : null;
};

/** The property details an import keeps (importing.property_details on the server), under the names a lead uses here. */
function propertyDetails(property) {
  const details = property.details || {};
  return {
    beds: details.beds ?? null,
    baths: details.baths ?? null,
    area: details.area ?? null,
    county: details.county || "",
    parcel: property.parcel || "",
    yearBuilt: details.year_built || null,
    lotAcres: numeric(details.lot_acres),
    lotSqft: numeric(details.lot_square_feet),
    landUse: details.land_use || "",
    propertyType: details.property_type || "",
    propertyUse: details.property_use || "",
    subdivision: details.subdivision || "",
    legal: details.legal_description || "",
    units: details.units || null,
    stories: details.stories || null,
    garageType: details.garage_type || "",
    garageSqft: numeric(details.garage_area),
    carport: details.carport || "",
    carportSqft: numeric(details.carport_area),
    cooling: details.cooling || "",
    heating: details.heating || "",
    fireplaces: details.fireplaces || null,
    ownerOccupied: details.owner_occupied || "",
    vacant: details.vacancy || "",
  };
}

/** Where the maps put a server property: { geo } with precision "address" (supplied or found) or "zip" (its ZIP code's centre). */
function placeOf(property) {
  const { latitude: lat, longitude: lng, location_source: source } = property;
  if (!Number.isFinite(lat) || !Number.isFinite(lng) || !["supplied", "geocoded", "approximate"].includes(source)) return {};
  return { geo: { lat, lng, precision: source === "approximate" ? "zip" : "address", ...(source === "supplied" ? { supplied: true } : {}) } };
}

/** One server lead (with its property, calls and notes) as a prototype lead. */
export function leadFromServer(lead, { directory = [], teams = [], calls = [], notes = [] } = {}) {
  const property = lead.property || {};
  const [callbackDate, callback] = localParts(lead.next_action_at);
  return {
    id: lead.id,
    name: lead.name || NO_NAME,
    address: property.address || NO_ADDRESS,
    unit: property.unit || "",
    city: property.city || "",
    region: property.region || "",
    zip: property.postal_code || "",
    country: property.country || "",
    // Coordinates the list or a person supplied stay the lead's own; a place the server found (crm-places: the ZIP code's centre, then
    // the US Census Bureau's match) is only where the maps put it.
    latitude: property.location_source === "supplied" ? (property.latitude ?? null) : null,
    longitude: property.location_source === "supplied" ? (property.longitude ?? null) : null,
    ...placeOf(property),
    stage: lead.stage,
    assignee: nameOf(directory, lead.assignee_id),
    team: teamName(teams, lead.team_id),
    teamId: lead.team_id || "",
    datasetId: lead.project_id || "",
    callback,
    callbackDate,
    value: lead.value_amount == null ? 0 : Number(lead.value_amount),
    shared: Boolean(lead.shared_external || lead.shared_with_client), // with chosen outsiders, or with everyone of its client (D137)
    sharedPeople: Boolean(lead.shared_external),
    verdict: lead.do_not_call ? "Do not call" : lead.verdict || "Unverified",
    phone: lead.phone || "",
    showNumber: lead.show_number ?? null, // whether agents see the whole number; null: as the team is set
    email: lead.email || "",
    // Beside the one name and the one phone: the owners a list named, and every other phone (with its line type) and email.
    owners: lead.contacts?.owners || [],
    otherPhones: (lead.contacts?.phones || []).filter((item: any) => item.number !== lead.phone),
    phoneType: (lead.contacts?.phones || []).find((item: any) => item.number === lead.phone)?.type || "",
    otherEmails: (lead.contacts?.emails || []).filter((item: string) => item !== lead.email),
    source: lead.source || "",
    createdAt: lead.created_at || "",
    priority: lead.priority || "Normal",
    sentTo: lead.sent_to || "",
    version: lead.version,
    ...propertyDetails(property),
    motivation: lead.next_action || "",
    archived: Boolean(lead.archived_at),
    calls: calls
      .filter(call => call.lead_id === lead.id)
      .sort((a, b) => a.occurred_at.localeCompare(b.occurred_at))
      .map(call => ({
        id: call.id,
        at: localParts(call.occurred_at).join("T"),
        outcome: call.outcome,
        code: call.code,
        meaning: call.meaning || "",
        agent: knownAs(call.agent_id, call.agent_label || nameOf(directory, call.agent_id)),
        agentId: call.agent_id || "",
        // The dialer logs a call under its own id for it, which is what its recording is asked for by.
        recordingId: call.details?.recording_url ? call.operation_id || "" : "",
        scheduled: call.scheduled_at ? localParts(call.scheduled_at).join("T") : "",
        notes: call.notes || "",
        phone: call.phone || "",
        source: call.source || "",
        details: call.details || {},
      })),
    notes: notes
      .filter(note => note.lead_id === lead.id)
      .sort((a, b) => a.occurred_at.localeCompare(b.occurred_at))
      .map(note => ({
        id: note.id,
        text: note.body,
        visibility: note.visibility,
        actor: knownAs(note.author_id, note.author_label),
        authorId: note.author_id || "",
        at: shownAt(note.occurred_at),
        ...(note.edited_at ? { edited: true } : {}),
      })),
  };
}

export function taskFromServer(task, directory = []) {
  const [date, time] = localParts(task.due_at);
  return {
    id: task.id,
    title: task.title,
    leadId: task.lead_id,
    assignee: nameOf(directory, task.assignee_id),
    time,
    date,
    priority: task.priority,
    done: Boolean(task.done_at),
    type: task.type,
    shared: Boolean(task.shared_external),
    recurrence: task.recurrence || "",
  };
}

export function dealFromServer(deal) {
  return {
    id: deal.id,
    leadId: deal.lead_id,
    stage: deal.stage,
    amount: deal.amount == null ? 0 : Number(deal.amount),
    fee: deal.fee == null ? 0 : Number(deal.fee),
    closeDate: deal.close_date || "",
    ...(deal.outcome_reason && { closeReason: deal.outcome_reason }),
    ...(deal.shared_with_client && { shared: true }), // its figures are shown to the client who sees the lead
  };
}

export function handoffFromServer(handoff, directory = []) {
  return {
    id: handoff.id,
    leadId: handoff.lead_id,
    from: nameOf(directory, handoff.from_user),
    to: nameOf(directory, handoff.to_user),
    note: handoff.note,
    answers: Array.isArray(handoff.answers) ? handoff.answers : [],
    status: handoff.status,
    at: shownAt(handoff.created_at),
    createdAt: handoff.created_at,
  };
}

/** Each lead's records of one kind, gathered in one pass: looking through every call for every lead froze the page in a big workspace. */
function byLead(records: any[]): Map<string, any[]> {
  const found = new Map<string, any[]>();
  for (const record of records) {
    const list = found.get(record.lead_id);
    if (list) list.push(record);
    else found.set(record.lead_id, [record]);
  }
  return found;
}

const NONE: any[] = [];
const sameItems = (a: any[], b: any[]) => a.length === b.length && a.every((item, index) => item === b[index]);

// What was already translated is kept with the server's record it came from. The store never changes a record in place (a change is a
// new record), so a page of the first load, or one changed lead, costs only what is new.
const translatedLeads = new WeakMap<object, any>();
function translatedLead(lead, directory, teams, calls, notes) {
  const held = translatedLeads.get(lead);
  if (held && held.directory === directory && held.teams === teams && sameItems(held.calls, calls) && sameItems(held.notes, notes)) return held.result;
  const result = leadFromServer(lead, { directory, teams, calls, notes });
  translatedLeads.set(lead, { directory, teams, calls, notes, result });
  return result;
}
const translatedActivities = new WeakMap<object, any>();
function translatedActivity(record, directory, make) {
  const held = translatedActivities.get(record);
  if (held && held.directory === directory) return held.result;
  const result = make(record);
  translatedActivities.set(record, { directory, result });
  return result;
}

const byName = new Intl.Collator().compare;
const newestFirst = (a, b) => (a.occurredAt < b.occurredAt ? 1 : a.occurredAt > b.occurredAt ? -1 : 0);

const collections = new WeakMap<object, any>();
/** The record collections of prototype state from the server's raw store. The same store gives the same collections: a sync that only
 * changed its status ("syncing", "synced") leaves every list as it was. */
export function collectionsFromStore(store) {
  let held = collections.get(store);
  if (!held) collections.set(store, (held = buildCollections(store)));
  return held;
}

function buildCollections(store) {
  const records = (kind: string): any[] => Object.values(store[kind] || {});
  const sourceLeads = records("leads");
  const projectCounts = new Map();
  sourceLeads.forEach(lead => projectCounts.set(lead.project_id, (projectCounts.get(lead.project_id) || 0) + 1));
  // A list whose leads have no phone number and no email cannot be called or written to: it is marked as a useless list.
  const useless = id => (store.projectCounts?.[id] ?? 0) > 0 && store.projectContactable != null && (store.projectContactable[id] ?? 0) === 0;
  const directory = store.directory || NONE;
  const teams = store.teams || NONE;
  const calls = records("calls");
  const notes = records("notes");
  const callsOf = byLead(calls);
  const notesOf = byLead(notes);
  const activities = [
    ...calls.map(record => translatedActivity(record, directory, call => ({ id: "call-" + call.id, leadId: call.lead_id, actor: knownAs(call.agent_id, call.agent_label || nameOf(directory, call.agent_id)), text: "Recorded call: " + (call.outcome || "Outcome not recorded"), time: call.occurred_at ? shownAt(call.occurred_at) : "", kind: "Call", occurredAt: call.occurred_at || "" }))),
    ...notes.map(record => translatedActivity(record, directory, note => ({ id: "note-" + note.id, leadId: note.lead_id, actor: knownAs(note.author_id, note.author_label || "Team member"), text: "Added a note", time: note.occurred_at ? shownAt(note.occurred_at) : "", kind: "Note", occurredAt: note.occurred_at || "" }))),
  ].sort(newestFirst);
  return {
    leadsTotal: Math.max(store.leadsTotal || 0, sourceLeads.length),
    // What the server counted over every lead the person sees (null until a snapshot has said): the pages count from these when this device holds only a window.
    stageCounts: store.stageCounts ?? null,
    projectCallable: store.projectCallable ?? null,
    unassignedCount: store.unassignedCount ?? null,
    ownedCounts: store.assigneeCounts ? Object.fromEntries(Object.entries(store.assigneeCounts).map(([id, n]) => [nameOf(directory, id), n])) : null,
    leads: sourceLeads
      .map(lead => translatedLead(lead, directory, teams, callsOf.get(lead.id) || NONE, notesOf.get(lead.id) || NONE))
      .sort((a, b) => byName(a.name, b.name)),
    tasks: records("tasks").map(task => taskFromServer(task, directory)),
    deals: records("deals").map(dealFromServer),
    handoffs: records("handoffs").map(handoff => handoffFromServer(handoff, directory)),
    activities,
    datasets: (store.projects || []).map(project => ({
      id: project.id,
      name: project.name,
      description: useless(project.id) ? "No phone numbers or emails" : (store.projectCounts?.[project.id] ?? projectCounts.get(project.id)) ? "Source list" : "No leads imported yet",
      status: useless(project.id) ? "Useless list" : (store.projectCounts?.[project.id] ?? projectCounts.get(project.id)) ? "Checked" : "Empty",
      team: "",
      date: "",
      columns: [],
      rows: store.projectCounts?.[project.id] ?? (projectCounts.get(project.id) || 0),
    })),
  };
}

const MAX_HELD_LEADS = 5000;

/** Applies a /sync/pull page to the raw store. Removals drop records no longer visible. */
export function applyChanges(store, changes) {
  const next = { ...store };
  const plural = { lead: "leads", task: "tasks", note: "notes", call: "calls", deal: "deals", handoff: "handoffs", message: "messages" };
  for (const change of changes) {
    const kind = plural[change.entity];
    if (!kind) continue;
    // This device holds a window of a big workspace: what hangs off a lead it does not hold is left on the server, and no more leads
    // are taken in once the window is full (they are found by search).
    if (change.op !== "remove") {
      const parent = change.entity === "lead" ? null : change.record?.lead_id;
      if (parent && !(next.leads || {})[parent]) continue;
      if (change.entity === "lead" && !(next.leads || {})[change.id] && Object.keys(next.leads || {}).length >= MAX_HELD_LEADS) continue;
    }
    next[kind] = { ...(next[kind] || {}) };
    if (change.op === "remove") {
      delete next[kind][change.id];
      if (change.entity === "lead") {
        // Everything hanging off a lead goes with it.
        for (const child of ["tasks", "notes", "calls", "deals", "handoffs"]) {
          next[child] = Object.fromEntries(Object.entries<any>(next[child] || {}).filter(([, record]) => record.lead_id !== change.id));
        }
      }
    } else {
      const previous = next[kind][change.id];
      // A pulled lead has no property; keep the one the snapshot gave.
      next[kind][change.id] =
        change.entity === "lead" && previous?.property && !change.record.property ? { ...change.record, property: previous.property } : change.record;
    }
  }
  return next;
}

/** A later page of a snapshot added to what the first page gave: the leads of the page and what belongs to them. */
export function addSnapshotPage(store, page) {
  const add = (current, list) => {
    const next = { ...current };
    for (const record of list || []) next[record.id] = record;
    return next;
  };
  return {
    ...store,
    leads: add(store.leads, page.leads),
    tasks: add(store.tasks, page.tasks),
    notes: add(store.notes, page.notes),
    calls: add(store.calls, page.calls),
    deals: add(store.deals, page.deals),
    handoffs: add(store.handoffs, page.handoffs),
  };
}

export function storeFromSnapshot(snapshot, extra = {}) {
  const byId = list => Object.fromEntries((list || []).map(record => [record.id, record]));
  return {
    ...extra,
    cursor: snapshot.cursor,
    accessRevision: snapshot.access_revision,
    leaseExpiresAt: snapshot.offline_lease_expires_at,
    leadsTotal: snapshot.leads_total ?? Object.keys(byId(snapshot.leads)).length,
    projectCounts: snapshot.project_counts || {},
    projectCallable: snapshot.project_callable || null,
    stageCounts: snapshot.stage_counts || null,
    unassignedCount: snapshot.unassigned_count ?? null,
    assigneeCounts: snapshot.assignee_counts || null,
    projectContactable: snapshot.project_contactable || null,
    leads: byId(snapshot.leads),
    tasks: byId(snapshot.tasks),
    notes: byId(snapshot.notes),
    calls: byId(snapshot.calls),
    deals: byId(snapshot.deals),
    handoffs: byId(snapshot.handoffs),
  };
}

const uuid = () => crypto.randomUUID();

// A lead's own details and its property's address, as the page and the server name them.
const LEAD_DETAILS: Record<string, string> = {
  name: "name", phone: "phone", email: "email", address: "address", unit: "unit", city: "city", region: "region", zip: "postal_code", country: "country", value: "value_amount",
};
/** What a form shows for one of a lead's details: nothing where the page says that nothing is known. */
export const typedValue = (lead, field: string): string => ([NO_NAME, NO_ADDRESS].includes(lead[field]) ? "" : String(lead[field] || ""));

/**
 * The API operation for a prototype action, given the state the person edited (before the action). Returns null for
 * actions that stay on this device (role preview, layout, read markers) and { online: true, ... } for changes that
 * need a connection and must not wait in the queue.
 */
export function operationFor(action, before, store) {
  const directory = store.directory || [];
  const lead = before.leads.find(item => item.id === action.id || item.id === action.leadId);
  const base = { id: uuid(), claimed_at: new Date().toISOString(), queued_offline: !before.online };
  switch (action.type) {
    case "UPDATE_LEAD": {
      if (!lead) return null;
      const { change } = action;
      if (change.assignee !== undefined) {
        return {
          ...base,
          online: true,
          kind: "lead.assign",
          payload: { ids: [lead.id], assignee_id: idOf(directory, change.assignee), reason: "Changed in the lead record" },
        };
      }
      const changes: Record<string, any> = {};
      const edited: Record<string, any> = {};
      if (change.stage !== undefined) {
        changes.stage = change.stage;
        edited.stage = lead.stage;
      }
      if (change.showNumber !== undefined) {
        changes.show_number = change.showNumber;
        edited.show_number = lead.showNumber;
      }
      for (const [field, column] of Object.entries(LEAD_DETAILS)) {
        if (change[field] === undefined) continue;
        changes[column] = field === "value" ? change.value || null : change[field];
        edited[column] = field === "value" ? lead.value || null : typedValue(lead, field);
      }
      if (change.callback !== undefined || change.callbackDate !== undefined) {
        const date = change.callbackDate ?? lead.callbackDate;
        const time = change.callback ?? lead.callback;
        changes.next_action_at = isoFromLocal(date, time);
        edited.next_action_at = isoFromLocal(lead.callbackDate, lead.callback);
      }
      if (!Object.keys(changes).length) return null;
      return { ...base, kind: "lead.update", payload: { id: lead.id, changes, base: edited } };
    }
    case "NOTE":
      if (!lead || !action.text?.trim()) return null;
      return { ...base, kind: "note.add", payload: { lead_id: lead.id, body: action.text.trim(), visibility: action.visibility || "internal" } };
    case "HANDOFF":
      if (!lead) return null;
      // With the agency's form, the server checks the answers and writes the note from them (crm-core handoff_form.go).
      return { ...base, kind: "handoff.request", payload: { lead_id: lead.id, to_user: idOf(directory, action.to), note: action.note, ...(action.answers ? { answers: action.answers, extra: action.extra || "" } : {}) } };
    case "HANDOFF_CANCEL":
      return { ...base, online: true, kind: "handoff.decide", payload: { id: action.id, decision: "cancel" } };
    case "ACCEPT":
      return { ...base, online: true, kind: "handoff.decide", payload: { id: action.id, decision: action.decline ? "decline" : "accept" } };
    case "TASK": {
      if (action.task) {
        return {
          ...base,
          kind: "task.create",
          payload: {
            id: uuid(),
            lead_id: action.task.leadId || null,
            title: action.task.title,
            type: action.task.type,
            priority: action.task.priority,
            due_at: isoFromLocal(action.task.date, action.task.time || "09:00"),
            assignee_id: idOf(directory, action.task.assignee),
            ...(action.task.shared && { shared_external: true }),
          },
        };
      }
      const task = before.tasks.find(item => item.id === action.id);
      if (!task) return null;
      return { ...base, kind: "task.complete", payload: { id: task.id, done: !task.done } };
    }
    case "CALL":
      if (!lead) return null;
      return {
        ...base,
        kind: "call.record",
        payload: { lead_id: lead.id, outcome: action.outcome, callback_at: wallTimeInstant(action.callbackAt) || null },
      };
    case "DEAL": {
      const deal = before.deals.find(item => item.id === action.id);
      if (!deal) return null;
      const changes: Record<string, any> = {};
      const edited: Record<string, any> = {};
      for (const [field, server] of [
        ["stage", "stage"],
        ["amount", "amount"],
        ["fee", "fee"],
        ["closeDate", "close_date"],
      ]) {
        if (action.change[field] !== undefined) {
          changes[server] = action.change[field];
          edited[server] = deal[field];
        }
      }
      // Why it was won or lost: the server refuses a lost deal without it.
      if (action.change.reason !== undefined) {
        changes.outcome_reason = action.change.reason;
        edited.outcome_reason = deal.closeReason || "";
      }
      return { ...base, kind: "deal.update", payload: { id: deal.id, changes, base: edited } };
    }
    case "ARCHIVE_LEAD":
      return lead ? { ...base, kind: "lead.archive", payload: { id: lead.id } } : null;
    case "RESTORE_LEAD":
      return lead ? { ...base, kind: "lead.restore", payload: { id: lead.id } } : null;
    case "EDIT_NOTE":
      return lead && action.text?.trim() ? { ...base, kind: "note.edit", payload: { id: action.noteId, body: action.text.trim() } } : null;
    case "DELETE_NOTE":
      return lead ? { ...base, online: true, kind: "note.delete", payload: { id: action.noteId } } : null;
    case "RESTORE_NOTE":
      return lead && action.note
        ? {
            ...base,
            kind: "note.add",
            payload: { id: action.note.id, lead_id: lead.id, body: action.note.text, visibility: action.note.visibility || "internal" },
          }
        : null;
    case "DELETE_LEAD":
      return lead ? { ...base, online: true, kind: "lead.delete", payload: { id: lead.id } } : null;
    case "NEW_DEAL": {
      const deal = action.deal;
      const owner = before.leads.find(item => item.id === deal?.leadId);
      if (!owner) return null;
      return {
        ...base,
        kind: "deal.create",
        payload: { id: deal.id, lead_id: owner.id, stage: deal.stage, amount: deal.amount, fee: deal.fee, close_date: deal.closeDate || null },
      };
    }
    case "DELETE_DEAL": {
      const deal = before.deals.find(item => item.id === action.id);
      return deal ? { ...base, online: true, kind: "deal.delete", payload: { id: deal.id } } : null;
    }
    case "UPDATE_TASK": {
      const task = before.tasks.find(item => item.id === action.id);
      if (!task) return null;
      const changes: Record<string, any> = {};
      const edited: Record<string, any> = {};
      const { change } = action;
      for (const field of ["title", "type", "priority"]) {
        if (typeof change[field] === "string") {
          changes[field] = change[field].trim();
          edited[field] = task[field];
        }
      }
      if (typeof change.assignee === "string") {
        changes.assignee_id = idOf(directory, change.assignee);
        edited.assignee_id = idOf(directory, task.assignee);
      }
      if (typeof change.date === "string" || typeof change.time === "string") {
        changes.due_at = isoFromLocal(change.date ?? task.date, change.time ?? task.time);
        edited.due_at = isoFromLocal(task.date, task.time);
      }
      if (typeof change.shared === "boolean" && change.shared !== Boolean(task.shared)) {
        changes.shared_external = change.shared;
        edited.shared_external = Boolean(task.shared);
      }
      return Object.keys(changes).length ? { ...base, kind: "task.update", payload: { id: task.id, changes, base: edited } } : null;
    }
    case "RESTORE_TASK": {
      const task = action.task;
      if (!task) return null;
      return {
        ...base,
        kind: "task.create",
        payload: {
          id: task.id,
          lead_id: task.leadId || null,
          title: task.title,
          type: task.type,
          priority: task.priority,
          due_at: isoFromLocal(task.date, task.time || "09:00"),
          assignee_id: idOf(directory, task.assignee),
          ...(task.shared && { shared_external: true }),
        },
      };
    }
    case "DELETE_TASK": {
      const task = before.tasks.find(item => item.id === action.id);
      return task ? { ...base, online: true, kind: "task.delete", payload: { id: task.id } } : null;
    }
    case "MESSAGE": {
      const thread = before.threads.find(item => item.id === action.id);
      if (!thread || !action.text?.trim()) return null;
      return {
        ...base,
        kind: "message.draft",
        payload: { conversation_id: thread.serverId || null, lead_id: thread.leadId, channel: "email", body: action.text.trim() },
      };
    }
    case "NEW_LEAD": {
      const created = action.lead;
      return {
        ...base,
        kind: "lead.create",
        payload: {
          id: created.id,
          name: created.name,
          phone: created.phone,
          email: created.email,
          address: created.address,
          unit: created.unit,
          city: created.city,
          region: created.region,
          zip: created.zip,
          country: created.country,
          latitude: created.latitude ?? null,
          longitude: created.longitude ?? null,
          assignee_id: idOf(directory, created.assignee),
          next_action_at: isoFromLocal(created.callbackDate, created.callback),
          value_amount: created.value > 0 ? created.value : null,
          note: created.motivation || "", // the server keeps it as the lead's first note
        },
      };
    }
    default:
      return null;
  }
}

/** A short label for a queued operation, for the Sync page. */
/**
 * A real Skip Tracing check, saved in a session backed by the CRM server: each verdict it changes becomes a `lead.verdict` operation,
 * so it reaches every device, and a "Do not call" also marks the lead do-not-call on the server, which then refuses to dial it
 * (DAT-09). The server lets whoever may check lists save them, edit or not. As the CHECK reducer does, leads outside `visible`, of
 * another list, or already do-not-call are left as they are. Each operation replays quietly: one lead, and no activity of its own.
 */
export function checkOperations(action, before, visible) {
  const verdicts = action.verdicts && typeof action.verdicts === "object" ? action.verdicts : null;
  if (!verdicts) return [];
  return before.leads
    .filter(
      lead =>
        lead.datasetId === action.id &&
        visible.has(lead.id) &&
        typeof verdicts[lead.id] === "string" &&
        lead.verdict !== "Do not call" &&
        verdicts[lead.id] !== lead.verdict,
    )
    .map(lead => ({
      id: uuid(),
      claimed_at: new Date().toISOString(),
      queued_offline: !before.online,
      kind: "lead.verdict",
      payload: { id: lead.id, verdict: verdicts[lead.id], base: lead.verdict },
      action: { type: "CHECK", id: action.id, verdicts: { [lead.id]: verdicts[lead.id] }, quiet: true },
    }));
}

export function labelFor(op, before) {
  const deal = op.kind.startsWith("deal.") && before.deals?.find(item => item.id === op.payload.id); // a deal is named by its lead
  const lead = before.leads.find(item => item.id === (op.payload.lead_id || deal?.leadId || op.payload.id || op.payload.ids?.[0]));
  const name = lead ? " · " + lead.name : "";
  const labels = {
    "lead.update": "Lead change",
    "lead.verdict": "Skip Tracing verdict",
    "lead.assign": "Assignment",
    "note.add": "Note",
    "handoff.request": "Handoff request",
    "handoff.decide": "Handoff decision",
    "task.create": "New task",
    "task.complete": "Task completion",
    "call.record": "Call outcome: " + (op.payload.outcome || ""),
    "deal.update": "Deal change",
    "lead.delete": "Lead removal",
    "lead.archive": "Archived",
    "lead.restore": "Restored",
    "note.edit": "Note change",
    "note.delete": "Note removal",
    "deal.create": "New deal",
    "deal.delete": "Deal removal",
    "task.update": "Task change",
    "task.delete": "Task removal",
    "message.draft": "Message draft",
    "lead.create": "New lead",
  };
  return (labels[op.kind] || op.kind) + name;
}

/** Makes the prototype's role table speak for the signed-in person. */
export function applyIdentity(me) {
  const key = roleKey(me.roles, me.capabilities);
  const role = ROLES[key];
  role.person = me.user.name;
  const own = (me.roles || []).some(name => !STANDARD_ROLES.includes(name));
  const reach = own && ["organization", "team", "own"].find(name => (me.scopes || []).includes(name));
  role.scope = REACH_NAMES[reach] || STANDARD[key].scope;
  // Somebody who only manages (a team lead without a seat, D432) makes no calls, so Calls would only say it is outside their role.
  role.pages = (own ? [...new Set([...STANDARD[key].pages, ...me.capabilities.flatMap(name => ABILITY_PAGES[name] || [])])] : STANDARD[key].pages)
    .filter(page => page !== "calls" || me.capabilities.includes("call"));
  role.capabilities = [...me.capabilities];
  return key;
}
