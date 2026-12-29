// What the website's dashboard and the CRM say about an agency's phone numbers, in one place so that they never say different things.

/** How many phone numbers each plan comes with: what the pricing page promises, and on Team two for each person paid for. */
const INCLUDED: Record<string, (people: number) => number> = { solo: () => 5, duo: () => 10, team: people => people * 2 };

/** How many numbers an agency should have; null when its plan does not say. */
export const numbersIncluded = (plan: string | undefined, people: number | undefined): number | null => (plan && INCLUDED[plan] ? INCLUDED[plan](Math.max(plan === "team" ? 3 : 1, people || 0)) : null);

/** What a phone number may be written with, for an input's `pattern`: seven digits or more, the marks people put between them, and an
 * extension. The server holds the same rule (phoneText and wholePhone in services/crm-core/opcheck.go). */
export const PHONE_PATTERN = String.raw`(?:(?=(?:\P{Nd}*\p{Nd}){7})[\p{Nd}\s\(\)\+\.,;:\/#\*\u2010-\u2015\-]*(?:(?:[Ee]xtension|[Ee]xt|x)[\.:\s]*\p{Nd}+)?)?`;

export const phoneWords = (phone: string) => /^\+1\d{10}$/.test(phone) ? `(${phone.slice(2, 5)}) ${phone.slice(5, 8)}-${phone.slice(8)}` : phone;

/** What one number costs, from Telnyx's own way of writing it ("1.00000"). */
export const numberPrice = (number: { upfront_cost?: string; monthly_cost?: string }) => `$${(Number(number.upfront_cost) || 0).toFixed(2)} once, $${(Number(number.monthly_cost) || 0).toFixed(2)} a month`;

/** What buying costs, once and each month, in the carrier's prices. */
export function orderTotal(numbers: { upfront_cost: string; monthly_cost: string }[]) {
  const sum = (key: "upfront_cost" | "monthly_cost") => numbers.reduce((total, number) => total + (Number(number[key]) || 0), 0).toFixed(2);
  return `$${sum("upfront_cost")} now and $${sum("monthly_cost")} a month`;
}

export type StaffNumber = { phone_number: string; user_id: string; assigned_to: string | null; team_id: string | null; default: boolean; resting: boolean; daily_limit: number; calls_today: number; calls: number; answered: number; health: string; held?: boolean; locked?: boolean; lock_reason?: string; by_agency?: boolean; unpaid?: boolean; ends_at?: string | null; move_code_until?: string | null; moving?: boolean };
export type NumberEvent = { at: string; phone_number: string; action: string; staff: string; note?: string };

export const dayWords = (at: string) => new Date(at).toLocaleDateString("en-US", { month: "long", day: "numeric" });

/** What is going on with a number, in a few words, and whether staff should look at it. */
export function numberState(number: StaffNumber): { words: string; look: boolean } {
  if (number.moving) return { words: "On its way to another agency", look: false };
  if (number.locked) return { words: `Locked by Caller Whale: ${number.lock_reason}`, look: true };
  if (number.unpaid) return { words: "Stopped: not paid for", look: true };
  if (number.ends_at) return { words: `${number.held ? "On hold. " : ""}Given back: leaves on ${dayWords(number.ends_at)}`, look: false };
  if (number.held) return { words: "On hold", look: false };
  if (number.resting) return { words: "Resting", look: false };
  if (number.health === "watch") return { words: "Few people answer it: it may be labelled as spam", look: true };
  if (number.calls_today >= number.daily_limit) return { words: "Made its calls for today", look: true };
  return { words: "In use", look: false };
}

export const HISTORY_WORDS: Record<string, string> = { moving: "given a code to move to another agency", not_moving: "kept here after all", moved_out: "moved to another agency", moved_in: "moved here from another agency", bought: "bought", given: "given", changed: "changed", taken_back: "taken back", held: "put on hold", released: "used again", locked: "locked", unlocked: "unlocked", freed: "opened to everyone", unpaid: "stopped because it was not paid for", covered: "used again, now that it is covered,", giving_back: "being given back", kept: "kept after all", given_back: "given back" };

/** A number's calls as staff see them: the other side is its last four digits, and who called or answered is one of the agency's people. */
export type NumberCall = { id: string; at: string; direction: string; user_id: string | null; other: string; result: string; seconds: number };
export type NumberCalls = { days: number; out: number; in: number; answered: number; minutes: number; calls: NumberCall[]; more: boolean };
const RESULT_WORDS: Record<string, string> = { live: "On now", answered: "Answered", voicemail: "Voicemail", refused: "Refused by the phone company", missed: "Missed", no_answer: "No answer" };

/** How a call went and, when people talked, for how long. */
export const callWords = (call: NumberCall) => `${RESULT_WORDS[call.result] || call.result}${call.seconds && call.result !== "live" ? ` · ${Math.floor(call.seconds / 60)}:${String(call.seconds % 60).padStart(2, "0")}` : ""}`;

