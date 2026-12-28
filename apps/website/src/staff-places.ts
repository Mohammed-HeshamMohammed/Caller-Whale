// Every page of the staff dashboard, and every tab and part of one, for its search. `part` is what the page itself calls it: the
// tab, then the heading under it (tests/staff-search.test.mjs checks that each is still called that). `words` are other names for it.
import type { AdminView } from "./Dashboard.tsx";
import { MANAGEMENT } from "./staff-layout.ts";
import { WORK_KINDS } from "./staff-work.ts";

export const VIEW_TITLES: Record<AdminView, string> = {
  overview: "Overview",
  team: "Platform team",
  members: "Members",
  person: "Person",
  reviews: "Reviews",
  agencies: "Agencies",
  switches: "Feature switches",
  work: "Work",
  health: "Customer health",
  usage: "Usage and money",
  signals: "Connections and checks",
  operations: "Calling and data",
  access: "Manage access",
  costs: "Costs and income",
  announcement: "Announcement",
  help: "Support and feedback",
  monitoring: "Monitoring",
  profile: "Profile",
  account: "Settings",
};

export type Place = { view: AdminView; title: string; words: string; part: string[]; work?: string };

const PAGE_WORDS: Partial<Record<AdminView, string>> = {
  overview: "home dashboard money people",
  team: "staff roles management",
  members: "people users accounts customers",
  reviews: "waiting inbox",
  agencies: "workspaces companies customers",
  switches: "flags early features",
  work: "tasks records today",
  usage: "billing revenue profit income costs",
  costs: "money expenses earnings revenue profit",
  signals: "missing settings",
  operations: "phone crm control",
  access: "permissions invite",
  monitoring: "server status grafana",
  profile: "my account name picture",
  account: "my account password",
};

/** [what the search shows, other words for it, the tab or heading to open, then a heading under that tab]. The title is the tab's name unless one is given. */
type Part = [title: string, words?: string, ...part: string[]];
const PARTS: Partial<Record<AdminView, Part[]>> = {
  overview: [["Revenue by month", "money income"], ["New members", "signups"], ["Customer costs this month", "money"], ["Running costs each month", "money"], ["Usage this month", "minutes credits"]],
  operations: [
    ["Live captions", "caption speed accuracy fastest level speech engine owner whole crm", "Captions and voicemail", "Live captions"],
    ["Voicemail detection", "voice mail answering machine detector telnyx own premium standard owner whole crm", "Captions and voicemail", "Voicemail detection"],
    ["Carrier and texting", "telnyx sms texts registration 10dlc"], ["Email standing", "bounces complaints"], ["Stops and limits", "stop calls texts cap legal hold"],
    ["Calling rules", "hours states area codes days"], ["Restores", "backup deleted"], ["Agencies to delete", "deletion remove"], ["Shared learning", "ai"], ["Practice agencies", "demo test simulator"],
  ],
  reviews: [["Account resets", "two-step lost authenticator"], ["Reported invitations", "spam"], ["Do-not-call", "dnc numbers"], ["Status page", "incident outage maintenance"], ["Breach notices", "security"]],
  health: [["First 90 days", "new agencies"], ["Plans ending", "renewals"]],
  usage: [["Money by month", "income costs profit left revenue"], ["Profit by agency", "money margin"], ["Payments", "failed past due"], ["Growth", "revenue churn cohorts"]],
  signals: [["What should report in", "jobs"], ["Settings that are missing", "environment"], ["Agency keys", "api"], ["Messages to other tools", "webhooks"], ["Connected apps", "ai assistants mcp"], ["One device, several accounts", "fraud"], ["Terms accepted", "legal"]],
  access: [["Invite someone to the management", "invitation staff"], ["Invitations", "waiting pending used ended"], ["Staff access review", "sign"], ["Access history", "log audit changes"], ["Agencies without an owner", "ownerless"], ["Agencies that let support in", "support access"]],
  costs: [["Add a cost or income", "running costs hosting tools staff pay expenses earnings"], ["Costs and income entered", "list remove"], ["Costs per customer", "price minute phone number payment fee stripe telnyx rates"]],
  announcement: [["Announcement banner", "top message"], ["Side tab", "home page"]],
  help: [["Support conversations", "chats tickets"], ["What's new", "release notes"], ["Help articles", "write"], ["Feedback", "ideas problems"]],
  monitoring: [["Server", "cpu memory ram disk"], ["Containers", "cpu memory ram docker"], ["Services", "up down"], ["Traffic", "requests slow"], ["Logs", "errors warnings"], ["Alerts", "alarms"], ["Grafana", "charts"]],
  account: [["Security", "password"], ["Two-step sign-in", "authenticator codes 2fa mfa", "Security", "Two-step sign-in"], ["Privacy", "tag who can see me"], ["My access", "your agencies signed-in devices data export"], ["Connections", "ai assistants tools"]],
  profile: [["Your username", ""], ["Personal details", "name birthday phone"], ["Connected accounts", "google apple microsoft"]],
};

/** The places this person has: what only the management has is left out for other staff. */
export function staffPlaces(canManage: boolean): Place[] {
  const views = (Object.keys(VIEW_TITLES) as AdminView[]).filter(view => view !== "person" && (canManage || !MANAGEMENT.includes(view)));
  return [
    ...views.map(view => ({ view, title: VIEW_TITLES[view], words: PAGE_WORDS[view] || "", part: [] })),
    ...views.flatMap(view => (view === "overview" && !canManage ? [] : PARTS[view] || []).map(([title, words = "", ...part]) => ({ view, title, words, part: part.length ? part : [title] }))),
    ...(canManage ? [{ view: "reviews" as const, title: "Approvals", words: "second person waiting", part: ["Approvals"] }, { view: "team" as const, title: "Give or change a role", words: "staff owner cofounder admin support", part: ["Give or change a role"] }] : []),
    ...WORK_KINDS.filter(kind => canManage || !kind.manage).map(kind => ({ view: "work" as const, title: kind.name, words: kind.about, part: [], work: kind.key })),
  ];
}
