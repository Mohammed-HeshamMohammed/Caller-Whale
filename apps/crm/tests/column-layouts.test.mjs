import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { phoneColumns, smartMapping, sourceEvidence } from "../src/skiptrace-fields.ts";
import { engineConfig, keepDoNotCall } from "../src/engine.ts";
import { listFromLeads } from "../src/remote/lead-list.ts";
import { leadFromServer } from "../src/remote/translate.ts";

// The same layouts are checked against the import (services/importing-worker) and the Skip Tracing engine (engines/skip-engine).
const layouts = JSON.parse(readFileSync(new URL("../../../contracts/column-layouts.json", import.meta.url), "utf8"));

for (const { layout, columns, rows, fields } of layouts)
  test("columns are read right: " + layout, () => {
    const source = rows.map(cells => ({ sourceValues: Object.fromEntries(columns.map((column, index) => [column, cells[index]])) }));
    const { mappings } = smartMapping(columns, source);
    const { phones, emails, ...single } = fields;
    for (const id of ["name", "firstName", "lastName", "address", "unit", "city", "region", "zip", "parcel", "mailingAddress", "mailingCity", "mailingRegion", "mailingZip"])
      assert.equal(mappings[id] || "", single[id] || "", id);
    assert.deepEqual(phoneColumns(columns, source).sort(), [...phones].sort());
    assert.equal(mappings.email || "", emails[0] || "");
  });

test("a server list gives the Skip Tracing page the fields its leads hold", () => {
  const lead = leadFromServer(
    {
      id: "1", name: "Ana Lopez", phone: "+17135553142", email: "ana@example.com", project_id: "p", value_amount: 250000, do_not_call: true,
      contacts: { owners: ["Ana Lopez", "Ben Ortiz"], phones: [{ number: "+17135553142" }, { number: "+17135554455" }] },
      property: { address: "10 Oak St", city: "Houston", region: "TX", postal_code: "77009", parcel: "001-221", details: { county: "Harris", lot_square_feet: "5,000", vacancy: "Yes" } },
    },
    { calls: [{ id: "c", lead_id: "1", occurred_at: "2026-11-01T10:00:00Z", outcome: "No answer" }] },
  );
  assert.equal(lead.county, "Harris");
  assert.equal(lead.lotSqft, 5000);
  const { columns, rows } = listFromLeads([lead]);
  assert.ok(!columns.includes("Unit"), "a field no lead fills is no column");
  const found = Object.fromEntries(sourceEvidence(columns, rows, {}).mappedFields.map(field => [field.id, field.column]));
  assert.equal(found.phone, "Phone");
  assert.equal(found.address, "Property address");
  assert.equal(found.name, "Owner name");
  assert.equal(found.region, "State");
  assert.equal(found.outcome, "Call outcome");
  assert.deepEqual(phoneColumns(columns, rows), ["Phone", "Phone 2"]);
  assert.equal(rows[0].sourceValues["Call outcome"], "Do not call", "a lead marked do not call is never offered as callable");
  const config = engineConfig({ phone_owner_map: { Gone: 1 } }, columns, rows, found, { ownPhones: true });
  assert.deepEqual(config.phone_owner_map, { Phone: 0, "Phone 2": 0 }, "a lead's numbers are the lead's own");
  const kept = keepDoNotCall({ results: [{ verdict: "Ready to call", bestPhone: "+12815554455" }] }, rows);
  assert.deepEqual([kept.results[0].verdict, kept.results[0].bestPhone], ["Do not call", ""]);
});
