/** The monitoring screens' numbers, worked out apart from the screens so they can be tested. */
export type Series = { labels: Record<string, string>; values: (number | null)[] };
export type PageData = { page: string; start: number; step: number; points: number; charts: Record<string, Series[]>; failed: string[] };
export type Unit = "percent" | "bytes" | "rate" | "seconds" | "count" | "plain";

/** The last value that is there. */
export const last = (values: (number | null)[] | undefined) => { for (let i = (values || []).length - 1; i >= 0; i--) if (values![i] !== null) return values![i]; return null; };
/** The first series' latest value of a chart, or null. */
export const now = (data: PageData, chart: string) => last(data.charts[chart]?.[0]?.values);
/** The latest value of each label ("name" to number), of a chart. */
export const byLabel = (data: PageData, chart: string, label: string) => new Map((data.charts[chart] || []).map(item => [item.labels[label] || "", last(item.values)] as const));

/** Containers stopped in the last hour or more have no value now: only those running are listed. */
export const total = (values: (number | null)[] | undefined) => (values || []).reduce<number>((sum, value) => sum + (value || 0), 0);

export function words(value: number | null | undefined, unit: Unit): string {
  if (value === null || value === undefined || !Number.isFinite(value)) return "—";
  if (unit === "percent") return `${value >= 10 || value === 0 ? Math.round(value) : value.toFixed(1)}%`;
  if (unit === "bytes" || unit === "rate") {
    const units = ["B", "KB", "MB", "GB", "TB"];
    let n = value, i = 0;
    while (Math.abs(n) >= 1024 && i < units.length - 1) { n /= 1024; i++; }
    return `${i === 0 || n >= 100 ? Math.round(n) : n.toFixed(1)} ${units[i]}${unit === "rate" ? "/s" : ""}`;
  }
  if (unit === "seconds") return value < 1 ? `${Math.round(value * 1000)} ms` : `${value.toFixed(value < 10 ? 2 : 0)} s`;
  if (unit === "count") return Math.round(value).toLocaleString();
  return value.toFixed(2);
}

/** How long something has run: "3 days 4 h". */
export function lasted(seconds: number | null): string {
  if (seconds === null) return "—";
  const days = Math.floor(seconds / 86400), hours = Math.floor((seconds % 86400) / 3600), minutes = Math.floor((seconds % 3600) / 60);
  return days ? `${days} ${days === 1 ? "day" : "days"} ${hours} h` : hours ? `${hours} h ${minutes} min` : `${minutes} min`;
}

/** A round top for an axis, at or above the largest value. Bytes round in their own powers of 1024. */
export function axisTop(largest: number, unit: Unit): number {
  if (!(largest > 0)) return 1;
  if (unit === "percent" && largest <= 100) return largest > 50 ? 100 : largest > 20 ? 50 : largest > 10 ? 20 : 10;
  let base = 1;
  if (unit === "bytes" || unit === "rate") while (largest / base >= 1024) base *= 1024;
  const n = largest / base, ten = 10 ** Math.floor(Math.log10(n));
  return ([1, 2, 5, 10].find(step => step * ten >= n) || 10) * ten * base;
}

/** "http://crm-core:8107/healthz" as crm-core; a public address keeps its host. */
export function serviceName(instance: string): string {
  try { const url = new URL(instance); return url.protocol === "http:" ? url.hostname : url.hostname + (url.pathname === "/" ? "" : url.pathname); } catch { return instance; }
}

/** The share of the steps in which it answered, in percent; null without any. */
export function answered(values: (number | null)[]): number | null {
  const known = values.filter(value => value !== null);
  return known.length ? (known.filter(value => value! >= 1).length / known.length) * 100 : null;
}

export type Traffic = { service: string; requests: number; refused: number; tooMany: number; errors: number; values: number[] };
/** Requests by service from the counts by service and status: refused is 401 and 403, errors 5xx. Busiest first. */
export function trafficOf(series: Series[]): Traffic[] {
  const out = new Map<string, Traffic>();
  for (const item of series) {
    const name = item.labels.service || "Not known", status = item.labels.status || "";
    const row = out.get(name) || { service: name, requests: 0, refused: 0, tooMany: 0, errors: 0, values: item.values.map(() => 0) };
    const sum = total(item.values);
    row.requests += sum;
    if (status === "401" || status === "403") row.refused += sum;
    if (status === "429") row.tooMany += sum;
    if (status.startsWith("5")) row.errors += sum;
    item.values.forEach((value, i) => { row.values[i] += value || 0; });
    out.set(name, row);
  }
  return [...out.values()].sort((a, b) => b.requests - a.requests);
}

/** One line of answers of a kind ("2", "4", "5") over time, from the counts by service and status. */
export const answersOf = (series: Series[], starts: string, points: number): (number | null)[] => {
  const out = Array<number>(points).fill(0);
  for (const item of series) if ((item.labels.status || "").startsWith(starts)) item.values.forEach((value, i) => { out[i] += value || 0; });
  return out;
};
