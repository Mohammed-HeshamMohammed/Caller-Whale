/** How an agency is doing, from what the staff can see of it without its records. */
export type HealthAgency = { org_id: string; name: string; owner_name?: string; owner_email?: string; owner_last_active: number; members: number; paused: boolean; unpaid_since: number | null; closed_at: number | null; plan: string; plan_status: string; period_end: number; created_at: number };
export type Activity = { org_id: string; has_leads: boolean; calls: number; calls_before: number; reached: number; callers: number; first_call: string | null; last_call: string | null };
export type Health = { score: number; level: "green" | "yellow" | "red"; why: string[] };

const DAY = 86400;

/** A score from 0 to 100 from five things: the owner comes, people call, calls do not fall, others joined, and the plan is fine. Each one
 * missing says so, so the number is never a riddle. A start, to be tuned against who really leaves. */
export function healthOf(a: HealthAgency, activity: Activity | undefined, now = Date.now() / 1000): Health {
  let score = 100;
  const why: string[] = [];
  const lose = (points: number, words: string) => { score -= points; why.push(words); };
  const idle = a.owner_last_active ? (now - a.owner_last_active) / DAY : Infinity;
  if (idle > 30) lose(30, idle === Infinity ? "The owner never signed in" : `The owner was last here ${Math.floor(idle)} days ago`);
  else if (idle > 14) lose(15, `The owner was last here ${Math.floor(idle)} days ago`);
  if (activity) {
    if (!activity.calls && activity.first_call) lose(30, "No calls for 30 days");
    else if (!activity.calls) lose(a.created_at && now - a.created_at < 14 * DAY ? 10 : 25, "Never called");
    else if (activity.calls_before >= 50 && activity.calls < activity.calls_before * 0.5) lose(20, `Calls fell from ${activity.calls_before} to ${activity.calls}`);
  }
  if (a.members <= 1 && a.created_at && now - a.created_at > 7 * DAY) lose(10, "Nobody else joined");
  if (a.unpaid_since) lose(25, "Unpaid");
  else if (a.period_end && a.period_end < now) lose(20, "The plan ended");
  else if (a.period_end && a.period_end - now < 14 * DAY) lose(10, "The plan ends within two weeks");
  if (a.paused) lose(20, "Paused");
  score = Math.max(0, score);
  return { score, level: score >= 75 ? "green" : score >= 50 ? "yellow" : "red", why };
}

export type Step = { key: string; name: string; done: boolean };
/** A new agency's first steps, in order. */
export function firstSteps(a: HealthAgency, activity: Activity | undefined): Step[] {
  return [
    { key: "joined", name: "Signed up", done: true },
    { key: "people", name: "Someone joined", done: a.members > 1 },
    { key: "leads", name: "Leads in", done: Boolean(activity?.has_leads) },
    { key: "call", name: "First call", done: Boolean(activity?.first_call) },
    { key: "paying", name: "Paying", done: a.plan_status === "active" && !a.unpaid_since },
  ];
}

/** A CSV of rows, safe to open in a spreadsheet: a value that would run as a formula (= + - @ first, after any spaces, or a tab or a
 * carriage return first) is kept as text. A plain number or a phone number with its sign runs nothing. */
export function toCsv(rows: (string | number | null | undefined)[][]): string {
  return rows.map(row => row.map(value => {
    let text = value === null || value === undefined ? "" : String(value);
    if (/^[\t\r]|^ *[=+\-@]/.test(text) && !/^ *[+-]?[\d ().-]+$/.test(text)) text = `'${text}`;
    return /[",\n\r]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
  }).join(",")).join("\r\n");
}

export function downloadCsv(name: string, rows: (string | number | null | undefined)[][]) {
  const url = URL.createObjectURL(new Blob(["﻿", toCsv(rows)], { type: "text/csv" }));
  const link = document.createElement("a");
  link.href = url; link.download = `${name}.csv`; link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
