import test from "node:test";
import assert from "node:assert/strict";
import { seedState } from "../src/data.ts";
import { applyChanges, checkOperations, collectionsFromStore, isoFromLocal, labelFor, localParts, operationFor, roleKey, storeFromSnapshot } from "../src/remote/translate.ts";
import { LOCAL_ONLY, refusedNow, remoteReducer, sendCheck, syncAction } from "../src/remote/session.ts";
import { SyncEngine } from "../src/remote/engine.ts";
import { MemoryVault } from "../src/remote/vault.ts";
import { mergeAuthProfile } from "../src/remote/profile.ts";
import { personalProfile, reducer } from "../src/model.ts";
import { loadPersonalPreferences, savePersonalPreferences } from "../src/personal-preferences.ts";

const directory = [
  { id: "u-maya", name: "Maya Chen" },
  { id: "u-alex", name: "Alex Rivera" },
];
const serverLead = {
  id: "lead-1",
  name: "Sarah Johnson",
  stage: "Contacted",
  verdict: "Unverified",
  do_not_call: false,
  assignee_id: "u-maya",
  team_id: "t1",
  project_id: "p1",
  next_action_at: isoFromLocal("2026-10-16", "10:30"),
  phone: "+17165553101",
  email: "",
  value_amount: "245000.00",
  shared_external: false,
  version: 3,
  property: { address: "1842 Palm Avenue", city: "Tampa", region: "FL", postal_code: "33610" },
};
const snapshot = {
  cursor: 10,
  access_revision: 4,
  offline_lease_expires_at: "2026-10-17T00:00:00Z",
  leads: [serverLead],
  tasks: [
    {
      id: "task-1",
      lead_id: "lead-1",
      title: "Callback: Sarah Johnson",
      type: "Callback",
      priority: "Normal",
      due_at: serverLead.next_action_at,
      assignee_id: "u-maya",
      done_at: null,
    },
  ],
  notes: [{ id: "n1", lead_id: "lead-1", body: "Open to an offer", visibility: "internal", author_label: "Maya Chen", occurred_at: "2026-10-14T16:04:00Z" }],
  calls: [{ id: "c1", lead_id: "lead-1", outcome: "Voicemail", code: "VM", agent_label: "Maya Chen", occurred_at: "2026-10-14T15:00:00Z", scheduled_at: null }],
  deals: [],
  handoffs: [],
};

test("a lead shared with its whole client takes shared notes like one shared by name; partners are only ever chosen by name", () => {
  const kept = [{}, { shared_external: true }, { shared_with_client: true }].map((more, i) => ({ ...serverLead, ...more, id: "lead-" + i }));
  const { leads } = collectionsFromStore(storeFromSnapshot({ ...snapshot, leads: kept, tasks: [], notes: [], calls: [] }, { directory }));
  assert.deepEqual(leads.map(lead => [lead.shared, lead.sharedPeople]), [[false, false], [true, true], [true, false]]);
  let state = remoteReducer(seedState(), { type: "REMOTE_START", role: "client", remote: { user: { name: "Taylor Reed" }, capabilities: ["publicComment"], organization: "Oak & Palm" } });
  state = remoteReducer({ ...state, leads }, { type: "NOTE", leadId: "lead-2", text: "Which streets first?" });
  assert.deepEqual(state.leads[2].notes.map(note => [note.text, note.visibility]), [["Which streets first?", "shared"]], "shown at once, before the server answers");
});

test("server records become prototype records with local callback times", () => {
  const store = storeFromSnapshot(snapshot, { directory, teams: [{ id: "t1", name: "Tampa" }], projects: [{ id: "p1", name: "Tampa absentee owners" }] });
  const { leads, tasks, datasets } = collectionsFromStore(store);
  assert.equal(leads[0].assignee, "Maya Chen");
  assert.equal(leads[0].team, "Tampa");
  assert.deepEqual([leads[0].callbackDate, leads[0].callback], ["2026-10-16", "10:30"]);
  assert.equal(leads[0].value, 245000);
  assert.equal(leads[0].calls[0].code, "VM");
  assert.equal(leads[0].notes[0].text, "Open to an offer");
  assert.equal(tasks[0].assignee, "Maya Chen");
  assert.equal(datasets[0].rows, 1);
  assert.equal(collectionsFromStore(store).activities[0].text, "Added a note");
  assert.deepEqual(localParts(null), ["", ""]);
  assert.equal(roleKey(["owner", "admin"]), "owner");
  assert.equal(roleKey(["admin"]), "admin");
});

test("connected identity and empty server projects remain visible", () => {
  const state = remoteReducer(seedState(), { type: "REMOTE_START", role: "owner", remote: { user: { name: "Real Owner", email: "real@callerwhale.com" }, capabilities: ["import"], organization: "Real workspace" } });
  assert.equal(personalProfile(state).email, "real@callerwhale.com");
  assert.equal(personalProfile(state).name, "Real Owner");
  const store = storeFromSnapshot({ ...snapshot, leads: [], calls: [], notes: [] }, { projects: [{ id: "empty", name: "Empty list" }] });
  assert.deepEqual(collectionsFromStore(store).datasets.map(item => item.name), ["Empty list"]);
});

