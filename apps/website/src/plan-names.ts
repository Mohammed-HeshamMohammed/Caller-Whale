// What staff pages call a plan: its name as it is sold, not its key.
import { useEffect, useState } from "react";
import type { Api } from "./OwnerViews.tsx";
import { prettyRole } from "./roles.ts";

export const paymentNames: Record<string, string> = { trial: "Trial", free: "Free", manual: "Paid manually" };

/** "Solo (trial)" for a plan being tried, "Solo" for one that is not, "" for none. `names`: what the plans are sold as, by key. */
export function planText(names: Record<string, string>, plan?: string, status?: string): string {
  if (!plan) return "";
  const name = names[plan] || prettyRole(plan);
  return status === "trialing" && !/trial/i.test(name) ? `${name} (trial)` : name;
}

/** Every plan's name by its key; empty until they arrive, or when they cannot be read. */
export function usePlanNames(request: Api): Record<string, string> {
  const [names, setNames] = useState<Record<string, string>>({});
  useEffect(() => { request("GET", "/v1/admin/plans").then(result => setNames(Object.fromEntries((result?.plans || []).map((p: any) => [p.key, p.name]))), () => undefined); }, []);
  return names;
}