/** What a number did in its last days. */
export const callsDone = (done: NumberCalls) => {
  const some = (n: number, word: string) => `${n.toLocaleString("en-US")} ${word}${n === 1 ? "" : "s"}`;
  return done.out + done.in === 0 ? `No calls in the last ${done.days} days.` : `Last ${done.days} days: ${some(done.out, "call")} made, ${done.in.toLocaleString("en-US")} came in, ${done.answered.toLocaleString("en-US")} answered, ${some(done.minutes, "minute")} talked.`;
};

/** The code a number's owner gives the owner of another agency (D444). */
export type MoveCode = { phone_number: string; code: string; expires_at: string };
/** What came of a move: arrived, or still waiting for the carriers. `from`: the agency that had it. */
export type Moved = { phone_number: string; arrived: boolean; from: string };

/** Under a number's state while a code to move it still works, or "". */
export const moveWords = (number: StaffNumber) => (number.move_code_until && !number.moving ? `Its moving code works until ${dayWords(number.move_code_until)}` : "");

/** What an owner is told after typing in a code. */
export const movedWords = (moved: Moved) => moved.arrived
  ? `${phoneWords(moved.phone_number)} is yours now, from ${moved.from}. Everyone in your agency can call from it.`
  : `${phoneWords(moved.phone_number)} is on its way from ${moved.from}. The phone companies first take it off that agency's texting; then it appears in your list by itself.`;

/** A code as it is typed: letters and digits, in two halves. */
export const tidyMoveCode = (typed: string) => { const code = typed.toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, 10); return code.length > 5 ? `${code.slice(0, 5)}-${code.slice(5)}` : code; };

/** One line of a number's history. */
export const eventWords = (event: NumberEvent) => `${phoneWords(event.phone_number)} ${HISTORY_WORDS[event.action] || event.action} by ${event.staff}${event.note ? `: ${event.note}` : ""}`;

/** What an agency is told about taking numbers its plan comes with (D440). */
export type Buying = { included?: number; stopped?: boolean; reason?: string; unavailable?: boolean; free?: number; to_pay?: { quantity: number; now_minor: number }; not_covered?: NotCovered; paid?: PaidNumbers };
/** Numbers the agency took that its plan and payments no longer cover (D442). pay_for: how many one payment covers. */
export type NotCovered = { how_many: number; stops_at: string; leaves_at: string; pay_for: number; now_minor: number };
/** Numbers past the plan's, paid by the month (D441). open: there is a payment provider, so more can be bought. */
export type PaidNumbers = { open: boolean; price_minor: number; currency: string; places: number; most: number; status: string; order: PaidOrder | null; next_places?: number | null; period_end?: string | null };
export type PaidOrder = { id: string; state: "awaiting_payment" | "paid" | "choosing" | "refunding" | "refunded"; quantity: number; url: string; unused: number; refund_minor: number; choose_until: string | null };
export type NumberOrder = { id: string; state: "reserved" | "buying" | "done" | "failed" | "released"; phone_numbers: string[]; missed: string[]; expires_at: string | null };

/** How many more numbers the agency can take without paying. */
export const numbersLeft = (buying: Buying | undefined, has: number) => (!buying || buying.stopped ? 0 : Math.max((buying.free ?? buying.included ?? 0) - has, 0));

/** How many more it can pay for now. None while an order is open or a month is unpaid. */
export function numbersToBuy(buying: Buying | undefined): number {
  const paid = buying?.paid;
  if (!paid?.open || buying?.stopped || paid.status === "past_due" || (paid.order && paid.order.state !== "refunded")) return 0;
  return Math.max(paid.most - paid.places, 0);
}

export const money = (minor: number, currency: string) => new Intl.NumberFormat("en-US", { style: "currency", currency }).format(minor / 100);

/** What to tell the owner about numbers that were paid for, or "". */
export function paidWords(paid: PaidNumbers | undefined): string {
  const order = paid?.order;
  if (!paid || !order) return "";
  const missed = order.unused === 1 ? "1 number you paid for was" : `${order.unused} numbers you paid for were`;
  switch (order.state) {
    case "paid": return "Paid. We are getting your numbers now. This can take a few minutes; you can leave this page.";
    case "choosing": return `${missed} gone by the time we asked. Pick ${order.unused === 1 ? "another" : "others"} at no extra cost${order.choose_until ? ` before ${new Date(order.choose_until).toLocaleString("en-US", { weekday: "long", hour: "numeric", minute: "2-digit" })}` : ""}, or the money goes back to your card.`;
    case "refunding": return "The money for the numbers you did not get is going back to your card.";
    case "refunded": return `${money(order.refund_minor, paid.currency)} went back to your card for numbers you did not get. Banks take a few days to show it.`;
    default: return "";
  }
}