test("CRM profile follows the auth account and ignores a different account", () => {
  const account = { id: "u-owner", name: "Mohammed Hesham", email: "owner@callerwhale.com", avatar: "data:image/png;base64,abc", phone: "+201234567890", first_name: "Mohammed", last_name: "Hesham" };
  const coreUser = { id: "u-owner", name: "Old name", email: "owner@callerwhale.com" };
  const state = remoteReducer(seedState(), { type: "REMOTE_START", role: "owner", remote: { user: mergeAuthProfile(coreUser, account), capabilities: [], organization: "Workspace" } });
  assert.deepEqual([personalProfile(state).name, personalProfile(state).avatar, personalProfile(state).phone], [account.name, account.avatar, account.phone]);
  const changed = remoteReducer(state, { type: "REMOTE_PROFILE", profile: { ...account, name: "Updated name" } });
  assert.equal(personalProfile(changed).name, "Updated name");
  const refused = remoteReducer(changed, { type: "REMOTE_PROFILE", profile: { ...account, id: "another-user", name: "Wrong account" } });
  assert.equal(personalProfile(refused).name, "Updated name");
});

test("connected preferences survive a restart and stay with the signed-in account", () => {
  const records = new Map();
  const storage = { getItem: key => records.get(key) ?? null, setItem: (key, value) => records.set(key, value) };
  assert.equal(savePersonalPreferences("u-one", { taskReminders: false, startPage: "tasks", reduceMotion: true, name: "Never store" }, storage), true);
  assert.equal(records.size, 1);
  assert.equal(records.values().next().value.includes("Never store"), false);
  const preferences = loadPersonalPreferences("u-one", storage);
  const user = { id: "u-one", name: "A", email: "a@example.com" };
  const start = remoteReducer(seedState(), { type: "REMOTE_START", role: "owner", remote: { user, capabilities: [], organization: "Workspace" }, preferences });
  assert.equal(personalProfile(start).taskReminders, false);
  assert.equal(personalProfile(start).startPage, "tasks");
  const changed = remoteReducer(start, { type: "PERSONAL", profile: { handoffReminders: false } });
  savePersonalPreferences(user.id, personalProfile(changed), storage);
  const restarted = remoteReducer(seedState(), { type: "REMOTE_START", role: "owner", remote: { user, capabilities: [], organization: "Workspace" }, preferences: loadPersonalPreferences(user.id, storage) });
  assert.equal(personalProfile(restarted).handoffReminders, false);
  assert.equal(loadPersonalPreferences("u-two", storage).handoffReminders, true);
  assert.equal(loadPersonalPreferences("u-two", storage).startPage, "dashboard");
});

test("one device copy is replaced on a workspace switch after its queue is clear", async () => {
  const vault = new MemoryVault();
  await vault.put("store", { organizationId: "old", cursor: 1, leads: { stale: { id: "stale" } } });
  const api = { snapshot: async () => ({ ...snapshot, leads: [] }), pull: async () => ({ cursor: 10, changes: [], more: false }) };
  const engine = new SyncEngine({ vault, api, socket: false });
  await engine.start({ organizationId: "new", directory: [], teams: [], projects: [] });
  await engine.sync();
  assert.equal(engine.store.organizationId, "new");
  assert.deepEqual(Object.keys(engine.store.leads), []);
  engine.stop();

  await vault.put("store", { organizationId: "old", cursor: 1 });
  await vault.enqueue({ id: "pending", status: "Pending" });
  const guarded = new SyncEngine({ vault, api, socket: false });
  await assert.rejects(guarded.start({ organizationId: "new" }), /pending changes/);
  assert.equal((await vault.get("store")).organizationId, "old");
  guarded.stop();

  await vault.remove("pending");
  const unavailable = new SyncEngine({ vault, api: { snapshot: async () => { throw new Error("network unavailable"); } }, socket: false });
  await assert.rejects(unavailable.start({ organizationId: "new" }), /network unavailable/);
  assert.equal((await vault.get("store")).organizationId, "old", "an unavailable new workspace leaves the existing offline copy intact");
  unavailable.stop();
});

test("pulled changes replace records and removals take a lead's children with it", () => {
  const store = storeFromSnapshot(snapshot, { directory });
  const moved = applyChanges(store, [{ entity: "lead", id: "lead-1", op: "upsert", record: { ...serverLead, property: undefined, stage: "Qualified" } }]);
  assert.equal(moved.leads["lead-1"].stage, "Qualified");
  assert.equal(moved.leads["lead-1"].property.address, "1842 Palm Avenue", "a pulled lead keeps its property");
  const gone = applyChanges(store, [{ entity: "lead", id: "lead-1", op: "remove" }]);
  assert.deepEqual([Object.keys(gone.leads), Object.keys(gone.tasks), Object.keys(gone.notes)], [[], [], []]);
});

