import assert from "node:assert/strict";
import { test } from "node:test";
import { CALL_OUTCOMES, ROLES, seedState, today } from "../src/data.ts";
import { nextCall } from "../src/model.ts";
import { remoteReducer } from "../src/remote/session.ts";
import { applyIdentity, roleKey } from "../src/remote/translate.ts";
import { outcomeHelp, recallDaysFor, roleKeyFrom, roleMay, roleName, roleProblem, sizeWords, zoneOptions } from "../src/workspace-settings.ts";

const outcome = label => CALL_OUTCOMES.find(item => item.label === label);

test("a missed call is tried again in the agency's own number of days", () => {
  const lead = { callback: "09:15" };
  const days = at => Math.round((Date.parse(at.slice(0, 10)) - Date.parse(today())) / 86_400_000);
  assert.equal(days(nextCall(lead, outcome("Voicemail"), "")), 1);
  for (const label of ["Voicemail", "Not available", "Dead call"]) assert.equal(days(nextCall(lead, outcome(label), "", 5)), 5, label);
  assert.equal(nextCall(lead, outcome("Voicemail"), "", 0), "", "the rule is off");
  assert.equal(days(nextCall(lead, outcome("Not interested"), "", 0)), 90, "someone who answered keeps their own time");
  assert.equal(recallDaysFor(outcome("Wrong number"), 5), 0);
  assert.equal(outcomeHelp(outcome("Voicemail")), "Try again tomorrow");
  assert.equal(outcomeHelp(outcome("Voicemail"), 3), "Try again in 3 days");
  assert.equal(outcomeHelp(outcome("Not available"), 0), "No next try is planned");
  assert.equal(outcomeHelp(outcome("Dead call"), 2), "Silence or dropped; not a bad number · Try again in 2 days");
  assert.equal(outcomeHelp(outcome("Not interested"), 2), "Try again in three months");
});

test("an agency's own role opens the pages of what it may do", () => {
  assert.equal(roleKey(["caller"], ["edit", "call"]), "caller");
  assert.equal(roleKey(["admin"], ["edit", "assign", "admin"]), "owner", "an admin works every lead");
  assert.equal(roleKey(["admin"], ["admin"]), "admin");
  assert.equal(roleKey(["senior_closer"], ["edit", "accept", "call"]), "closer");
  assert.equal(roleKey(["list_keeper"], ["import", "review"]), "researcher");
  assert.equal(roleKey(["caller", "dispatcher"], ["edit", "call", "assign"]), "manager");
  assert.equal(roleKey(["closer", "exporter"], ["edit", "call", "export"]), "closer", "the broader of the two");
  const pages = [...ROLES.caller.pages];
  const me = { user: { name: "Bob" }, roles: ["caller", "list_keeper"], capabilities: ["edit", "call", "import", "review"], scopes: ["organization", "own"] };
  assert.equal(applyIdentity(me), "caller");
  assert.ok(["lists", "skip", "calls"].every(page => ROLES.caller.pages.includes(page)));
  assert.equal(ROLES.caller.scope, "Organization records");
  // The next workspace, where they are only a caller, starts from the standard pages again.
  applyIdentity({ ...me, roles: ["caller"], capabilities: ["edit", "call"], scopes: ["own"] });
  assert.deepEqual(ROLES.caller.pages, pages);
  assert.equal(ROLES.caller.scope, "My assigned leads");
});

test("a new role needs a name of its own and something to do", () => {
  assert.equal(roleKeyFrom("  Senior Closer! "), "senior_closer");
  assert.equal(roleKeyFrom("2nd línea"), "nd_linea");
  assert.equal(roleKeyFrom("مدير"), "");
  assert.equal(roleKeyFrom("a".repeat(39) + " b"), "a".repeat(39));
  assert.equal(roleName("senior_closer"), "Senior closer");
  assert.equal(roleName("manager"), "Team lead");
  assert.match(roleProblem("مدير", ["call"], []), /English letters/);
  assert.match(roleProblem("Caller", ["call"], []), /already/);
  assert.match(roleProblem("Senior closer", ["call"], ["senior_closer"]), /already/);
  assert.match(roleProblem("Senior closer", [], []), /at least one/);
  assert.equal(roleProblem("Senior closer", ["call"], ["caller"]), "");
  assert.equal(roleMay({ capabilities: ["rules", "call"], scope: "team" }, "rules"), false, "the rules are the whole agency's");
  assert.equal(roleMay({ capabilities: ["rules", "call"], scope: "team" }, "call"), true);
  assert.equal(roleMay({ capabilities: ["rules"], scope: "organization" }, "rules"), true);
});

test("the time zones start with the United States and always hold the current one", () => {
  const zones = zoneOptions("Africa/Cairo", new Date("2026-12-29T12:00:00Z"));
  assert.equal(zones[0].label, "Eastern (New York) · 07:00");
  assert.equal(zones.find(zone => zone.id === "Africa/Cairo").label, "Africa/Cairo · 14:00");
  assert.equal(new Set(zones.map(zone => zone.id)).size, zones.length);
  assert.ok(zones.some(zone => zone.id === "UTC"));
  assert.ok(!zoneOptions("Mars/Olympus").some(zone => zone.id === "Mars/Olympus"), "a zone no browser knows is left out");
});

test("what is saved in Settings shows at once, for this workspace only", () => {
  const start = remoteReducer(seedState(), { type: "REMOTE_START", role: "owner", remote: { user: { id: "u", name: "Ann" }, capabilities: ["admin"], organization: "Old", organizationId: "o1", timezone: "UTC", missedCallDays: 1,
    organizations: [{ id: "o1", name: "Old", timezone: "UTC", missed_call_days: 1 }, { id: "o2", name: "Other", timezone: "UTC", missed_call_days: 1 }] } });
  assert.equal(start.settings.missedCallDays, 1);
  const saved = remoteReducer(start, { type: "REMOTE_WORKSPACE", settings: { workspace: "New", timezone: "America/Chicago" } });
  assert.deepEqual([saved.settings.workspace, saved.settings.timezone, saved.settings.missedCallDays, saved.remote.organization], ["New", "America/Chicago", 1, "New"]);
  assert.deepEqual(saved.remote.organizations.map(item => item.name), ["New", "Other"]);
  assert.equal(remoteReducer(saved, { type: "REMOTE_WORKSPACE", settings: { missedCallDays: 0 } }).settings.missedCallDays, 0);
});

test("storage reads in the unit people use", () => {
  assert.deepEqual([0, 1000, 12 * 2 ** 20, 1.5 * 2 ** 30, 2 ** 31].map(sizeWords), ["0 MB", "Under 1 MB", "12 MB", "1.5 GB", "2 GB"]);
});