/** What the owner is told while something is not paid (D442), or "". */
export function dueWords(buying: Buying | undefined, now = Date.now()): string {
  const due = buying?.not_covered, late = buying?.paid?.status === "past_due" ? "This month's payment for your extra numbers did not go through. " : "";
  if (!due) return late.trim();
  const one = due.how_many === 1, these = one ? "1 of your numbers" : `${due.how_many} of your numbers`;
  if (now < Date.parse(due.stops_at)) return `${late}${these} will stop on ${dayWords(due.stops_at)}: your plan and payments no longer cover ${one ? "it" : "them"}. Those you give back stop first, then the newest.`;
  return `${late}${these} stopped: no call or text goes out from ${one ? "it" : "them"}, because nothing covers ${one ? "it" : "them"}. After ${dayWords(due.leaves_at)} ${one ? "it leaves" : "they leave"} your agency for good.`;
}

/** How the agency's last order ended, or "" when there is nothing to say. */
export function orderEnded(order: NumberOrder | null | undefined): string {
  if (!order || (order.state !== "done" && order.state !== "failed") || !order.missed.length) return "";
  const missed = order.missed.map(phoneWords).join(", ");
  return order.state === "failed" ? `The phone company could not give you ${missed}. Nothing was taken from your plan: pick another.` : `${missed} was gone by then. The others are yours; pick another in its place.`;
}

/** Who uses a number, as the value of its menu: "all", "team:<id>" or "person:<id>". */
export const usedBy = (number: StaffNumber) => (number.assigned_to ? `person:${number.assigned_to}` : number.team_id ? `team:${number.team_id}` : "all");
export function usedByAsk(value: string): { assigned_to: string; team_id: string } {
  const [kind, id] = value.split(":");
  return { assigned_to: kind === "person" ? id : "", team_id: kind === "team" ? id : "" };
}

// ---- finding a number to take or buy (D445) ----

export type NumberSearch = { area: string; city: string; state: string; digits: string; where: "contains" | "starts" | "ends" };
export const NO_SEARCH: NumberSearch = { area: "", city: "", state: "", digits: "", where: "contains" };

export const US_STATES: [string, string][] = "AL Alabama,AK Alaska,AZ Arizona,AR Arkansas,CA California,CO Colorado,CT Connecticut,DE Delaware,DC District of Columbia,FL Florida,GA Georgia,HI Hawaii,ID Idaho,IL Illinois,IN Indiana,IA Iowa,KS Kansas,KY Kentucky,LA Louisiana,ME Maine,MD Maryland,MA Massachusetts,MI Michigan,MN Minnesota,MS Mississippi,MO Missouri,MT Montana,NE Nebraska,NV Nevada,NH New Hampshire,NJ New Jersey,NM New Mexico,NY New York,NC North Carolina,ND North Dakota,OH Ohio,OK Oklahoma,OR Oregon,PA Pennsylvania,RI Rhode Island,SC South Carolina,SD South Dakota,TN Tennessee,TX Texas,UT Utah,VT Vermont,VA Virginia,WA Washington,WV West Virginia,WI Wisconsin,WY Wyoming"
  .split(",").map(state => [state.slice(0, 2), state.slice(3)]);

/** One part of the search changed, kept to what can be looked for. After an area code there are 7 digits left; a whole number has 10. */
export function changeSearch(search: NumberSearch, change: Partial<NumberSearch>): NumberSearch {
  const next = { ...search, ...change };
  next.area = next.area.replace(/\D/g, "").slice(0, 3);
  next.digits = next.digits.replace(/\D/g, "").slice(0, next.area ? 7 : 10);
  return next;
}

/** Whether there is something to look for, and nothing half typed. */
export const canSearch = (search: NumberSearch) =>
  Boolean(search.area || search.city.trim() || search.state || search.digits) && [0, 3].includes(search.area.length) && search.digits.length !== 1 && search.city.trim().length !== 1;

export function searchQuery(search: NumberSearch): string {
  const query = new URLSearchParams();
  for (const [name, value] of [["area_code", search.area], ["city", search.city.trim()], ["state", search.state], ["digits", search.digits], ["where", search.digits && search.where]]) if (value) query.set(name, value);
  return query.toString();
}

/** What was looked for: "in Austin, TX with area code 512, ending in 77". */
export function searchWords(search: NumberSearch): string {
  const place = [search.city.trim(), search.city.trim() ? search.state : US_STATES.find(([code]) => code === search.state)?.[1]].filter(Boolean).join(", ");
  const digits = search.digits && `${{ contains: "with", starts: search.area ? "then" : "starting with", ends: "ending in" }[search.where]} ${search.digits}`;
  return [[place && `in ${place}`, search.area && `with area code ${search.area}`].filter(Boolean).join(" "), digits].filter(Boolean).join(", ");
}

/** What to say above or instead of the numbers found. */
export const foundWords = (search: NumberSearch, count: number, close?: boolean) =>
  !count ? `No numbers ${searchWords(search)} right now, and nothing close. Ask for less, or try another place.`
    : close ? `No numbers ${searchWords(search)} right now. These come close:`
      : "";
