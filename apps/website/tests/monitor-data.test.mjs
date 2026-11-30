import assert from "node:assert/strict";
import test from "node:test";
import { answered, answersOf, axisTop, last, lasted, serviceName, trafficOf, words } from "../src/monitor-data.ts";

test("values are said in words", () => {
  assert.equal(words(null, "bytes"), "—");
  assert.equal(words(0, "bytes"), "0 B");
  assert.equal(words(1536, "bytes"), "1.5 KB");
  assert.equal(words(8 * 1024 ** 3, "bytes"), "8.0 GB");
  assert.equal(words(300 * 1024 ** 2, "rate"), "300 MB/s");
  assert.equal(words(0.0421, "seconds"), "42 ms");
  assert.equal(words(9.46, "percent"), "9.5%");
  assert.equal(words(1234.4, "count"), (1234).toLocaleString());
  assert.equal(lasted(3 * 86400 + 4 * 3600), "3 days 4 h");
  assert.equal(lasted(125), "2 min");
});

test("an axis ends on a round number at or above the largest value", () => {
  for (const [value, unit, top] of [[0, "count", 1], [37, "count", 50], [51, "percent", 100], [7, "percent", 10], [140, "percent", 200], [900, "count", 1000], [3 * 1024 ** 3, "bytes", 5 * 1024 ** 3], [0.004, "seconds", 0.005]])
    assert.ok(Math.abs(axisTop(value, unit) - top) < top / 1e6, `${value} ${unit}: ${axisTop(value, unit)}`);
});

test("gaps are gaps: the last value that is there, and only known checks count", () => {
  assert.equal(last([1, 2, null]), 2);
  assert.equal(last([null]), null);
  assert.equal(last(undefined), null);
  assert.equal(answered([1, 1, 0, null]), (2 / 3) * 100);
  assert.equal(answered([null]), null);
});

test("services are named by their host", () => {
  assert.equal(serviceName("http://crm-core:8107/healthz"), "crm-core");
  assert.equal(serviceName("https://callerwhale.com"), "callerwhale.com");
  assert.equal(serviceName("https://auth.callerwhale.com/v1/security"), "auth.callerwhale.com/v1/security");
  assert.equal(serviceName("localhost"), "localhost");
});

test("traffic is added up by service, busiest first", () => {
  const series = [
    { labels: { service: "Auth", status: "200" }, values: [1, null, 3] }, { labels: { service: "Auth", status: "401" }, values: [2, null, null] },
    { labels: { service: "Auth", status: "503" }, values: [null, null, 1] }, { labels: { service: "CRM core", status: "200" }, values: [20, 1, 1] }, { labels: { service: "CRM core", status: "429" }, values: [1, 0, 0] },
  ];
  const rows = trafficOf(series);
  assert.deepEqual(rows.map(row => [row.service, row.requests, row.refused, row.tooMany, row.errors]), [["CRM core", 23, 0, 1, 0], ["Auth", 7, 2, 0, 1]]);
  assert.deepEqual(rows[1].values, [3, 0, 4]);
  assert.deepEqual(answersOf(series, "4", 3), [3, 0, 0]);
  assert.deepEqual(answersOf([], "5", 2), [0, 0]);
});
