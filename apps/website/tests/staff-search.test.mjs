import assert from "node:assert/strict";
import test from "node:test";
import { findInStaffLists } from "../src/staff-search.ts";

const lists = {
  agencies: [{ org_id: "a1", name: "Sky Homes", owner_name: "Blue Nabil", owner_email: "blue@example.com" }, { org_id: "a2", name: "Blue Door Homes", owner_name: "Rana", owner_email: "rana@example.com" }],
  members: [{ id: "m1", name: "", email: "sam@example.com" }],
  staff: [{ name: "Magdy", email: "magdy@example.com", role: "cofounder" }, { name: "Account not found in auth", role: "tester" }],
  invitations: [{ id: "i1", email: "", card_name: "", role: "tester" }],
  chats: [{ id: "c1", subject: "Calls drop", status: "closed" }],
};

test("every typed word has to match, and a title that starts with them comes first", () => {
  assert.deepEqual(findInStaffLists(lists, "blue").map(found => found.id), ["a2", "a1"]);
  assert.deepEqual(findInStaffLists(lists, "homes rana").map(found => found.id), ["a2"]);
  assert.deepEqual(findInStaffLists(lists, "  "), []);
});

test("each kind is found and says what it is", () => {
  assert.equal(findInStaffLists(lists, "sam@")[0].kind, "person");
  assert.equal(findInStaffLists(lists, "magdy")[0].kind, "staff");
  assert.equal(findInStaffLists(lists, "open link")[0].kind, "invitation");
  assert.equal(findInStaffLists(lists, "calls drop")[0].kindName, "Closed conversation");
  assert.deepEqual(findInStaffLists(lists, "account not found"), []);
});
