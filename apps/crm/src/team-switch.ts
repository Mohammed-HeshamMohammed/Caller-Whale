// The team switch (WEB-03, D44, D78, D114, D180). A person in several teams of an agency, or a team lead running several, picks which
// team's leads the screens show, or "All my teams" with each lead marked with its team. It is a filter, not a lock: the server still
// lets them reach every lead they may see, an alert for another team's lead still arrives, and opening that lead switches to its team.
// The device remembers the last team used for each person and agency, and opens on it.

type Team = { id: string; name: string };

/** The teams the person is in or leads, with their names, in name order. Fewer than two: there is no switch. */
export function myTeams(state: any): Team[] {
  const ids: string[] = state?.remote?.teamIds || [];
  const names = new Map<string, string>((state?.remote?.teams || []).map((team: any) => [team.id, team.name]));
  return [...new Set(ids)].map(id => ({ id, name: names.get(id) || "Team" })).sort((a, b) => a.name.localeCompare(b.name));
}

/** Whether the switch shows: the person is in, or leads, two or more teams. */
export const hasTeamSwitch = (state: any) => myTeams(state).length > 1;

/** The team the screens are narrowed to: one of the person's teams, or "" for all of them. */
export function activeTeam(state: any): string {
  const chosen = state?.teamFilter || "";
  return chosen && hasTeamSwitch(state) && (state.remote?.teamIds || []).includes(chosen) ? chosen : "";
}

const key = (userId: string, orgId: string) => `callerwhale.team.${userId}.${orgId}`;

/** The last team this person used in this agency on this device ("" for all their teams). */
export function rememberedTeam(userId: string, orgId: string, storage: Storage | undefined = globalThis.localStorage): string {
  try {
    return storage?.getItem(key(userId, orgId)) || "";
  } catch {
    return "";
  }
}

export function rememberTeam(userId: string, orgId: string, team: string, storage: Storage | undefined = globalThis.localStorage) {
  try {
    if (team) storage?.setItem(key(userId, orgId), team);
    else storage?.removeItem(key(userId, orgId));
  } catch {
    // A browser that keeps nothing still switches; it only forgets the choice.
  }
}
