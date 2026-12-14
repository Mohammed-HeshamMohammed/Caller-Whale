// A signed-in workspace's leads as a list with columns, for the Skip Tracing page: the server keeps a lead's values under the
// CRM's own fields, not under the headings of the file it came from, so the columns are those fields.

/** Column heading -> its value on a lead. Each heading is one the page maps by itself (tests/column-layouts.test.mjs). */
const COLUMNS: [string, (_lead: any) => unknown][] = [
  ["Owner name", lead => lead.owners?.[0] || lead.name],
  ...[2, 3, 4].map((n): [string, (_lead: any) => unknown] => [`Owner ${n} full name`, lead => lead.owners?.[n - 1]]),
  ["Phone", lead => lead.phone],
  ...[2, 3, 4, 5, 6].map((n): [string, (_lead: any) => unknown] => [`Phone ${n}`, lead => lead.otherPhones?.[n - 2]?.number]),
  ["Email", lead => lead.email],
  ["Property address", lead => (lead.address === "Address not supplied" ? "" : lead.address)],
  ["Unit", lead => lead.unit],
  ["City", lead => lead.city],
  ["State", lead => lead.region],
  ["ZIP", lead => lead.zip],
  ["Country", lead => lead.country],
  ["County", lead => lead.county],
  ["Parcel number", lead => lead.parcel],
  ["Latitude", lead => lead.latitude],
  ["Longitude", lead => lead.longitude],
  ["Property value", lead => lead.value || ""],
  ["Property type", lead => lead.propertyType],
  ["Bedrooms", lead => lead.beds],
  ["Bathrooms", lead => lead.baths],
  ["Living area", lead => lead.area],
  ["Year built", lead => lead.yearBuilt],
  ["Owner occupied", lead => lead.ownerOccupied],
  ["Vacant", lead => lead.vacant],
  // What calling the lead's own number came to. A lead marked do not call says so, whatever its last call was.
  ["Call outcome", lead => (lead.verdict === "Do not call" ? "Do not call" : (lead.calls || []).filter(call => !call.phone || call.phone === lead.phone).at(-1)?.outcome)],
];

const text = value => (value == null ? "" : String(value).trim());

/** { columns, rows }: the columns at least one lead fills, and the leads with their values under them. The leads are not changed. */
export function listFromLeads(leads: any[]): { columns: string[]; rows: any[] } {
  const columns = COLUMNS.filter(([, value]) => leads.some(lead => text(value(lead))));
  return {
    columns: columns.map(([heading]) => heading),
    rows: leads.map(lead => ({ ...lead, sourceValues: Object.fromEntries(columns.map(([heading, value]) => [heading, text(value(lead))])) })),
  };
}
