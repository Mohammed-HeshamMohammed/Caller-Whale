// Where each page of the staff dashboard has its link. Plain data, so a layout is one line to change.
import type { AdminView } from "./Dashboard.tsx";

export const DAILY: AdminView[] = ["overview", "work", "reviews"];
export const EVERYONE: AdminView[] = ["agencies", "members", "health", "help", "team", "operations"];
/** Pages only people who manage the platform have. */
export const MANAGEMENT: AdminView[] = ["usage", "costs", "access", "switches", "signals", "announcement", "monitoring"];
