/** What the staff dashboard's search looks through: the lists its views already read. */
export type StaffLists = {
  agencies: { org_id: string; name: string; owner_name?: string; owner_email?: string }[];
  members: { id: string; name: string; email: string }[];
  staff: { name: string; email?: string; role: string }[];
  invitations: { id: string; email: string; card_name?: string; role: string; status?: string }[];
  chats: { id: string; subject: string; status: string }[];
};
export type Found = { kind: "agency" | "person" | "staff" | "invitation" | "chat"; kindName: string; id: string; title: string; detail: string };

const LIMIT = 30;

/** Every entry that has all the typed words, the ones whose title starts with them first. */
export function findInStaffLists(lists: StaffLists, query: string): Found[] {
  const typed = query.trim().toLowerCase();
  if (!typed) return [];
  const words = typed.split(/\s+/);
  const all: Found[] = [
    ...lists.agencies.map(a => ({ kind: "agency" as const, kindName: "Agency", id: a.org_id, title: a.name || "Unnamed agency", detail: [a.owner_name, a.owner_email].filter(Boolean).join(" · ") })),
    ...lists.members.map(m => ({ kind: "person" as const, kindName: "Member", id: m.id, title: m.name || m.email, detail: m.email })),
    ...lists.staff.filter(s => s.email).map(s => ({ kind: "staff" as const, kindName: "Staff", id: s.email!, title: s.name || s.email!, detail: s.email! })),
    ...lists.invitations.map(i => ({ kind: "invitation" as const, kindName: "Invitation", id: i.id, title: i.email || i.card_name || "Open link", detail: i.email && i.card_name ? i.card_name : "Management invitation" })),
    ...lists.chats.map(c => ({ kind: "chat" as const, kindName: c.status === "closed" ? "Closed conversation" : "Conversation", id: c.id, title: c.subject, detail: "Support" })),
  ];
  return all.filter(entry => { const text = `${entry.title} ${entry.detail} ${entry.id}`.toLowerCase(); return words.every(word => text.includes(word)); })
    .sort((a, b) => Number(b.title.toLowerCase().startsWith(typed)) - Number(a.title.toLowerCase().startsWith(typed)))
    .slice(0, LIMIT);
}