test("prototype actions become operations with the values the person edited from", () => {
  const store = storeFromSnapshot(snapshot, { directory });
  const before = { ...seedState(), online: true, ...collectionsFromStore(store), threads: [] };
  const stage = operationFor({ type: "UPDATE_LEAD", id: "lead-1", change: { stage: "Interested" } }, before, store);
  assert.equal(stage.kind, "lead.update");
  assert.deepEqual(stage.payload, { id: "lead-1", changes: { stage: "Interested" }, base: { stage: "Contacted" } });
  const callback = operationFor({ type: "UPDATE_LEAD", id: "lead-1", change: { callbackDate: "2026-10-20" } }, before, store);
  assert.equal(callback.payload.changes.next_action_at, isoFromLocal("2026-10-20", "10:30"));
  assert.equal(callback.payload.base.next_action_at, serverLead.next_action_at);
  const assign = operationFor({ type: "UPDATE_LEAD", id: "lead-1", change: { assignee: "Alex Rivera" } }, before, store);
  assert.deepEqual([assign.kind, assign.online, assign.payload.assignee_id], ["lead.assign", true, "u-alex"]);
  const call = operationFor({ type: "CALL", leadId: "lead-1", outcome: "Callback", callbackAt: "2026-10-20T09:15" }, before, store);
  assert.equal(call.payload.callback_at, new Date("2026-10-20T09:15").toISOString());
  assert.equal(labelFor(call, before), "Call outcome: Callback · Sarah Johnson");
  const offline = operationFor({ type: "NOTE", leadId: "lead-1", text: " hi " }, { ...before, online: false }, store);
  assert.deepEqual([offline.queued_offline, offline.payload.body], [true, "hi"]);
  assert.equal(operationFor({ type: "NOTE", leadId: "lead-1", text: "hi", visibility: "partner" }, before, store).payload.visibility, "partner");
  assert.equal(operationFor({ type: "PERSONAL", profile: {} }, before, store), null);
  // The New lead form's value and what is known so far go with the lead; left empty, there is no value rather than one of 0.
  const made = lead => operationFor({ type: "NEW_LEAD", lead: { id: "lead-9", name: "Pat", callback: "", callbackDate: "", ...lead } }, before, store).payload;
  assert.deepEqual([made({ value: 385000, motivation: "Moving\nin June" }).value_amount, made({ value: 385000, motivation: "Moving\nin June" }).note], [385000, "Moving\nin June"]);
  assert.deepEqual([made({ value: 0, motivation: "" }).value_amount, made({ value: 0, motivation: "" }).note], [null, ""]);
});

test("pending changes replay over each new server state until confirmed", () => {
  const store = storeFromSnapshot(snapshot, { directory });
  let state = remoteReducer(seedState(), {
    type: "REMOTE_START",
    role: "caller",
    remote: { user: { name: "Maya Chen" }, capabilities: ["edit", "call"], organization: "Oak & Palm" },
  });
  assert.equal(state.leads.length, 0);
  const note = { type: "NOTE", leadId: "lead-1", text: "Pending note" };
  const ops = [{ id: "op-1", kind: "note.add", payload: { lead_id: "lead-1" }, status: "Pending", action: note, label: "Note · Sarah Johnson" }];
  state = remoteReducer(state, syncAction({ store, ops, online: true, status: "synced", error: "" }, "Maya Chen"));
  assert.equal(state.settings.workspace, "Oak & Palm");
  assert.equal(state.leads[0].notes.at(-1).text, "Pending note");
  assert.equal(state.queue[0].label, "Note · Sarah Johnson");
  // Once confirmed (the queue is empty and the server copy has the note), nothing is replayed twice.
  const confirmed = {
    ...store,
    notes: {
      ...store.notes,
      n2: { id: "n2", lead_id: "lead-1", body: "Pending note", visibility: "internal", author_label: "Maya Chen", occurred_at: "2026-10-15T10:00:00Z" },
    },
  };
  state = remoteReducer(state, syncAction({ store: confirmed, ops: [], online: true, status: "synced", error: "" }, "Maya Chen"));
  assert.equal(state.leads[0].notes.filter(item => item.text === "Pending note").length, 1);
  assert.equal(remoteReducer(state, { type: "REMOTE_END" }).remote, undefined);
});

test("a change the server did not take is told once, in words", () => {
  const told = new Set();
  const waiting = { id: "a", kind: "deal.update", label: "Deal change · Sarah Johnson", status: "Pending" };
  assert.equal(refusedNow([waiting], told), "");
  const moved = { ...waiting, status: "Conflict", message: "Someone changed this since you edited it" };
  assert.equal(refusedNow([moved], told), "Not saved: Deal change · Sarah Johnson. Someone changed it first.");
  assert.equal(refusedNow([moved], told), ""); // already said
  const refused = { id: "b", kind: "note.add", label: "Note · Sarah Johnson", status: "Rejected", message: "Your role does not allow this." };
  assert.equal(refusedNow([moved, refused], told), "Not saved: Note · Sarah Johnson. Your role does not allow this.");
  assert.equal(refusedNow([], told), "");
  assert.equal(refusedNow([moved, refused], told), "2 changes were not saved.");
});

