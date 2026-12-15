import test from "node:test";
import assert from "node:assert/strict";
import { coordinates, mappedRecord, sourceEvidence } from "../src/skiptrace-fields.ts";
import { recordLocation, mapSearchUrl } from "../src/locations.ts";
import { reducer, visibleLeads } from "../src/model.ts";
import { seedState } from "../src/data.ts";

test("coordinates accept zero and international points, reject blanks, partial and invalid pairs", () => {
  assert.deepEqual(coordinates(0, 0), [0, 0]);
  assert.deepEqual(coordinates("-33.8688", "151.2093"), [-33.8688, 151.2093]);
  for (const pair of [
    ["", ""],
    [null, null],
    [91, 0],
    [0, -181],
    [28, ""],
    ["NaN", 12],
    [Infinity, 0],
  ])
    assert.equal(coordinates(...pair), null);
});

test("maps separate supplied coordinates, approximate areas, address-only and missing locations", () => {
  assert.equal(recordLocation({ latitude: 0, longitude: 0, address: "Test" }).kind, "coordinates");
  assert.equal(recordLocation({ city: "Tampa", region: "FL" }).kind, "area");
  assert.equal(recordLocation({ city: "Tampa", region: "Other" }).point, null);
  assert.equal(recordLocation({ city: "Tampa", region: "FL", country: "AU" }).point, null);
  assert.equal(recordLocation({ city: "constructor", region: "FL" }).point, null);
  assert.equal(recordLocation({ address: "10 Main St", city: "Unknown city" }).kind, "address");
  assert.equal(recordLocation({ name: "Only a name", address: "Address not supplied" }).kind, "missing");
  assert.equal(recordLocation({ latitude: 999, longitude: 1 }).invalid, true);
  assert.equal(recordLocation({ latitude: 0, longitude: "" }).invalid, true);
  assert.equal(recordLocation({ zip: "90210" }).point, null);
  assert.equal(mapSearchUrl(recordLocation({})), null);
  assert.match(mapSearchUrl(recordLocation({ address: "10 Main & Oak" })), /Main%20%26%20Oak/);
});

test("split names and addresses, international fields and coordinates detect without phone evidence", () => {
  const sourceValues = {
    FirstName: "Alex",
    LastName: "Rivera",
    HouseNumber: "12",
    StreetName: "Oak Road",
    Province: "NSW",
    Postcode: "2000",
    Country: "AU",
    Lat: "-33.8688",
    Lng: "151.2093",
    MailingAddress: "PO Box 4",
    CallOutcome: "Wrong number",
    Extra: "kept",
  };
  const columns = Object.keys(sourceValues);
  const data = mappedRecord(columns, { sourceValues });
  assert.equal(data.name, "Alex Rivera");
  assert.equal(data.address, "12 Oak Road");
  assert.equal(data.mailingAddress, "PO Box 4");
  assert.equal(data.region, "NSW");
  assert.equal(data.zip, "2000");
  assert.equal(data.outcome, "Wrong number");
  assert.equal(sourceEvidence(columns, [{ sourceValues }]).primary.id, "address");
  assert.equal(sourceEvidence(["Lat", "Lng"], [{ sourceValues }]).primary.id, "coordinates");
  assert.deepEqual(recordLocation({ sourceValues }, { columns }).point, [-33.8688, 151.2093]);
  assert.equal(sourceValues.Extra, "kept");
});

test("mailing-only input is never treated as a property location", () => {
  const row = { sourceValues: { MailingAddress: "10 Postal Road", MailingCity: "Tampa", MailingState: "FL" } };
  assert.equal(recordLocation(row, { columns: Object.keys(row.sourceValues) }).kind, "missing");
});

test("manual coordinate mapping persists per source and never changes blocked status or original values", () => {
  const state = seedState();
  state.role = "researcher";
  const row = state.leads.find(item => item.datasetId === "d01");
  row.verdict = "Do not call";
  row.sourceValues = { Owner: "Alex", Northing: "28", Easting: "-82", Notes: "Original" };
  state.datasets.find(item => item.id === "d01").columns = Object.keys(row.sourceValues);
  const next = reducer(state, {
    type: "SOURCE_MAPPING",
    id: "d01",
    mappings: { latitude: "Northing", longitude: "Easting", name: "Owner", email: "invented" },
  });
  const updated = next.leads.find(item => item.id === row.id);
  assert.equal(updated.verdict, "Do not call");
  assert.deepEqual(updated.sourceValues, row.sourceValues);
  assert.deepEqual(
    recordLocation(
      updated,
      next.datasets.find(item => item.id === "d01"),
    ).point,
    [28, -82],
  );
  assert.equal(next.datasets.find(item => item.id === "d01").fieldMappings.email, "");
  assert.deepEqual(
    next.datasets.find(item => item.id === "d02"),
    state.datasets.find(item => item.id === "d02"),
  );
  assert.equal(reducer({ ...state, role: "client" }, { type: "SOURCE_MAPPING", id: "d01", mappings: {} }).datasets, state.datasets);
  assert.ok(visibleLeads({ ...state, role: "client" }).every(item => item.shared));
});

test("a place the server found is drawn by how it was found; supplied coordinates stay the lead's own", async () => {
  const { leadFromServer } = await import("../src/remote/translate.ts");
  const lead = location_source => leadFromServer({ id: "l", name: "Pat", property: { address: "12 Oak St", city: "Austin", region: "TX", postal_code: "78701", latitude: 30.27, longitude: -97.74, location_source } });
  const found = lead("geocoded"), area = lead("approximate"), supplied = lead("supplied"), none = lead("none");
  assert.deepEqual(found.geo, { lat: 30.27, lng: -97.74, precision: "address" });
  assert.equal(found.latitude, null);
  assert.deepEqual([recordLocation(found).kind, recordLocation(found).label], ["coordinates", "Located by address"]);
  assert.deepEqual([recordLocation(area).kind, recordLocation(area).label], ["area", "ZIP code area · approximate"]);
  assert.deepEqual([supplied.latitude, recordLocation(supplied).label], [30.27, "Supplied coordinates"]);
  assert.equal(none.geo, undefined);
});

test("a signed-in workspace's leads are located by their own columns, though the list names none", async () => {
  const { listFromLeads } = await import("../src/remote/lead-list.ts");
  const { rows } = listFromLeads([
    { id: "l1", name: "Pat", address: "1 Main St", city: "Austin", region: "TX", zip: "78701", latitude: 30.27, longitude: -97.74 },
    { id: "l2", name: "Sam", address: "2 Oak Ave", city: "Austin", region: "TX", zip: "78702" },
  ]);
  const [one, two] = rows.map(row => recordLocation(row, { id: "p", columns: [], rows: 2 }));
  assert.deepEqual([one.kind, one.point], ["coordinates", [30.27, -97.74]]);
  assert.deepEqual([two.kind, two.address], ["address", "2 Oak Ave, Austin, TX, 78702"]);
});
