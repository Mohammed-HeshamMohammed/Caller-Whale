/** How many phone numbers each plan comes with: what the pricing page promises, and on Team two for each person paid for. */
const INCLUDED: Record<string, (people: number) => number> = { solo: () => 5, duo: () => 10, team: people => people * 2 };

/** How many numbers an agency should have; null when its plan does not say. */
export const numbersIncluded = (plan: string | undefined, people: number | undefined): number | null => (plan && INCLUDED[plan] ? INCLUDED[plan](Math.max(plan === "team" ? 3 : 1, people || 0)) : null);

export const phoneWords = (phone: string) => /^\+1\d{10}$/.test(phone) ? `(${phone.slice(2, 5)}) ${phone.slice(5, 8)}-${phone.slice(8)}` : phone;

/** What buying costs, once and each month, in the carrier's prices. */
export function orderTotal(numbers: { upfront_cost: string; monthly_cost: string }[]) {
  const sum = (key: "upfront_cost" | "monthly_cost") => numbers.reduce((total, number) => total + (Number(number[key]) || 0), 0).toFixed(2);
  return `$${sum("upfront_cost")} now and $${sum("monthly_cost")} a month`;
}

export type StaffNumber = { phone_number: string; user_id: string; assigned_to: string | null; team_id: string | null; default: boolean; resting: boolean; daily_limit: number; calls_today: number; calls: number; answered: number; health: string };

/** What is going on with a number, in a few words, and whether staff should look at it. */
export function numberState(number: StaffNumber): { words: string; look: boolean } {
  if (number.resting) return { words: "Resting", look: false };
  if (number.health === "watch") return { words: "Few people answer it: it may be labelled as spam", look: true };
  if (number.calls_today >= number.daily_limit) return { words: "Made its calls for today", look: true };
  return { words: "In use", look: false };
}

export const HISTORY_WORDS: Record<string, string> = { bought: "bought", given: "given", changed: "changed", taken_back: "taken back" };