test("deals and task edits become server operations with what the person edited from", () => {
  const store = storeFromSnapshot(
    { ...snapshot, deals: [{ id: "deal-1", lead_id: "lead-1", stage: "Offer sent", amount: "250000.00", fee: "12000.00", close_date: "2026-11-03" }] },
    { directory },
  );
  const before = { ...seedState(), online: true, ...collectionsFromStore(store), threads: [] };
  const created = operationFor(
    { type: "NEW_DEAL", deal: { id: "deal-2", leadId: "lead-1", stage: "Appointment", amount: 260000, fee: 14000, closeDate: "2026-12-01" } },
    before,
    store,
  );
  assert.deepEqual(
    [created.kind, created.payload],
    ["deal.create", { id: "deal-2", lead_id: "lead-1", stage: "Appointment", amount: 260000, fee: 14000, close_date: "2026-12-01" }],
  );
  // Why a deal was lost goes with the change (the server refuses a lost deal without it) and comes back with the deal.
  const lost = operationFor({ type: "DEAL", id: "deal-1", change: { stage: "Closed lost", reason: "Sold to somebody else" } }, before, store);
  assert.deepEqual(lost.payload, {
    id: "deal-1",
    changes: { stage: "Closed lost", outcome_reason: "Sold to somebody else" },
    base: { stage: "Offer sent", outcome_reason: "" },
  });
  assert.equal(labelFor(lost, before), "Deal change · Sarah Johnson");
  const back = storeFromSnapshot({ ...snapshot, deals: [{ id: "deal-1", lead_id: "lead-1", stage: "Closed lost", outcome_reason: "Sold to somebody else" }] }, { directory });
  assert.equal(collectionsFromStore(back).deals[0].closeReason, "Sold to somebody else");
  const removal = operationFor({ type: "DELETE_DEAL", id: "deal-1" }, before, store);
  assert.deepEqual([removal.kind, removal.online, removal.payload], ["deal.delete", true, { id: "deal-1" }]);
  const edit = operationFor(
    { type: "UPDATE_TASK", id: "task-1", change: { title: " Call again ", assignee: "Alex Rivera", date: "2026-10-22" } },
    before,
    store,
  );
  assert.equal(edit.kind, "task.update");
  assert.deepEqual(edit.payload.changes, { title: "Call again", assignee_id: "u-alex", due_at: isoFromLocal("2026-10-22", "10:30") });
  assert.deepEqual(edit.payload.base, { title: "Callback: Sarah Johnson", assignee_id: "u-maya", due_at: serverLead.next_action_at });
  const gone = operationFor({ type: "DELETE_TASK", id: "task-1" }, before, store);
  assert.deepEqual([gone.kind, gone.online, gone.payload], ["task.delete", true, { id: "task-1" }]);
  assert.equal(operationFor({ type: "UPDATE_TASK", id: "task-1", change: {} }, before, store), null);
  // Whether the client sees a task: sent when it is chosen, and kept when a deleted one comes back.
  const shown = operationFor({ type: "UPDATE_TASK", id: "task-1", change: { shared: true } }, before, store);
  assert.deepEqual([shown.payload.changes, shown.payload.base], [{ shared_external: true }, { shared_external: false }]);
  assert.equal(operationFor({ type: "UPDATE_TASK", id: "task-1", change: { shared: false } }, before, store), null);
  assert.equal(operationFor({ type: "RESTORE_TASK", task: { ...before.tasks[0], shared: true } }, before, store).payload.shared_external, true);
  assert.equal("shared_external" in operationFor({ type: "TASK", task: { ...before.tasks[0] , shared: false } }, before, store).payload, false);
  assert.equal(labelFor(gone, before), "Task removal");
});

test("removing a lead against a server is one online-only operation", () => {
  const store = storeFromSnapshot(snapshot, { directory });
  const before = { ...seedState(), online: true, ...collectionsFromStore(store), threads: [] };
  const removal = operationFor({ type: "DELETE_LEAD", id: "lead-1" }, before, store);
  assert.deepEqual([removal.kind, removal.online, removal.payload], ["lead.delete", true, { id: "lead-1" }]);
  assert.equal(labelFor(removal, before), "Lead removal · Sarah Johnson");
  assert.equal(operationFor({ type: "DELETE_LEAD", id: "nobody" }, before, store), null);
});

test("archiving, restoring and note changes become server operations, and the server's marks come back", () => {
  const archivedLead = { ...serverLead, archived_at: "2026-10-20T10:00:00Z" };
  const store = storeFromSnapshot({ ...snapshot, leads: [archivedLead], notes: [{ ...snapshot.notes[0], edited_at: "2026-10-20T10:05:00Z" }] }, { directory });
  const before = { ...seedState(), online: true, ...collectionsFromStore(store), threads: [] };
  assert.equal(before.leads[0].archived, true);
  assert.equal(before.leads[0].notes[0].edited, true);
  assert.deepEqual(operationFor({ type: "RESTORE_LEAD", id: "lead-1" }, before, store).kind, "lead.restore");
  assert.deepEqual(operationFor({ type: "ARCHIVE_LEAD", id: "lead-1" }, before, store).payload, { id: "lead-1" });
  const edit = operationFor({ type: "EDIT_NOTE", leadId: "lead-1", noteId: "n1", text: " Better " }, before, store);
  assert.deepEqual([edit.kind, edit.payload], ["note.edit", { id: "n1", body: "Better" }]);
  const removal = operationFor({ type: "DELETE_NOTE", leadId: "lead-1", noteId: "n1" }, before, store);
  assert.deepEqual([removal.kind, removal.online], ["note.delete", true]);
  const back = operationFor({ type: "RESTORE_NOTE", leadId: "lead-1", note: { id: "n1", text: "Open to an offer", visibility: "internal" } }, before, store);
  assert.deepEqual([back.kind, back.payload.id, back.payload.body], ["note.add", "n1", "Open to an offer"]);
});

test("a device holding a window of a big workspace does not take in what hangs off leads it does not hold", () => {
  const store = storeFromSnapshot({ cursor: 1, access_revision: 1, leads: [serverLead], leads_total: 400000, project_counts: { p1: 400000 } });
  assert.equal(store.leadsTotal, 400000);
  const next = applyChanges(store, [
    { entity: "note", id: "n-held", op: "upsert", record: { id: "n-held", lead_id: "lead-1" } },
    { entity: "note", id: "n-away", op: "upsert", record: { id: "n-away", lead_id: "lead-elsewhere" } },
  ]);
  assert.ok(next.notes["n-held"]);
  assert.equal(next.notes["n-away"], undefined);
  assert.equal(collectionsFromStore(store).datasets.length, 0);
  assert.equal(collectionsFromStore(store).leadsTotal, 400000);
});

test("a source list whose leads have no phone number and no email is marked as a useless list", () => {
  const store = storeFromSnapshot({ cursor: 1, access_revision: 1, leads: [], leads_total: 3, project_counts: { good: 2, none: 5 }, project_contactable: { good: 2, none: 0 }, projects: [] });
  store.projects = [{ id: "good", name: "Good" }, { id: "none", name: "None" }, { id: "empty", name: "Empty" }];
  const lists = collectionsFromStore(store).datasets;
  const status = id => lists.find(list => list.id === id).status;
  assert.equal(status("good"), "Checked");
  assert.equal(status("none"), "Useless list");
  assert.equal(status("empty"), "Empty");
  // A server that does not send the numbers yet leaves lists unmarked.
  const old = storeFromSnapshot({ cursor: 1, access_revision: 1, leads: [], project_counts: { none: 5 } });
  old.projects = [{ id: "none", name: "None" }];
  assert.equal(collectionsFromStore(old).datasets[0].status, "Checked");
});

