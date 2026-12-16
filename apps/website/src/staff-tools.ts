/** Small pieces the staff tools share, kept apart from the screens so they can be tested. */

/** "09:30" as minutes of the day, and back. Midnight at the end of a day is 24:00. */
export const toMinutes = (clock: string) => { const [h, m] = clock.split(":").map(Number); return h * 60 + (m || 0); };
export const toClock = (minutes: number) => `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;

/** Area codes written any way ("305, 786 954"), each once. */
export const areaCodes = (text: string) => [...new Set(text.match(/\d+/g) || [])];

/** Saved views: a name for a set of filters, kept in this browser. A broken or foreign value counts as none. */
export type SavedView = { name: string; value: Record<string, string> };
export function parseViews(raw: string | null): SavedView[] {
  try {
    const list = JSON.parse(raw || "[]");
    return Array.isArray(list) ? list.filter(item => item && typeof item.name === "string" && item.value && typeof item.value === "object") : [];
  } catch { return []; }
}
/** The list with one more view; a view of the same name is replaced. At most 20. */
export const withView = (list: SavedView[], view: SavedView) => [...list.filter(item => item.name !== view.name), view].slice(-20);
