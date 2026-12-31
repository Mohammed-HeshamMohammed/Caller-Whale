import test from "node:test";
import assert from "node:assert/strict";
import { changeText, historyItems, withChanges } from "../src/lead-history.ts";

const people = { a: "Adam Admin", c: "Clara Closer" };
const nameOf = id => people[id] || "a former member";
const event = (entity, action, was = {}, now = {}, changed = []) => ({ id: 1, at: "2026-12-30T10:00:00Z", actor_id: "a", actor: "Adam Admin", entity, action, was, now, changed });

test("each change is told in words", () => {
  for (const [said, ...parts] of [
    ["Stage changed from New to Contacted", "lead", "lead.stage_changed", { stage: "New" }, { stage: "Contacted" }],
    ["Given to Clara Closer, before with Adam Admin", "lead", "lead.assigned", { assignee_id: "a" }, { assignee_id: "c" }],
    ["Given to Clara Closer", "lead", "lead.assigned", { assignee_id: null }, { assignee_id: "c" }],
    ["Taken back from a former member", "lead", "lead.assigned", { assignee_id: "gone" }, { assignee_id: null }],
    ["Marked do not call", "lead", "lead.updated", { do_not_call: false }, { do_not_call: true }],
    ["Brought back from the archive", "lead", "lead.restored", { archived_at: "2026-12-01T00:00:00Z" }, { archived_at: null }],
    ["Stage changed from New to Closed. Changed the phone, property value", "lead", "lead.updated", { stage: "New" }, { stage: "Closed" }, ["phone", "value_amount", "next_action_tz"]],
    // A new lead's values are all new: only that it was added is said.
    ["Added this lead", "lead", "lead.created", { stage: null }, { stage: "New", assignee_id: "a" }],
    ["Opened a deal: $120,000, Qualified", "deal", "deal.created", {}, { stage: "Qualified", amount: 120000, currency: "USD" }],
    ["Opened a deal: no offer yet, Qualified", "deal", "deal.created", {}, { stage: "Qualified", amount: null }],
    ["Deal moved from Negotiation to Closed lost (Price)", "deal", "deal.stage_changed", { stage: "Negotiation", outcome_reason: "" }, { stage: "Closed lost", outcome_reason: "Price" }],
    ["Offer changed from nothing to $5,000. Expected fee changed from $10 to $20", "deal", "deal.updated", { amount: null, fee: 10 }, { amount: 5000, fee: 20 }],
    ["Target close date set to Jan 31, 2027", "deal", "deal.updated", { close_date: null }, { close_date: "2027-01-31" }],
    // Showing a deal to the client says nothing about its price, also in events written with empty fields before that was corrected.
    ["Changed whether the client sees this deal", "deal", "deal.shared_with_client", {}, { stage: null, amount: null, fee: null, currency: null, close_date: null }],
    ["Asked Clara Closer to take this lead", "handoff", "handoff.requested", {}, { to_user: "c", from_user: "a", status: "Requested" }],
    ["Declined the handoff", "handoff", "handoff.declined", { status: "Requested" }, { status: "Declined" }],
    // Nothing a person would look for: it is left out.
    ["", "lead", "lead.updated", {}, {}, ["next_action_tz"]],
  ]) assert.equal(changeText(event(...parts), nameOf), said);
});

test("the changes stand among the calls and notes by when they happened", () => {
  const changes = historyItems("l1", [{ ...event("lead", "lead.stage_changed", { stage: "New" }, { stage: "Contacted" }), id: 7 }, { ...event("lead", "lead.updated", {}, {}), id: 6 }], nameOf);
  assert.deepEqual(changes.map(item => [item.id, item.leadId, item.actor, item.kind]), [["change-7", "l1", "Adam Admin", "Lead"]]);
  const calls = [{ id: "call-2", occurredAt: "2026-12-30T13:00:00+02:00" }, { id: "note-1", occurredAt: "2026-12-30T09:00:00Z" }];
  assert.deepEqual(withChanges(calls, changes).map(item => item.id), ["call-2", "change-7", "note-1"]);
  assert.equal(withChanges(calls, []), calls); // the demo's own order stays as it is
});