test("the first load of the records shows the first leads at once and each later page as it arrives", async () => {
  const lead = n => ({ ...serverLead, id: `lead-${n}`, name: `Lead ${n}` });
  const pages = [
    { ...snapshot, leads: [lead(1), lead(2)], leads_total: 5, next: "page-2" },
    { leads: [lead(3), lead(4)], next: "page-3" },
    { leads: [lead(5)], next: "" },
  ];
  const asked = [];
  const api = {
    snapshot: async page => {
      asked.push(page);
      return pages[asked.length - 1];
    },
    push: async () => ({ results: [] }),
    pull: async () => ({ cursor: 10, changes: [], more: false }),
  };
  const shown = [];
  const vault = new MemoryVault();
  const engine = new SyncEngine({ vault, api, socket: false, onChange: change => shown.push([change.store ? Object.keys(change.store.leads).length : 0, change.progress]) });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  assert.deepEqual(asked.map(page => page.after || null), [null, "page-2", "page-3"]);
  assert.equal(Object.keys(engine.store.leads).length, 5);
  assert.equal(engine.store.partial, undefined, "the copy is whole once the last page is in");
  assert.equal((await vault.get("store")).partial, undefined);
  // Two leads were on the screen before the third arrived, and the screen was told how far it had got.
  assert.ok(shown.some(([count, progress]) => count === 2 && progress?.loaded === 2 && progress.total === 5));
  assert.ok(shown.some(([count, progress]) => count === 4 && progress?.loaded === 4));
  assert.equal(engine.progress, null);
  engine.stop();
});

test("a copy whose first load was cut short is thrown away and taken again", async () => {
  const vault = new MemoryVault();
  await vault.put("store", { organizationId: "o", cursor: 1, partial: true, leads: { half: { id: "half" } } });
  let taken = 0;
  const api = { snapshot: async () => (taken++, { ...snapshot, leads: [] }), push: async () => ({ results: [] }), pull: async () => ({ cursor: 10, changes: [], more: false }) };
  const engine = new SyncEngine({ vault, api, socket: false });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  await engine.sync();
  assert.equal(taken, 1);
  assert.deepEqual(Object.keys(engine.store.leads), []);
  engine.stop();
});

const past = () => new Date(Date.now() - 3 * 86400000).toISOString();
const soon = () => new Date(Date.now() + 86400000).toISOString();
const held = () => ({ organizationId: "o", cursor: 5, accessRevision: 2, leaseExpiresAt: past(), leads: { "lead-a": { id: "lead-a", name: "A" } }, tasks: {}, notes: {}, calls: {}, deals: {}, handoffs: {} });

test("a copy kept from the last session is brought up to date with only what changed, even after its day has passed", async () => {
  const vault = new MemoryVault();
  await vault.put("store", held());
  let snapshots = 0;
  const api = {
    snapshot: async () => (snapshots++, { ...snapshot, leads: [] }),
    push: async () => ({ results: [] }),
    pull: async cursor => (cursor === 5
      ? { cursor: 9, changes: [{ entity: "lead", id: "lead-b", op: "upsert", record: { id: "lead-b", name: "B" } }], more: false, access_revision: 2, offline_lease_expires_at: soon() }
      : { cursor, changes: [], more: false, access_revision: 2, offline_lease_expires_at: soon() }),
  };
  const shown = [];
  const engine = new SyncEngine({ vault, api, socket: false, onChange: change => shown.push(change.store ? Object.keys(change.store.leads).length : null) });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  assert.equal(shown[0], null, "the old records are not shown before the server has confirmed the person's access");
  await engine.sync();
  assert.equal(snapshots, 0, "nothing was downloaded again");
  assert.deepEqual(Object.keys(engine.store.leads).sort(), ["lead-a", "lead-b"]);
  assert.ok(new Date(engine.store.leaseExpiresAt) > new Date(), "the day starts again once the server has said yes");
  assert.ok(new Date((await vault.get("store")).leaseExpiresAt) > new Date());
  engine.stop();
});

test("a kept copy is dropped and the records taken again when the person's access has changed", async () => {
  const vault = new MemoryVault();
  await vault.put("store", held());
  let snapshots = 0;
  const api = {
    snapshot: async () => (snapshots++, { ...snapshot, leads: [] }),
    push: async () => ({ results: [] }),
    pull: async cursor => (cursor === 5 ? { reset: true, access_revision: 3 } : { cursor, changes: [], more: false }),
  };
  const engine = new SyncEngine({ vault, api, socket: false });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  await engine.sync();
  assert.equal(snapshots, 1);
  assert.deepEqual(Object.keys(engine.store.leads), [], "what the person could see before is gone");
  engine.stop();
});

test("a kept copy survives a connection that drops while it is being renewed", async () => {
  const vault = new MemoryVault();
  await vault.put("store", held());
  let online = false;
  const api = {
    snapshot: async () => ({ ...snapshot, leads: [] }),
    push: async () => ({ results: [] }),
    pull: async cursor => {
      if (!online) throw Object.assign(new Error("offline"), { code: "offline" });
      return { cursor: cursor + 1, changes: [], more: false, access_revision: 2, offline_lease_expires_at: soon() };
    },
  };
  const engine = new SyncEngine({ vault, api, socket: false });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  await engine.sync();
  assert.equal(engine.store, null, "still sealed while the server cannot be asked");
  online = true;
  engine.reachable = true;
  await engine.sync();
  assert.deepEqual(Object.keys(engine.store.leads), ["lead-a"], "the copy from the last session came back without a new download");
  engine.stop();
});

