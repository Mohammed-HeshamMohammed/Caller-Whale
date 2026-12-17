import assert from "node:assert/strict";
import test from "node:test";
import { hasResults, isRunning, progressOf, serverChecks, serviceMissing } from "../src/remote/server-check.ts";

test("a check on the server is asked for with the list and the chosen options", async () => {
  const asked = [];
  const checks = serverChecks(async (method, path, body) => (asked.push([method, path, body]), { check: null, id: "c1" }));
  assert.equal(await checks.latest("p1"), null);
  await checks.start("p1", { region: "CA", duplicates: false, outcomes: true });
  await checks.rows("c1", 100);
  await checks.cancel("c1");
  await checks.save("c1");
  assert.deepEqual(asked, [
    ["GET", "/api/v1/skip-tracing/checks?project_id=p1", undefined],
    ["POST", "/api/v1/skip-tracing/checks", { project_id: "p1", region: "CA", duplicates: false, outcomes: true }],
    ["GET", "/api/v1/skip-tracing/checks/c1/rows?offset=100", undefined],
    ["POST", "/api/v1/skip-tracing/checks/c1/cancel", undefined],
    ["POST", "/api/v1/skip-tracing/checks/c1/save", undefined],
  ]);
});

test("a server without the service is told apart from one that refuses", () => {
  for (const status of [0, 404, 502, 503]) assert.ok(serviceMissing({ status }), String(status));
  for (const status of [400, 401, 403, 409, 429, 500]) assert.ok(!serviceMissing({ status }), String(status));
});

test("what a check is doing is said in words", () => {
  const check = more => ({ state: "checking", stage: "", done: 0, total: 0, ...more });
  assert.equal(progressOf(check({ state: "queued", ahead: 0 })).label, "Starting the check");
  assert.equal(progressOf(check({ state: "queued", ahead: 1 })).label, "Waiting for 1 other check");
  assert.equal(progressOf(check({ state: "queued", ahead: 2 })).label, "Waiting for 2 other checks");
  assert.deepEqual(progressOf(check({ stage: "checking_phones", done: 5, total: 9 })), { label: "Checking phone numbers", value: 5, max: 9 });
  assert.equal(progressOf(check({ stage: "something_new" })).label, "Checking the list");
  assert.ok(isRunning(check({})) && !isRunning(null) && !isRunning(check({ state: "saving" })));
  assert.ok(hasResults(check({ state: "saving" })) && !hasResults(check({ state: "failed" })) && !hasResults(null));
});

test("a registry file is sent in pieces before the check that reads it", async () => {
  const sent = [];
  const checks = serverChecks(undefined, async (method, path, piece) => sent.push([method, new URL(path, "http://x").searchParams, piece.size]));
  const file = Object.assign(new Blob([new Uint8Array(5 * 1024 * 1024)]), { name: "registry 813.zip" });
  const ids = await checks.upload({ dnc: [file], blocks: [] });
  assert.equal(ids.length, 1);
  assert.deepEqual(sent.map(([method, query, size]) => [method, query.get("id"), query.get("kind"), query.get("name"), query.get("offset"), size]), [
    ["POST", ids[0], "dnc_registry", "registry 813.zip", "0", 4 * 1024 * 1024],
    ["POST", ids[0], "dnc_registry", "registry 813.zip", String(4 * 1024 * 1024), 1024 * 1024],
  ]);
});
