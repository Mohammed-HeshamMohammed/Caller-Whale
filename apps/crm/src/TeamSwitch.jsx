import { UsersThree } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { activeTeam, hasTeamSwitch, myTeams } from "./team-switch.ts";

/**
 * The team switch beside the agency name (D180): for a person in, or leading, several teams. It narrows what the screens show to one
 * team, or shows "All my teams" with each lead marked with its team (D78). People in one team see nothing here.
 */
export function TeamSwitch() {
  const { state, dispatch } = useCrm();
  if (!hasTeamSwitch(state)) return null;
  const teams = myTeams(state);
  return (
    <label className="team-switch" title="Which of your teams the screens show">
      <UsersThree size={16} weight="light" aria-hidden="true" />
      <span className="sr-only">Team</span>
      <select value={activeTeam(state)} onChange={event => dispatch({ type: "SET_TEAM", team: event.target.value })}>
        <option value="">All my teams</option>
        {teams.map(team => (
          <option key={team.id} value={team.id}>
            {team.name}
          </option>
        ))}
      </select>
    </label>
  );
}
