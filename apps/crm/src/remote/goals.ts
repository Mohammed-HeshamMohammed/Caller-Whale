import { useSyncExternalStore } from "react";
import { api } from "./api.ts";

// The workspace's goals, shared by the cards that show them, the pop-up that sets them, and the reminder that stays until a first one
// is set. Only someone who may set the agency's goal (the server says who) is asked; callers never are.
type GoalsState = {
  data: any;
  error: string;
  editing: "" | "view" | "first" | "edit"; // the pop-up: closed, showing progress, asking for the first goal, or editing the goals
  prefill: GoalPrefill | null; // what the form opens with: a person to set a goal for, or a goal to change
};
/** Who ("agency", "team:<id>" or "user:<id>"), what to count, how often and the target the form starts with. */
export type GoalPrefill = { who?: string; metric?: string; period?: string; target?: number };

let state: GoalsState = { data: null, error: "", editing: "", prefill: null };
let scope = ""; // whose goals these are: the workspace and the person
let asked = 0;
const listeners = new Set<() => void>();
const set = (change: Partial<GoalsState>) => {
  state = { ...state, ...change };
  listeners.forEach(listener => listener());
};
const subscribe = (listener: () => void) => { listeners.add(listener); return () => { listeners.delete(listener); }; };

export const getGoals = () => state;
export const useGoals = (): GoalsState => useSyncExternalStore(subscribe, getGoals);

/** No goal is set and this person could set the agency's: the reminder shows until that changes. */
export const needsGoal = (data: any): boolean => Boolean(data?.can_set_agency) && (data.goals || []).length === 0;

/** May set the agency's goal, or a goal for a team they lead. */
export const canSetGoals = (data: any): boolean =>
  Boolean(data) && (data.can_set_agency || (data.people || []).some((person: any) => person.team_id && (data.managed_team_ids || []).includes(person.team_id)));

/** Anyone's progress can be shown: at least one person has a goal. */
export const hasProgress = (data: any): boolean => (data?.people || []).some((person: any) => person.goals.length > 0);

const laterKey = () => `callerwhale.goal-later.${scope}`;
const putOff = () => {
  try { return window.localStorage.getItem(laterKey()) === "yes"; } catch { return false; }
};

/** Reads the goals again. An answer for a workspace left meanwhile, or older than a newer question, is dropped. */
export async function loadGoals(): Promise<void> {
  const turn = ++asked;
  try {
    const data = await api.goals();
    if (turn === asked) set({ data, error: "" });
  } catch (reason: any) {
    if (turn === asked) set({ error: reason?.message || "Goals could not be loaded." });
  }
}

/** Starts over for a workspace and person ("" when signed out), and opens the pop-up once if its first goal is missing. */
export async function startGoals(next: string): Promise<void> {
  if (next === scope) return;
  scope = next;
  asked += 1;
  set({ data: null, error: "", editing: "", prefill: null });
  if (!next) return;
  await loadGoals();
  if (scope === next && needsGoal(state.data) && !putOff()) set({ editing: "first" });
}

export const openGoals = (prefill?: GoalPrefill | unknown) =>
  set({ editing: needsGoal(state.data) ? "first" : "edit", prefill: prefill && typeof prefill === "object" && !("nativeEvent" in prefill) ? (prefill as GoalPrefill) : null });

/** Opens the pop-up to check progress, with fresh numbers; with no goal yet, to set one. */
export function checkGoals(): void {
  if (!hasProgress(state.data)) return openGoals();
  set({ editing: "view" });
  void loadGoals();
}

/** Closes the pop-up. Put off, it does not open by itself again on this device; the reminder stays. */
export function closeGoals(): void {
  if (needsGoal(state.data)) {
    try { window.localStorage.setItem(laterKey(), "yes"); } catch { /* It opens again at the next start. */ }
  }
  set({ editing: "", prefill: null });
}
