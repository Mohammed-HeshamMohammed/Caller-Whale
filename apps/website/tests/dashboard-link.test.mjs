import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { audienceOf, runs, sectionsFor } from "../src/dashboard-link.ts";

const me = { id: "u1", email: "a@b.example", name: "A" };
const space = (org_id, roles, business_owner = false) => ({ org_id, roles, business_owner });
const viewer = (platform_role, ...workspaces) => ({ me, access: { platform_role, workspaces } });

test("each person gets the screens of their own dashboard", () => {
  assert.equal(audienceOf({ me: null, access: null }), "visitor");
  assert.equal(audienceOf({ me: { ...me, mfa_enrolled: true, mfa_passed: false }, access: null }), "visitor", "not in until the second step is done");
  assert.equal(audienceOf({ me, access: null }), "member");
  assert.equal(audienceOf(viewer("", space("a", ["caller"]))), "member");
  assert.equal(audienceOf(viewer("", space("a", ["manager"]))), "lead");
  assert.equal(audienceOf(viewer("", space("a", [], true))), "owner");
  assert.equal(audienceOf(viewer("support", space("a", [], true))), "staff");
  assert.equal(audienceOf(viewer("tester")), "member", "a tester has no staff dashboard");
});

test("someone with two workspaces is what they are in the one that is open", () => {
  const both = viewer("", space("mine", [], true), space("theirs", ["manager"]));
  assert.equal(audienceOf(both, "theirs"), "lead");
  assert.equal(audienceOf(both, "mine"), "owner");
  assert.ok(!sectionsFor(both, "theirs").some(section => section.key === "support"));
  assert.deepEqual(runs(viewer("", space("a", ["admin"])).access), [], "an admin who runs nothing else gets the plain dashboard (Dashboard.tsx)");
});

test("every section the chat can open is one the dashboard has", () => {
  const source = name => readFileSync(new URL(`../src/${name}`, import.meta.url), "utf8");
  const staff = source("Dashboard.tsx"), workspace = source("WorkspaceDashboard.tsx");
  for (const { key } of sectionsFor(viewer("owner"))) if (key !== "overview") assert.ok(staff.includes(`"#${key}"`), key);
  for (const { key } of sectionsFor(viewer("", space("a", [], true)))) assert.ok(workspace.includes(`view === "${key}"`), key);
});
