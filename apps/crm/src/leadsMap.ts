// How the leads map groups pins, the same way whether they are counted here (every lead is on this device) or by the server
// (leadsMap in services/crm-core/leads_map.go): by the squares of the map's own grid, and close up by the very same spot.

export const CELL = 64; // pins closer than this many pixels are grouped
export const UNGROUP_AT = 16; // from this zoom only leads on the very same spot are

export type Box = [[number, number], [number, number]]; // [[south, west], [north, east]]
export type Group = { key: string; lat: number; lng: number; n: number; exact: boolean; box: Box; ids?: Set<string>; lead?: any };

const EDGE = 85.05; // where the map ends, north and south
const cells = (zoom: number) => (256 * 2 ** zoom) / CELL;
const cellX = (lng: number, zoom: number) => ((lng + 180) / 360) * cells(zoom);
const cellY = (lat: number, zoom: number) => {
  const angle = (Math.max(-EDGE, Math.min(EDGE, lat)) * Math.PI) / 180;
  return ((1 - Math.log(Math.tan(angle) + 1 / Math.cos(angle)) / Math.PI) / 2) * cells(zoom);
};
const lngOf = (x: number, zoom: number) => (x / cells(zoom)) * 360 - 180;
const latOf = (y: number, zoom: number) => (Math.atan(Math.sinh(Math.PI * (1 - (2 * y) / cells(zoom)))) * 180) / Math.PI;

/** The view, out to whole squares, as the server is asked for it: moving the map a little asks for the same again. */
export function viewAsk(view: Box, zoom: number) {
  const [[south, west], [north, east]] = view, last = cells(zoom);
  const inside = (edge: number) => Math.max(0, Math.min(last, edge));
  return {
    zoom,
    south: latOf(inside(Math.floor(cellY(south, zoom)) + 1), zoom).toFixed(6),
    west: lngOf(inside(Math.floor(cellX(west, zoom))), zoom).toFixed(6),
    north: latOf(inside(Math.floor(cellY(north, zoom))), zoom).toFixed(6),
    east: lngOf(inside(Math.floor(cellX(east, zoom)) + 1), zoom).toFixed(6),
  };
}

/** Leads that have a place, grouped for one zoom. A group of one carries its lead. */
export function groupLeads(leads: any[], zoom: number): Group[] {
  const groups = new Map<string, any[]>();
  for (const lead of leads) {
    const { lat, lng } = lead.geo;
    const key = zoom >= UNGROUP_AT ? lat.toFixed(6) + "," + lng.toFixed(6) : Math.floor(cellX(lng, zoom)) + ":" + Math.floor(cellY(lat, zoom));
    groups.get(key)?.push(lead) ?? groups.set(key, [lead]);
  }
  return [...groups].map(([key, members]) => {
    const box: Box = [[90, 180], [-90, -180]];
    let lat = 0, lng = 0;
    for (const { geo } of members) {
      lat += geo.lat; lng += geo.lng;
      box[0] = [Math.min(box[0][0], geo.lat), Math.min(box[0][1], geo.lng)];
      box[1] = [Math.max(box[1][0], geo.lat), Math.max(box[1][1], geo.lng)];
    }
    return { key, lat: lat / members.length, lng: lng / members.length, n: members.length, exact: members.some(lead => lead.geo.precision === "address"), box, ids: new Set(members.map(lead => lead.id)), ...(members.length === 1 ? { lead: members[0] } : {}) };
  });
}

/** Leads on one spot never separate by zooming. */
export const oneSpot = ({ box }: Group) => box[1][0] - box[0][0] < 2e-6 && box[1][1] - box[0][1] < 2e-6;
