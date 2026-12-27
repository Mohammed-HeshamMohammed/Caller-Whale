// What the agency's owner can pay for online, and the sums shown before Stripe's page opens. The prices come from the billing service:
// they are exactly what Stripe charges, so nothing here holds a price of its own.
import { formatMinor } from "./currency.ts";

/** A plan on sale. per_person: price and minutes are for one person, and `people` is the fewest it is sold for. */
export type PlanForSale = { key: string; name: string; price_minor: number; currency: string; per_person: boolean; people: number; minutes: number };
/** The plan a workspace pays for through Stripe, and for how many people who call. */
export type PaidFor = { plan: string; people: number };
/** open: some plan is on sale. buy: this workspace can buy one now. manage: Stripe's page for its card and invoices can be opened.
 * has: what it pays for now, when it can move up from it. */
export type Billing = { open: boolean; buy: boolean; manage: boolean; has?: PaidFor; plans: PlanForSale[] };

export const MOST_PEOPLE = 1000;
const count = (people: number) => `${people.toLocaleString()} ${people === 1 ? "person" : "people"}`;

/** Who a plan is for: "1 person who calls", "2 people who call", "3 or more people who call". */
export const whoFor = (plan: PlanForSale) => (plan.per_person ? `${plan.people} or more people who call` : `${count(plan.people)} who ${plan.people === 1 ? "calls" : "call"}`);
export const priceWords = (plan: PlanForSale) => `${formatMinor(plan.price_minor, plan.currency)} a month${plan.per_person ? " for each person" : ""}`;
export const minutesWords = (plan: PlanForSale) => (plan.minutes > 0 ? `${plan.minutes.toLocaleString()} calling minutes a month${plan.per_person ? " each" : ""}` : "");

/** The plans bigger than the one paid for, each with the fewest people that makes it bigger: never fewer people than now, and always more
 * a month. More people on the same plan is one of them when it is sold per person. Billing checks the same. */
export function upgrades(plans: PlanForSale[], has: PaidFor): PlanForSale[] {
  const now = plans.find(plan => plan.key === has.plan);
  const paying = now ? now.price_minor * (now.per_person ? has.people : 1) : 0;
  return plans.flatMap(plan => {
    if (!plan.per_person) return plan.people >= has.people && plan.price_minor > paying ? [plan] : [];
    const people = Math.max(plan.people, has.people, Math.floor(paying / plan.price_minor) + 1);
    return people <= MOST_PEOPLE ? [{ ...plan, people }] : [];
  });
}

/** How many people a plan would be paid for when nothing was typed yet: everyone who calls now, and never fewer than it is sold for. */
export const startPeople = (plan: PlanForSale, calling: number) => (plan.per_person ? Math.max(plan.people, calling) : plan.people);

/** What the typed number means for a plan: the people paid for and the month's total, or what is wrong with it. more: they pay for a plan
 * already, so plan.people is the fewest that is an upgrade. */
export function order(plan: PlanForSale, typed: string, more = false): { people: number; total: string; problem: string } {
  const people = plan.per_person ? Number(typed) : plan.people;
  const total = (n: number) => formatMinor(plan.price_minor * (plan.per_person ? n : 1), plan.currency);
  if (plan.per_person && (!/^\d+$/.test(typed.trim()) || people < plan.people)) return { people: plan.people, total: total(plan.people), problem: more ? `Choose ${plan.people.toLocaleString()} people or more to upgrade.` : `${plan.name} is for ${plan.people} people or more.` };
  if (people > MOST_PEOPLE) return { people: MOST_PEOPLE, total: total(MOST_PEOPLE), problem: `For more than ${MOST_PEOPLE.toLocaleString()} people, contact us.` };
  return { people, total: total(people), problem: "" };
}

/** Said when a plan covers fewer people than use a seat now, or "". */
export const seatWarning = (covers: number, calling: number) => (calling > covers ? `${count(calling)} use a seat now and this covers ${covers.toLocaleString()}. After paying you choose who keeps a seat: managers can stop making calls and stay, and the others are suspended, not removed.` : "");

/** What came back in the address from Stripe's pages: ?checkout=done, ?checkout=cancelled, or ?checkout=changed after an upgrade. */
export function cameBack(search: string): "done" | "cancelled" | "changed" | "" {
  const said = new URLSearchParams(search).get("checkout");
  return said === "done" || said === "cancelled" || said === "changed" ? said : "";
}
