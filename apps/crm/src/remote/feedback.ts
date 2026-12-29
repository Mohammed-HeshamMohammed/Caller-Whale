import { onAuth, organization, request } from "./api.ts";

/** The page a note is about, like "/crm/work/leads": the first two parts of the address, so never which lead, and nothing typed in a search. */
export const pageOf = (hash: string): string => "/crm/" + hash.replace(/^#?\/?/, "").split(/[?#]/)[0].split("/").slice(0, 2).join("/");

/** Sends a note to Caller Whale's staff, with the page it is about and the app's version (D295). Nothing of what the page shows. */
export const sendFeedback = (note: string, page: string): Promise<unknown> =>
  request("POST", "/v1/feedback", { note, page, version: String(import.meta.env?.VITE_APP_VERSION || "web"), org_id: organization() }, onAuth());