test("every pull renews the offline permission, so a copy in daily use never runs out", async () => {
  const vault = new MemoryVault();
  await vault.put("store", { ...held(), leaseExpiresAt: new Date(Date.now() + 60000).toISOString() });
  const api = { snapshot: async () => snapshot, push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 2, offline_lease_expires_at: soon() }) };
  const engine = new SyncEngine({ vault, api, socket: false });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  await engine.sync();
  assert.ok(new Date(engine.store.leaseExpiresAt) - Date.now() > 20 * 3600000);
  engine.stop();
});

test("the overview counts every lead of a big workspace from the server's counts, not from the window this device holds", async () => {
  const { leadCounts } = await import("../src/model.ts");
  const state = { ...seedState(), remote: {}, role: "owner" };
  const held = state.leads.length;
  const big = { ...state, leadsTotal: held + 1000, stageCounts: { New: held + 990, Qualified: 7, Closed: 3 }, unassignedCount: 500, ownedCounts: {} };
  const counts = leadCounts(big);
  assert.equal(counts.partial, true);
  assert.equal(counts.total, held + 1000);
  assert.equal(counts.active, held + 997);
  assert.equal(counts.stage("Qualified"), 7);
  assert.equal(counts.unassigned, 500);
  // With the whole workspace on this device, the leads at hand are counted.
  assert.equal(leadCounts({ ...state, leadsTotal: held }).partial, false);
});

test("a real Skip Tracing check's verdicts reach the server, and Do not call marks the lead do-not-call there (DAT-09)", async () => {
  const store = storeFromSnapshot(snapshot, { directory });
  const before = { ...seedState(), online: true, ...collectionsFromStore(store), threads: [] };
  const owner = { ...before, role: "owner" };
  // Before, CHECK only changed this device: the server, and so the dialer, never learned a lead was do-not-call.
  assert.equal(LOCAL_ONLY.has("CHECK"), false);
  const visible = new Set(["lead-1"]);
  const [op, ...more] = checkOperations({ type: "CHECK", id: "p1", verdicts: { "lead-1": "Do not call" } }, before, visible);
  assert.equal(more.length, 0);
  assert.equal(op.kind, "lead.verdict");
  assert.deepEqual(op.payload, { id: "lead-1", verdict: "Do not call", base: "Unverified" });
  assert.deepEqual(op.action, { type: "CHECK", id: "p1", verdicts: { "lead-1": "Do not call" }, quiet: true });
  // Nothing for a demo check, an unchanged verdict, a lead out of view or of another list.
  assert.deepEqual(checkOperations({ type: "CHECK", id: "p1", verdicts: null }, before, visible), []);
  assert.deepEqual(checkOperations({ type: "CHECK", id: "p1", verdicts: { "lead-1": "Unverified" } }, before, visible), []);
  assert.deepEqual(checkOperations({ type: "CHECK", id: "p1", verdicts: { "lead-1": "Do not call" } }, before, new Set()), []);
  assert.deepEqual(checkOperations({ type: "CHECK", id: "p2", verdicts: { "lead-1": "Do not call" } }, before, visible), []);
  // A lead already do-not-call keeps it, whatever the check says.
  const blocked = { ...before, leads: before.leads.map(lead => ({ ...lead, verdict: "Do not call" })) };
  assert.deepEqual(checkOperations({ type: "CHECK", id: "p1", verdicts: { "lead-1": "Ready to call" } }, blocked, visible), []);

  // Saving goes through the queue: each verdict is queued, and only for someone allowed to check lists.
  const queued = [];
  const check = { type: "CHECK", id: "p1", verdicts: { "lead-1": "Ready to call" } };
  const withList = state => ({ ...state, datasets: [...state.datasets, { id: "p1", name: "Owners", status: "New" }] });
  assert.equal(await sendCheck(check, withList(owner), async item => queued.push(item)), true);
  assert.deepEqual(queued.map(item => [item.kind, item.payload.verdict, item.label]), [["lead.verdict", "Ready to call", "Skip Tracing verdict · Sarah Johnson"]]);
  queued.length = 0;
  assert.equal(await sendCheck(check, withList({ ...before, role: "caller" }), async item => queued.push(item)), false);
  assert.equal(queued.length, 0, "a role that may not check lists queues nothing");
  await assert.rejects(sendCheck(check, withList(owner), async () => { throw new Error("storage full"); }), /storage full/);
  // A verdict replayed after a sync adds no activity of its own.
  const once = reducer(withList(owner), check);
  assert.equal(reducer(once, { ...check, quiet: true }).activities.length, once.activities.length);
});

