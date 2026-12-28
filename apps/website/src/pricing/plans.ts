// The plans and extras on the pricing page. Draft prices, chosen 2026-12-15 and 2026-12-16: docs/1-product/pricing-and-market.
export type Period = "monthly" | "yearly";
export interface Plan {
  id: string;
  name: string;
  who: string;
  text: string;
  /** Dollars a month, paid monthly or yearly. Left out while the price is not settled. */
  price?: Record<Period, number>;
  unit: string;
  /** Who the price covers, said under it when the unit alone is not enough. */
  covers?: string;
  /** People the plan starts at: seat prices are shown for this many too. */
  from?: number;
  includes: string[];
  /** False shows "Coming soon" and no button. */
  open: boolean;
}

export const PLANS: Plan[] = [
  {
    id: "solo", name: "Solo", who: "1 person who calls", text: "You do everything yourself, or you manage one caller.", open: true,
    price: { monthly: 199, yearly: 175 }, unit: "month",
    includes: ["Unlimited calling for one person, on one line", "Owners and managers who don't call are free", "4,000 credits a month for texts, lookups, AI and the map", "5 phone numbers", "Lists, skip tracing, leads map and AI campaigns", "The CRM, exports and backups"],
  },
  {
    id: "duo", name: "Duo", who: "2 people who call", text: "Two partners, or two callers and the managers above them.", open: true,
    price: { monthly: 299, yearly: 265 }, unit: "month", covers: "for both callers",
    includes: ["Everything in Solo, for two", "Unlimited calling, one line each", "6,500 credits a month, shared", "10 phone numbers"],
  },
  {
    id: "team", name: "Team", who: "3 or more people who call", text: "Roles for owners, team leads, callers, closers and researchers.", open: true,
    price: { monthly: 139, yearly: 122 }, unit: "person", covers: "a month for each person who calls", from: 3,
    includes: ["Everything in Duo, for each person", "3,500 credits a person a month, shared", "Roles, assignments and reports", "Free seats for clients and partners"],
  },
  {
    id: "pro", name: "Pro", who: "Teams that dial all day", text: "For callers who need more than one line at a time.", open: false, unit: "",
    includes: ["Everything in Team", "Multi-line dialing and voicemail drop", "Number health checks and rotation", "Custom roles and API access"],
  },
];

/** The plans side by side: the same facts as `includes`, one row each. */
export const COMPARE: { what: string; plans: Record<string, string> }[] = [
  { what: "Calling", plans: { solo: "Unlimited, one line", duo: "Unlimited, one line each", team: "Unlimited, one line each" } },
  { what: "Credits a month", plans: { solo: "4,000", duo: "6,500, shared", team: "3,500 a person, shared" } },
  { what: "Owners and managers who don't call", plans: { solo: "Free", duo: "Free", team: "Free" } },
  { what: "Who sees what", plans: { solo: "You see everything, or roles once you add people", duo: "Both see everything, or roles", team: "Roles, assignments and reports" } },
  { what: "Clients and partners", plans: { solo: "Free", duo: "Free", team: "Free" } },
  { what: "Moving to a bigger plan", plans: { solo: "Any time", duo: "Any time", team: "Any time" } },
  { what: "Lists, skip tracing, map, campaigns and CRM", plans: { solo: "Included", duo: "Included", team: "Included" } },
];

export const CREDIT_USES: [string, string][] = [
  ["1 text", "1 credit"],
  ["1 number lookup: carrier, line type and caller name", "1 credit"],
  ["1 number lookup with the name and address", "5 credits"],
  ["1 AI reply draft", "1 credit"],
  ["10 AI campaign emails", "1 credit"],
  ["1,000 leads imported or checked", "1 credit"],
  ["1 exact map location", "1 credit"],
];

export const EXTRAS: { name: string; price: number; per: string }[] = [
  { name: "1,000 credits", price: 25, per: "once" },
  { name: "5,000 credits", price: 99, per: "once" },
  { name: "10,000 credits", price: 179, per: "once" },
  { name: "Extra phone number", price: 3, per: "a month" },
  { name: "500,000 more active leads", price: 10, per: "a month" },
  { name: "Registering your business to text", price: 25, per: "once" },
];

/** What a year costs up front and what it saves against twelve monthly payments, for the fewest people the plan takes. */
export function yearly(plan: Plan) {
  if (!plan.price) return null;
  const people = plan.from ?? 1;
  return { upfront: plan.price.yearly * 12 * people, saves: (plan.price.monthly - plan.price.yearly) * 12 * people };
}

/** Where a plan's button goes while there is no checkout: the contact form, which reads the plan back from the address. */
export const planContact = (plan: Plan, period: Period) => `/contact?plan=${plan.id}&pay=${period}`;

/** What someone typed in the assistant before it opened the contact form. It stays in this tab: it is not put in the address. */
export interface Meeting { plan: string; when: string; people: string }
const MEETING = "cw-meeting";
export function saveMeeting(meeting: Meeting) {
  try { sessionStorage.setItem(MEETING, JSON.stringify(meeting)); } catch { /* Not remembered: they type it again in the form. */ }
}
export function readMeeting(): Meeting | null {
  try {
    const kept = JSON.parse(sessionStorage.getItem(MEETING) || "null");
    return kept && [kept.plan, kept.when, kept.people].every(value => typeof value === "string") ? kept : null;
  } catch {
    return null;
  }
}

/** The message the contact form starts with for that address, or null when it names no open plan. */
export function planRequest(search: string, meeting: Meeting | null = null): { plan: Plan; message: string } | null {
  const asked = new URLSearchParams(search);
  const plan = PLANS.find(p => p.id === asked.get("plan") && p.open);
  if (!plan?.price) return null;
  const said = meeting?.plan === plan.id ? meeting : null;
  const period: Period = asked.get("pay") === "yearly" ? "yearly" : "monthly";
  const price = `$${plan.price[period]} a month${plan.id === "team" ? " per person" : plan.id === "duo" ? " for both of us" : ""}`;
  return {
    plan,
    message: [
      `Hi, I would like to start the ${plan.name} plan, paid ${period} (${price}). Please arrange a meeting with me.`,
      "",
      ...(plan.from ? [`How many people we are: ${said?.people ?? ""}`] : []),
      `Days and times that suit me: ${said?.when ?? ""}`,
      "My time zone: ",
    ].join("\n"),
  };
}
