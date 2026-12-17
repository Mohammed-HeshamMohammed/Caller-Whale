// Skip Tracing on Caller Whale's server (services/skip-tracing, DAT-11), for people who have no engine on their own device. The service
// reads the whole list itself: this page holds at most the 3,000 newest leads.

import { request, sendFile } from "./api.ts";

export type ServerCheck = {
  id: string;
  project_id: string;
  state: "queued" | "reading" | "checking" | "done" | "saving" | "saved" | "failed" | "cancelled";
  error: string;
  stage: string;
  done: number;
  total: number;
  ahead?: number;
  rows: number;
  counts: Record<string, number>;
  no_phones: boolean;
  owners: Record<string, number> | null;
  saved: { changed: number; kept: number };
  /** The area codes of the person's registry files, when they brought any; and how many area codes their number block files held. */
  registry: { area_codes: string[]; numbers: number } | null;
  blocks: number;
};
export type CheckRow = { id: string; name: string; verdict: string; why: string };

const BASE = "/api/v1/skip-tracing/checks";
type Ask = (method: string, path: string, body?: unknown) => Promise<any>;

export type CheckFiles = { dnc: File[]; blocks: File[] };
const CHUNK = 4 * 1024 * 1024;
type Send = (method: string, path: string, piece: Blob, type: string) => Promise<unknown>;

export const serverChecks = (ask: Ask = request, send: Send = sendFile) => ({
  /** Sends the person's registry and number block files, piece by piece, for their next check. Answers the names to start it with. */
  upload: async (files: CheckFiles): Promise<string[]> => {
    const ids: string[] = [];
    for (const [kind, list] of [["dnc_registry", files.dnc], ["nanpa_blocks", files.blocks]] as const)
      for (const file of list) {
        const id = crypto.randomUUID();
        for (let at = 0; at < file.size; at += CHUNK)
          await send("POST", `/api/v1/skip-tracing/files?id=${id}&kind=${kind}&name=${encodeURIComponent(file.name)}&offset=${at}`, file.slice(at, at + CHUNK), "application/octet-stream");
        ids.push(id);
      }
    return ids;
  },
  latest: (projectId: string): Promise<ServerCheck | null> => ask("GET", `${BASE}?project_id=${projectId}`).then(answer => answer.check),
  start: (projectId: string, options: { region: string; duplicates: boolean; outcomes: boolean; files?: string[] }): Promise<ServerCheck> =>
    ask("POST", BASE, { project_id: projectId, ...options }),
  get: (id: string): Promise<ServerCheck> => ask("GET", `${BASE}/${id}`),
  rows: (id: string, offset = 0): Promise<{ rows: CheckRow[]; shown: number; total: number }> => ask("GET", `${BASE}/${id}/rows?offset=${offset}`),
  cancel: (id: string): Promise<ServerCheck> => ask("POST", `${BASE}/${id}/cancel`),
  save: (id: string): Promise<ServerCheck> => ask("POST", `${BASE}/${id}/save`),
});

/** Being worked on: the page keeps asking how it goes. */
export const isRunning = (check: ServerCheck | null) => ["queued", "reading", "checking"].includes(check?.state || "");
export const hasResults = (check: ServerCheck | null) => ["done", "saving", "saved"].includes(check?.state || "");

/** No service there (its container is not set up, or is down): the gateway says 502, or 404 where it does not know the path, and an
 * answer without this page's CORS headers reads as "offline". The page then says where checks do run, instead of an error. */
export const serviceMissing = (reason: { status?: number }) => [0, 404, 502, 503, 504].includes(reason?.status ?? -1);

const STAGES: Record<string, string> = {
  reading_leads: "Reading the list's leads",
  reading_file: "Preparing the list",
  reading_registry: "Reading your registry file",
  reading_blocks: "Reading your number block file",
  comparing_with_lists: "Preparing the list",
  gathering_outcomes: "Gathering known call outcomes",
  checking_phones: "Checking phone numbers",
  checking_parts: "Checking the list",
  finding_duplicates: "Finding repeated leads",
};

/** The stages whose numbers are leads; another stage counts steps of its own, which would only puzzle the person. */
export const countsLeads = (check: ServerCheck) => ["reading_leads", "checking_phones", "checking_parts"].includes(check.stage) && check.total > 0;

/** What the progress panel says about a check. */
export function progressOf(check: ServerCheck): { label: string; value: number; max: number } {
  if (check.state === "queued")
    return { label: check.ahead ? `Waiting for ${check.ahead} other ${check.ahead === 1 ? "check" : "checks"}` : "Starting the check", value: 0, max: 0 };
  return { label: STAGES[check.stage] || "Checking the list", value: check.done, max: check.total };
}