test("records are translated again only when they changed: a big workspace stays quick while it loads", () => {
  const call = (id, lead, at) => ({ id, lead_id: lead, occurred_at: at, agent_id: "u-maya", outcome: "Reached" });
  const note = (id, lead) => ({ id, lead_id: lead, occurred_at: "2026-10-02T09:00:00Z", author_id: "u-maya", author_label: "Maya Chen", body: id, visibility: "internal" });
  const other = { ...serverLead, id: "lead-2", name: "Ben Ode" };
  const store = {
    directory, teams: [], projects: [],
    leads: { "lead-1": serverLead, "lead-2": other },
    calls: { late: call("late", "lead-1", "2026-10-03T09:00:00Z"), early: call("early", "lead-1", "2026-10-01T09:00:00Z"), theirs: call("theirs", "lead-2", "2026-10-02T09:00:00Z") },
    notes: { n1: note("n1", "lead-2") },
  };
  const first = collectionsFromStore(store);
  assert.deepEqual(first.leads.map(lead => lead.id), ["lead-2", "lead-1"], "by name");
  assert.deepEqual(first.leads[1].calls.map(item => item.id), ["early", "late"], "each lead has its own calls, oldest first");
  assert.deepEqual(first.leads[0].notes.map(item => item.id), ["n1"]);
  assert.deepEqual(first.activities.map(item => item.id).slice(0, 1), ["call-late"], "newest first");
  assert.equal(collectionsFromStore(store), first, "a sync that changed nothing leaves every list as it was");

  const called = collectionsFromStore({ ...store, calls: { ...store.calls, next: call("next", "lead-1", "2026-10-04T09:00:00Z") } });
  assert.equal(called.leads[0], first.leads[0], "the lead nothing happened to is the same one");
  assert.deepEqual(called.leads[1].calls.map(item => item.id), ["early", "late", "next"]);

  const renamed = collectionsFromStore({ ...store, leads: { ...store.leads, "lead-1": { ...serverLead, stage: "Qualified" } } });
  assert.equal(renamed.leads[1].stage, "Qualified");
  const people = collectionsFromStore({ ...store, directory: [{ id: "u-maya", name: "Maya Stone" }] });
  assert.equal(people.leads[1].assignee, "Maya Stone", "a new name in the team is shown on leads that did not change");
});

test("records asked for while the workspace opens are used once, and asked for again if that failed", async () => {
  const snap = id => ({ cursor: 1, access_revision: 1, leads: [{ ...serverLead, id }], tasks: [], notes: [], calls: [], deals: [], handoffs: [] });
  let asked = 0;
  const api = { snapshot: async () => (asked++, snap("later")), push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 1 }) };
  const open = async firstPage => {
    const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false, firstPage });
    await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
    await engine.sync();
    return engine;
  };
  const early = await open(Promise.resolve(snap("early")));
  assert.deepEqual([Object.keys(early.store.leads), asked], [["early"], 0]);
  await early.reloadEverything();
  assert.deepEqual([Object.keys(early.store.leads), asked], [["later"], 1], "a later load never reuses it");
  early.stop();
  const failed = Promise.reject(new Error("offline"));
  failed.catch(() => {});
  const again = await open(failed);
  assert.deepEqual([Object.keys(again.store.leads), asked], [["later"], 2]);
  again.stop();
});

const overviewAnswer = (id, extra = {}) => ({ team_id: "", leads: { total: 9000, active: 8000, stages: { New: 8000 }, verdicts: {} }, needs: { total: 40, tasks: [], callbacks: [id], handoffs: [] }, tasks_open: 3, upcoming: [], next_lead: id,
  records: { leads: [{ ...serverLead, id }], tasks: [], notes: [], calls: [], deals: [], handoffs: [] }, ...extra });
const wholeSnapshot = ids => ({ cursor: 1, access_revision: 1, leads: ids.map(id => ({ ...serverLead, id })), tasks: [], notes: [], calls: [], deals: [], handoffs: [] });

test("the Overview shows from its own answer before the records arrive, and what it names stays held after", async () => {
  let arrive;
  const seen = [];
  const api = { snapshot: () => new Promise(resolve => { arrive = resolve; }), overview: async () => overviewAnswer("far"), push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 1 }) };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false, firstOverview: { team: "", answer: Promise.resolve(overviewAnswer("far")) }, onChange: snapshot => seen.push(syncAction(snapshot, "Maya")) });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await new Promise(resolve => setTimeout(resolve));
  const early = seen.at(-1);
  assert.equal(early.loading, true, "the other pages still wait for their records");
  assert.equal(early.overview.leads.total, 9000);
  assert.deepEqual(early.collections.leads.map(lead => [lead.id, lead.assignee]), [["far", "Maya Chen"]]);
  arrive(wholeSnapshot(["near"]));
  await engine.running;
  assert.deepEqual(seen.at(-1).collections.leads.map(lead => lead.id).sort(), ["far", "near"], "a lead outside the window can still be opened");
  assert.equal(seen.at(-1).loading, false);
  engine.stop();
});

test("the Overview is asked for again only when something changed, and forgotten when access changes", async () => {
  let asked = 0;
  let changes = [];
  let reset = false;
  const api = {
    snapshot: async () => wholeSnapshot(["near"]),
    overview: async () => (asked++, overviewAnswer("far")),
    push: async () => ({ results: [] }),
    pull: async cursor => (reset ? { reset: true, access_revision: 2 } : { cursor, changes, more: false, access_revision: 1 }),
  };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  await engine.loadOverview({ day: "2026-12-14" });
  await engine.loadOverview({ day: "2026-12-14" });
  assert.equal(asked, 1, "nothing changed");
  changes = [{ entity: "lead", id: "near", op: "upsert", record: { ...serverLead, id: "near", stage: "Closed" } }];
  await engine.sync();
  engine.overviewAt = 0; // the pause between two requests is over
  await engine.loadOverview({ day: "2026-12-14" });
  assert.equal(asked, 2, "a record changed");
  changes = [];
  await engine.loadOverview({ day: "2026-12-15" });
  assert.equal(asked, 3, "a new day");
  await engine.loadOverview({ day: "2026-12-15", team: "t1" });
  assert.equal(asked, 4, "another team");
  reset = true;
  await engine.sync();
  assert.equal(engine.overview, null);
  assert.deepEqual(Object.keys(engine.store.leads), ["near"], "what the old answer named is gone with it");
  engine.stop();
});

