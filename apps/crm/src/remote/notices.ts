import { useSyncExternalStore } from "react";
import { request } from "./api.ts";
import { phoneApi } from "./phone.ts";

// What this person was told while they were not looking: the notification service's list (a new lead from a form, a missed call, an invitation),
// and the phone service's alerts (a text or a callback nobody got to). Both are read on their own: one that does not answer leaves the other be.
export type Notice = { id: string; text: string; leadID: string; link: string; at: string };
type Told = { list: Notice[]; unread: number };

export const noticeApi = {
  list: (): Promise<any> => request("GET", "/api/v1/notifications?tab=unread"),
  read: (which: { ids: number[] } | { all: true }): Promise<any> => request("POST", "/api/v1/notifications/read", which),
};

/** Places a notice may open: the CRM's own pages. One about the agency's account (the plan, the downloads) is only read here. */
const OPENS = /^(work\/|team$)/;
const ALERTS: Record<string, string> = {
  unanswered: "A text has waited too long for an answer",
  returned: "A conversation went back to its caller: the text was not answered",
  callback: "A callback is due and its caller is away",
};

let list: Notice[] = [];
let listUnread = 0;
let alerts: Notice[] = [];
let told: Told = { list: [], unread: 0 };
let scope = ""; // whose these are: the workspace and the person
const listeners = new Set<() => void>();
const show = () => {
  told = { list: [...list, ...alerts].sort((a, b) => b.at.localeCompare(a.at)), unread: listUnread + alerts.length };
  listeners.forEach(listener => listener());
};
const subscribe = (listener: () => void) => { listeners.add(listener); return () => { listeners.delete(listener); }; };
export const getNotices = () => told;
export const useNotices = (): Told => useSyncExternalStore(subscribe, getNotices);

/** Reads both again. An answer for a workspace left meanwhile is dropped. */
export async function loadNotices(): Promise<void> {
  const mine = scope;
  if (!mine) return;
  await Promise.all([
    noticeApi.list().then(answer => {
      if (mine !== scope) return;
      list = (answer.notifications || []).map((item: any) => ({ id: "notice-" + item.id, text: item.text, leadID: "", link: OPENS.test(item.link) ? item.link : "", at: new Date(item.updated_at).toISOString() }));
      listUnread = answer.unread?.total ?? list.length;
    }, () => {}),
    phoneApi.alerts().then(answer => {
      if (mine !== scope) return;
      alerts = (answer.alerts || []).filter((item: any) => ALERTS[item.kind])
        .map((item: any) => ({ id: "alert-" + item.id, text: ALERTS[item.kind], leadID: item.lead_id, link: "work/leads/" + item.lead_id, at: new Date(item.created_at).toISOString() }));
    }, () => {}),
  ]);
  if (mine === scope) show();
}

/** Takes one off the list at once; the server hears of it after. */
export async function readNotice(notice: Notice): Promise<void> {
  const id = notice.id.slice(notice.id.indexOf("-") + 1);
  if (notice.id.startsWith("alert-")) {
    alerts = alerts.filter(item => item.id !== notice.id);
    show();
    await phoneApi.alertSeen(id).catch(() => {});
    return;
  }
  list = list.filter(item => item.id !== notice.id);
  listUnread = Math.max(0, listUnread - 1);
  show();
  await noticeApi.read({ ids: [Number(id)] }).catch(() => {});
}
export async function readAllNotices(): Promise<void> {
  const seen = alerts;
  list = [];
  alerts = [];
  listUnread = 0;
  show();
  await Promise.all([
    noticeApi.read({ all: true }).catch(() => {}),
    ...seen.map(item => phoneApi.alertSeen(item.id.slice("alert-".length)).catch(() => {})),
  ]);
}

/** Follows them for a workspace and person ("" when signed out): now, every minute while the page is looked at, and when it is looked at again. */
export function startNotices(next: string): () => void {
  scope = next;
  list = alerts = [];
  listUnread = 0;
  show();
  if (!next) return () => {};
  const look = () => { if (document.visibilityState === "visible") void loadNotices(); };
  look();
  const timer = setInterval(look, 60_000);
  document.addEventListener("visibilitychange", look);
  return () => { clearInterval(timer); document.removeEventListener("visibilitychange", look); };
}
