import assert from "node:assert/strict";
import test from "node:test";
import { readdirSync, readFileSync } from "node:fs";
import { findInStaffLists } from "../src/staff-search.ts";
import { staffPlaces } from "../src/staff-places.ts";
import { DAILY, EVERYONE, MANAGEMENT } from "../src/staff-layout.ts";

const lists = {
  agencies: [{ org_id: "a1", name: "Sky Homes", owner_name: "Blue Nabil", owner_email: "blue@example.com" }, { org_id: "a2", name: "Blue Door Homes", owner_name: "Rana", owner_email: "rana@example.com" }],
  members: [{ id: "m1", name: "", email: "sam@example.com" }],
  staff: [{ name: "Magdy", email: "magdy@example.com", role: "cofounder" }, { name: "Account not found in auth", role: "tester" }],
  invitations: [{ id: "i1", email: "", card_name: "", role: "tester" }],
  chats: [{ id: "c1", subject: "Calls drop", status: "closed" }],
  work: [{ id: "w1", kind: "traceback", title: "Who called 555-0100", org_name: "Sky Homes" }],
  articles: [{ slug: "import", title: "Importing a list", topic: "Leads" }],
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

test("every page in the bars is found by its name, and the owner's controls by the words people use", () => {
  const places = staffPlaces(true);
  const first = query => findInStaffLists(lists, query, places)[0];
  for (const view of [...DAILY, ...EVERYONE, ...MANAGEMENT]) {
    const page = places.find(place => place.view === view && !place.part.length && !place.work);
    assert.equal(first(page.title).place.view, view, page.title);
  }
  for (const query of ["captions", "live caption", "voicemail", "voice mail detection", "Voicemail detection"]) assert.deepEqual([first(query)?.place?.view, first(query)?.place?.part[0]], ["operations", "Captions and voicemail"], query);
  assert.equal(first("traceback").place.work, "traceback");
  assert.equal(first("555-0100").kindKey, "traceback");
  assert.equal(first("importing a list").kind, "article");
});

test("staff who do not manage are not offered what only the management has", () => {
  const places = staffPlaces(false);
  assert.ok(places.length > 10);
  assert.ok(places.every(place => !MANAGEMENT.includes(place.view) && place.title !== "Approvals" && place.title !== "Give or change a role"));
});

test("each part is still called that somewhere on the pages", () => {
  const pages = readdirSync(new URL("../src", import.meta.url)).filter(name => name.endsWith(".tsx")).map(name => readFileSync(new URL(`../src/${name}`, import.meta.url), "utf8")).join("\n");
  for (const place of staffPlaces(true)) for (const part of place.part) {
    if (part === "Invite someone to the management") continue; // put together from two pieces
    assert.ok([`"${part}`, `>${part}`, `\`${part}`].some(text => pages.includes(text)), `${place.view}: ${part}`);
  }
});