test("a server that cannot answer the Overview leaves the page with the records at hand", async () => {
  const api = { snapshot: async () => wholeSnapshot(["near"]), overview: async () => { throw new Error("not found"); }, push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 1 }) };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  await engine.loadOverview({ day: "2026-12-14" });
  assert.equal(engine.overview, null);
  assert.deepEqual(Object.keys(engine.store.leads), ["near"]);
  assert.equal(engine.error, "");
  engine.stop();
});

const taskOf = (id, lead) => ({ id, title: id, lead_id: lead, assignee_id: null, due_at: "2026-12-14T10:00:00Z", priority: "Normal", type: "Callback" });
const tasksAnswer = (total, ...tasks) => ({ total, sent: tasks.length, records: { tasks, leads: tasks.map(task => ({ ...serverLead, id: task.lead_id })) } });

test("a page asks for what it shows once, holds the records it names, and asks again only when something changed", async () => {
  const asked = [];
  let changes = [];
  let reset = false;
  let last = null;
  const api = {
    snapshot: async () => wholeSnapshot(["near"]),
    page: async key => (asked.push(key), tasksAnswer(900, taskOf("far-task", "far"))),
    push: async () => ({ results: [] }),
    pull: async cursor => (reset ? { reset: true, access_revision: 2 } : { cursor, changes, more: false, access_revision: 1 }),
  };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false, onChange: snapshot => (last = syncAction(snapshot, "Maya")) });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  const open = { status: "open", q: "", rows: 200 };
  await Promise.all([engine.loadPage("tasks", open), engine.loadPage("tasks", open)]);
  await engine.loadPage("tasks", { rows: 200, status: "open" });
  assert.deepEqual(asked, ["tasks?rows=200&status=open"], "the same ask goes out once");
  assert.equal(last.pages["tasks?rows=200&status=open"].total, 900);
  assert.deepEqual(last.collections.tasks.map(task => task.id), ["far-task"]);
  assert.deepEqual(last.collections.leads.map(lead => lead.id).sort(), ["far", "near"], "with its lead, outside the records taken at the start");

  await engine.loadPage("tasks", { status: "done", rows: 200 });
  await engine.loadPage("tasks", open);
  assert.equal(asked.length, 2, "going back shows what is held");

  changes = [{ entity: "task", id: "far-task", op: "upsert", record: { ...taskOf("far-task", "far"), title: "Renamed" } }];
  await engine.sync();
  assert.equal(last.collections.tasks[0].title, "Renamed", "what a page brought is kept up to date like the rest");
  await engine.loadPage("tasks", open);
  assert.equal(asked.length, 2, "not more often than every few seconds");
  for (const ask of engine.pageAsks.values()) ask.at = 0;
  await engine.loadPage("tasks", open);
  assert.equal(asked.length, 3, "a record changed");

  reset = true;
  await engine.sync();
  assert.deepEqual([last.pages, last.collections.tasks], [{}, []], "nothing of it is left when access changes");
  engine.stop();
});

test("an answer that arrives after access changed is dropped, and a server that cannot answer leaves the records at hand", async () => {
  let arrive;
  let reset = false;
  const api = {
    snapshot: async () => wholeSnapshot(["near"]),
    page: () => new Promise((resolve, reject) => { arrive = { resolve, reject }; }),
    push: async () => ({ results: [] }),
    pull: async cursor => (reset ? { reset: true, access_revision: 2 } : { cursor, changes: [], more: false, access_revision: 1 }),
  };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  const late = engine.loadPage("tasks", {});
  reset = true;
  await engine.sync();
  reset = false;
  arrive.resolve(tasksAnswer(1, taskOf("far-task", "far")));
  await late;
  assert.deepEqual([engine.pages, Object.keys(engine.store.leads)], [{}, ["near"]]);

  const refused = engine.loadPage("tasks", {});
  arrive.reject(new Error("offline"));
  await refused;
  assert.deepEqual([engine.pages["tasks?"], Object.keys(engine.store.leads), engine.error], [null, ["near"], ""]);
  engine.stop();
});

test("the menu's counts and the page on screen are both asked for again when records change", async () => {
  const asked = [];
  let changes = [];
  const api = { snapshot: async () => wholeSnapshot(["near"]), page: async key => (asked.push(key), tasksAnswer(0)), push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes, more: false, access_revision: 1 }) };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  await Promise.all([engine.loadPage("menu"), engine.loadPage("handoffs")]);
  changes = [{ entity: "task", id: "t", op: "upsert", record: taskOf("t", "near") }];
  await engine.sync();
  for (const ask of engine.pageAsks.values()) ask.at = Date.now() - 4_980; // the few seconds are nearly over
  await Promise.all([engine.loadPage("menu"), engine.loadPage("handoffs")]);
  assert.equal(asked.length, 2, "not yet");
  await new Promise(resolve => setTimeout(resolve, 80));
  assert.deepEqual(asked.slice(2).sort(), ["handoffs?", "menu?"], "neither puts the other off");
  engine.stop();
});

test("only the latest pages' answers are kept", async () => {
  const api = { snapshot: async () => wholeSnapshot(["near"]), page: async () => tasksAnswer(0), push: async () => ({ results: [] }), pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 1 }) };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory, teams: [], projects: [] });
  await engine.sync();
  for (let n = 0; n < 40; n++) await engine.loadPage("tasks", { q: "term " + n });
  const held = Object.keys(engine.pages);
  assert.deepEqual([held.length, held.at(-1)], [30, "tasks?q=term%2039"]);
  engine.stop();
});
