import assert from "node:assert/strict";
import test from "node:test";
import { groupLeads, oneSpot, viewAsk } from "../src/leadsMap.ts";

const lead = (id, lat, lng, precision = "zip") => ({ id, geo: { lat, lng, precision } });
// The same places as services/crm-core/leads_map_test.go: this device and the server must group them alike.
const leads = [lead("a", 30.2672, -97.7431, "address"), lead("b", 30.27, -97.74), lead("dallas", 32.7767, -96.797, "address"), lead("s1", 40, -75), lead("s2", 40, -75)];

test("leads are grouped by the map's squares, and those on one spot stay together", () => {
  const far = groupLeads(leads, 8);
  assert.deepEqual(far.map(group => [group.n, group.exact, group.lead?.id]), [[2, true, undefined], [1, true, "dallas"], [2, false, undefined]]);
  assert.deepEqual(far.map(oneSpot), [false, true, true]);
  assert.deepEqual(far[0].box, [[30.2672, -97.7431], [30.27, -97.74]]);
  assert.deepEqual([...far[0].ids], ["a", "b"]);
  for (const zoom of [15, 16, 19]) assert.deepEqual(groupLeads(leads, zoom).map(group => group.n), [1, 1, 1, 2]);
  assert.deepEqual(groupLeads([], 8), []);
});

test("the server is asked for whole squares, so a small move asks for the same again", () => {
  const view = [[30, -98], [31, -97]];
  const ask = viewAsk(view, 8);
  assert.ok(+ask.south <= 30 && +ask.west <= -98 && +ask.north >= 31 && +ask.east >= -97, JSON.stringify(ask));
  assert.ok(+ask.north - +ask.south < 2 && +ask.east - +ask.west < 2, "and little more than the view");
  assert.deepEqual(viewAsk([[30.01, -97.99], [31.01, -96.99]], 8), ask);
  assert.deepEqual(viewAsk([[-89, -400], [89, 400]], 2), { zoom: 2, south: "-85.051129", west: "-180.000000", north: "85.051129", east: "180.000000" });
});
