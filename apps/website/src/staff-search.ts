import { VIEW_TITLES, type Place } from "./staff-places.ts";
import { kindOfWork } from "./staff-work.ts";

/** What the staff dashboard's search looks through: the lists its views already read. */
export type StaffLists = {
  agencies: { org_id: string; name: string; owner_name?: string; owner_email?: string }[];
  members: { id: string; name: string; email: string }[];
  staff: { name: string; email?: string; role: string }[];
  invitations: { id: string; email: string; card_name?: string; role: string; status?: string }[];
  chats: { id: string; subject: string; status: string }[];
  work: { id: string; kind: string; title: string; org_name?: string }[];
  articles: { slug: string; title: string; topic: string }[];
};
export type Found = { kind: "agency" | "person" | "staff" | "invitation" | "chat" | "work" | "article" | "place"; kindName: string; id: string; title: string; detail: string; place?: Place; kindKey?: string };

const LIMIT = 30;

/** Every page, part of a page and entry that has all the typed words: the ones whose title starts with them first, then those with all of them in
 * the title, pages before entries. */
export function findInStaffLists(lists: StaffLists, query: string, places: Place[] = []): Found[] {
  const typed = query.trim().toLowerCase();
  if (!typed) return [];
  const words = typed.split(/\s+/);
  const all: (Found & { words?: string })[] = [
    ...places.map(place => ({ kind: "place" as const, kindName: place.part.length || place.work ? "Part of a page" : "Page", id: `${place.view}-${place.title}`, title: place.title, detail: place.part.length || place.work ? [VIEW_TITLES[place.view], ...(place.part[0] && place.part[0] !== place.title ? [place.part[0]] : [])].join(" › ") : "Dashboard", words: place.words, place })),
    ...lists.agencies.map(a => ({ kind: "agency" as const, kindName: "Agency", id: a.org_id, title: a.name || "Unnamed agency", detail: [a.owner_name, a.owner_email].filter(Boolean).join(" · ") })),
    ...lists.members.map(m => ({ kind: "person" as const, kindName: "Member", id: m.id, title: m.name || m.email, detail: m.email })),
    ...lists.staff.filter(s => s.email).map(s => ({ kind: "staff" as const, kindName: "Staff", id: s.email!, title: s.name || s.email!, detail: s.email! })),
    ...lists.invitations.map(i => ({ kind: "invitation" as const, kindName: "Invitation", id: i.id, title: i.email || i.card_name || "Open link", detail: i.email && i.card_name ? i.card_name : "Management invitation" })),
    ...lists.chats.map(c => ({ kind: "chat" as const, kindName: c.status === "closed" ? "Closed conversation" : "Conversation", id: c.id, title: c.subject, detail: "Support" })),
    ...lists.work.map(item => ({ kind: "work" as const, kindName: kindOfWork(item.kind)?.name || "Work", id: item.id, title: item.title, detail: item.org_name || "Work", kindKey: item.kind })),
    ...lists.articles.map(article => ({ kind: "article" as const, kindName: "Help article", id: article.slug, title: article.title, detail: article.topic })),
  ];
  const rank = (title: string) => { const text = title.toLowerCase(); return text.startsWith(typed) ? 0 : words.every(word => text.includes(word)) ? 1 : 2; };
  return all.filter(entry => { const text = `${entry.title} ${entry.detail} ${entry.words ?? entry.id}`.toLowerCase(); return words.every(word => text.includes(word)); })
    .sort((a, b) => rank(a.title) - rank(b.title))
    .slice(0, LIMIT);
}
