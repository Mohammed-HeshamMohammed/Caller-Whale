// How the chat and the dashboard work together. The chat opens a section and leaves words for a form there; the form takes them once and
// shows them, and the person presses its button. The chat itself never sends, saves or changes anything on an account.
import { useEffect, useRef, useState } from "react";
import type { Me } from "@callerwhale/auth-client";
import type { Access } from "./RoleBadges.tsx";

/** What kind of person is looking: all the assistant service is told, and what chooses the screens it offers. */
export type Audience = "visitor" | "member" | "lead" | "owner" | "staff";
export interface Viewer { me: Me | null | undefined; access: Access | null }

const STAFF = ["owner", "cofounder", "system_admin", "support", "viewer"];
const RUNS_PLATFORM = ["owner", "cofounder", "system_admin"];

/** The workspaces this person runs, in the order the dashboard lists them. Empty when their dashboard has no sections. */
export function runs(access: Access | null) {
  if (!access || STAFF.includes(access.platform_role) || !access.workspaces.some(space => space.business_owner || space.roles.includes("manager"))) return [];
  return access.workspaces.filter(space => space.business_owner || space.roles.includes("manager") || space.roles.includes("admin"));
}

const ownerOf = (space: Access["workspaces"][number]) => space.business_owner || space.roles.includes("admin");

export function audienceOf({ me, access }: Viewer, orgId = ""): Audience {
  if (!me || (me.mfa_enrolled === true && me.mfa_passed === false)) return "visitor"; // a sign-in still waiting for its second step
  if (access && STAFF.includes(access.platform_role)) return "staff";
  const spaces = runs(access);
  const space = spaces.find(item => item.org_id === orgId) || spaces[0];
  return !space ? "member" : ownerOf(space) ? "owner" : "lead";
}

/** The dashboard sections this person has, by the part of the address after the #. Each must exist in Dashboard.tsx or WorkspaceDashboard.tsx. */
export function sectionsFor(viewer: Viewer, orgId = ""): { key: string; label: string }[] {
  const list = (...items: [string, string][]) => items.map(([key, label]) => ({ key, label }));
  const audience = audienceOf(viewer, orgId);
  if (audience === "staff") {
    const manages = RUNS_PLATFORM.includes(viewer.access?.platform_role || "");
    return list(["overview", "Overview"], ["work", "Work"], ["reviews", "Reviews"], ["agencies", "Agencies"], ["members", "Members"], ["team", "Platform team"], ["health", "Customer health"], ["help", "Support and feedback"],
      ...(manages ? [["usage", "Usage and money"], ["costs", "Costs and income"], ["access", "Manage access"], ["monitoring", "Monitoring"]] as [string, string][] : []), ["account", "Settings"]);
  }
  const spaces = runs(viewer.access);
  const solo = (spaces.find(item => item.org_id === orgId) || spaces[0])?.roles.includes("solo");
  if (audience === "owner") return list(["overview", "Overview"], ["team", solo ? "Clients" : "Teams and members"], ["numbers", "Phone numbers"], ["invitations", "Invitations"], ["activity", "Activity"], ["support", "Support"], ["account", "Settings"]);
  if (audience === "lead") return list(["overview", "Overview"], ["team", "Your team"], ["invitations", "Invitations"], ["activity", "Activity"], ["account", "Settings"]);
  return audience === "member" ? list(["overview", "Your dashboard"]) : [];
}

// ---- words left for a form on the dashboard ----

export interface Asked {
  activity: { days: number };
  invite: { email: string; role: string };
  support: { subject: string; message: string };
  settings: { tab: string };
}
const EVENT = "cw-dashboard";
let waiting: Partial<Asked> = {};

export function leaveFor<K extends keyof Asked>(form: K, words: Asked[K]) {
  waiting = { ...waiting, [form]: words };
  dispatchEvent(new Event(EVENT));
}
/** Signing out: nothing one person typed may wait for the next. */
export function forgetDashboard() { waiting = {}; chosen = ""; }

/** Gives a form the words left for it, when it opens or while it is open. Each is given once. */
export function useAsked<K extends keyof Asked>(form: K, fill: (words: Asked[K]) => void) {
  const latest = useRef(fill);
  useEffect(() => { latest.current = fill; });
  useEffect(() => {
    const take = () => {
      const words = waiting[form];
      if (!words) return;
      delete waiting[form];
      latest.current(words);
    };
    take();
    addEventListener(EVENT, take);
    return () => removeEventListener(EVENT, take);
  }, [form]);
}

// ---- the workspace both are about, for someone who runs more than one ----

let chosen = "";
export function chooseWorkspace(orgId: string) {
  chosen = orgId;
  dispatchEvent(new Event(EVENT));
}
export const chosenWorkspace = () => chosen;
export function useWorkspace(): string {
  const [orgId, setOrgId] = useState("");
  useEffect(() => {
    const read = () => setOrgId(chosen);
    read();
    addEventListener(EVENT, read);
    return () => removeEventListener(EVENT, read);
  }, []);
  return orgId;
}
