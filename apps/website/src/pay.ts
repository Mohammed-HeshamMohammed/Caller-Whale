// What the agency's owner can pay for online, and the sums shown before Stripe's page opens. The prices come from the billing service:
// they are exactly what Stripe charges, so nothing here holds a price of its own.
import { formatMinor } from "./currency.ts";

/** A plan on sale. per_person: price and minutes are for one person, and `people` is the fewest it is sold for. */
export type PlanForSale = { key: string; name: string; price_minor: number; currency: string; per_person: boolean; people: number; minutes: number };
/** open: some plan is on sale. buy: this workspace can buy one now. manage: Stripe's page for its card and invoices can be opened. */
export type Billing = { open: boolean; buy: boolean; manage: boolean; plans: PlanForSale[] };

export const MOST_PEOPLE = 1000;
const count = (people: number) => `${people.toLocaleString()} ${people === 1 ? "person" : "people"}`;

/** Who a plan is for: "1 person", "2 people", "3 or more people". */
export const whoFor = (plan: PlanForSale) => (plan.per_person ? `${plan.people} or more people` : count(plan.people));
export const priceWords = (plan: PlanForSale) => `${formatMinor(plan.price_minor, plan.currency)} a month${plan.per_person ? " for each person" : ""}`;
export const minutesWords = (plan: PlanForSale) => (plan.minutes > 0 ? `${plan.minutes.toLocaleString()} calling minutes a month${plan.per_person ? " each" : ""}` : "");

/** How many people a plan would be paid for when nothing was typed yet: everyone working now, and never fewer than it is sold for. */
export const startPeople = (plan: PlanForSale, working: number) => (plan.per_person ? Math.max(plan.people, working) : plan.people);

/** What the typed number means for a plan: the people paid for and the month's total, or what is wrong with it. */
export function order(plan: PlanForSale, typed: string): { people: number; total: string; problem: string } {
  const people = plan.per_person ? Number(typed) : plan.people;
  const total = (n: number) => formatMinor(plan.price_minor * (plan.per_person ? n : 1), plan.currency);
  if (plan.per_person && (!/^\d+$/.test(typed.trim()) || people < plan.people)) return { people: plan.people, total: total(plan.people), problem: `${plan.name} is for ${plan.people} people or more.` };
  if (people > MOST_PEOPLE) return { people: MOST_PEOPLE, total: total(MOST_PEOPLE), problem: `For more than ${MOST_PEOPLE.toLocaleString()} people, contact us.` };
  return { people, total: total(people), problem: "" };
}

/** Said when a plan covers fewer people than work in the agency now, or "". */
export const seatWarning = (covers: number, working: number) => (working > covers ? `${count(working)} use a seat now and this covers ${covers.toLocaleString()}. After paying you choose who keeps a seat; the others are suspended, not removed.` : "");

/** What came back in the address from Stripe's payment page: ?checkout=done or ?checkout=cancelled. */
export function cameBack(search: string): "done" | "cancelled" | "" {
  const said = new URLSearchParams(search).get("checkout");
  return said === "done" || said === "cancelled" ? said : "";
}
