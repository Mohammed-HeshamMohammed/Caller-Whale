import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { capabilities, CATALOG, COMPONENTS, failing, fits, press, roomFor, surfacesFrom, textOf, valueAt, withValue } from "../src/a2ui/a2ui.ts";
import { ask, turnFrom } from "../src/assistant-client.ts";
import { COMPARE, planRequest, PLANS } from "../src/pricing/plans.ts";

const create = (components, dataModel = {}, more = {}) => ({ version: "1.0", createSurface: { surfaceId: "s1", catalogId: CATALOG, components, dataModel, ...more } });
const button = {
  id: "go", component: "Button", child: "label",
  action: { event: { name: "find_plan", userMessage: "Show me", context: { people: { "@path": "/people" }, from: "chat" } } },
  "@checks": [{ condition: { "@call": "required", args: { value: { "@path": "/people" } } }, message: "Pick one." }],
};

test("what this page says it can draw is what its published catalog holds", () => {
  const catalog = JSON.parse(readFileSync(new URL("../public/a2ui/v1/catalog.json", import.meta.url), "utf8"));
  assert.equal(catalog.catalogId, CATALOG);
  assert.deepEqual(Object.keys(catalog.components).sort(), [...COMPONENTS].sort());
});

test("messages build a surface, change it and take it away", () => {
  const root = { id: "root", component: "Text", text: { "@path": "/name" } };
  const change = [create([root], { name: "a" }), { version: "1.0", updateDataModel: { surfaceId: "s1", path: "/name", value: "b" } }, { version: "1.0", updateComponents: { surfaceId: "s1", components: [{ id: "more", component: "Divider" }] } }];
  const [surface] = surfacesFrom(change);
  assert.equal(textOf(surface.components.root.text, surface.data), "b");
  assert.ok(surface.components.more);
  assert.deepEqual(surfacesFrom([...change, { version: "1.0", deleteSurface: { surfaceId: "s1" } }]), []);
});

test("anything unknown is left out: other versions, other catalogs, unknown components, no root", () => {
  const root = { id: "root", component: "Text", text: "hi" };
  assert.equal(surfacesFrom([{ ...create([root]), version: "0.9" }]).length, 0);
  assert.equal(surfacesFrom([create([root], {}, { catalogId: "https://evil.example/catalog.json" })]).length, 0);
  assert.equal(surfacesFrom([create([{ id: "not_root", component: "Text", text: "hi" }])]).length, 0);
  assert.deepEqual(Object.keys(surfacesFrom([create([root, { id: "x", component: "Iframe", src: "https://evil.example" }, null, 7])])[0].components), ["root"]);
  for (const bad of [null, "x", {}, [null], [{ version: "1.0" }], [{ version: "1.0", createSurface: null }]]) assert.deepEqual(surfacesFrom(bad), []);
});

test("a path reads and writes the data, and never an object's inner workings", () => {
  const data = { pay: ["monthly"] };
  const next = withValue(data, "/pay", ["yearly"]);
  assert.deepEqual([valueAt(data, "/pay/0"), valueAt(next, "/pay/0")], ["monthly", "yearly"]);
  assert.equal(valueAt(data, "/constructor/name"), undefined);
  withValue(data, "/__proto__/polluted", true);
  assert.equal({}.polluted, undefined);
});

test("a button waits for its checks, then sends an A2UI action with what was picked", () => {
  const [surface] = surfacesFrom([create([{ id: "root", component: "Column", children: ["go"] }, button], { people: [] })]);
  assert.equal(failing(surface.components.go, surface.data), "Pick one.");
  assert.equal(press(surface.components.go, surface, surface.data), null);
  const now = new Date("2026-12-16T10:00:00Z");
  assert.deepEqual(press(surface.components.go, surface, { people: ["2"] }, now), {
    kind: "event", action: { name: "find_plan", surfaceId: "s1", sourceComponentId: "go", timestamp: "2026-12-16T10:00:00.000Z", context: { people: ["2"], from: "chat" }, userMessage: "Show me" },
  });
  assert.equal(failing({ ...button, "@checks": [{ condition: { "@call": "mystery" } }] }, {}), "Fill in the rest first.", "a check this page does not know fails");
});

test("the chat keeps only answers it can draw, and sends the pressed button with the conversation", async () => {
  const messages = [create([{ id: "root", component: "Text", text: "hi" }])];
  assert.deepEqual(turnFrom({ source: "scripted", answer: { reply: "hi", a2ui: messages } }).a2ui, messages);
  assert.equal("a2ui" in turnFrom({ source: "ai", answer: { reply: "hi", a2ui: [{ version: "1.0", createSurface: {} }] } }), false);
  let sent;
  const fetcher = async (_url, init) => ((sent = JSON.parse(init.body)), { status: 200, ok: true, json: async () => ({ source: "scripted", answer: { reply: "ok" } }) });
  const action = { name: "show", surfaceId: "s1", sourceComponentId: "x", timestamp: "2026-12-16T10:00:00.000Z", context: {} };
  await ask([{ role: "user", content: "Show me" }], "/someones-name", undefined, "https://a.example", fetcher, action, "owner");
  assert.equal(sent.page, "/account", "a person's own address is their username, so it is never sent");
  assert.deepEqual(sent.a2ui, { audience: "owner", capabilities, message: { version: "1.0", action } });
});

test("what was typed in the chat fills the contact form, for the plan it was about only", () => {
  const meeting = { plan: "team", when: "Tuesday after 2", people: "5" };
  const filled = planRequest("?plan=team&pay=yearly", meeting).message;
  assert.match(filled, /How many people we are: 5\nDays and times that suit me: Tuesday after 2/);
  assert.doesNotMatch(planRequest("?plan=solo&pay=yearly", meeting).message, /Tuesday/);
});

test("a bigger chat shows more of the same answer", () => {
  assert.deepEqual([350, 520, 899, 900].map(roomFor), ["small", "medium", "medium", "large"]);
  const shown = part => ["small", "medium", "large"].filter(room => fits({ id: "x", component: "Text", ...part }, room));
  assert.deepEqual(shown({}), ["small", "medium", "large"]);
  assert.deepEqual(shown({ showFrom: "medium" }), ["medium", "large"]);
  assert.deepEqual(shown({ showUntil: "small" }), ["small"]);
  assert.deepEqual(shown({ showFrom: "huge" }), ["small", "medium", "large"], "a size this page does not know hides nothing");
});

test("the side by side plans cover exactly the plans that are open", () => {
  for (const row of COMPARE) assert.deepEqual(Object.keys(row.plans).sort(), PLANS.filter(plan => plan.open).map(plan => plan.id).sort(), row.what);
});
