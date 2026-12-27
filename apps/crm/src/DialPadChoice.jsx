import { useEffect, useState } from "react";
import { dialer, dialerBase } from "./remote/dialer.ts";
import { Card, Checkbox } from "./ui.jsx";

/** Who may call numbers that are not leads from the dial pad (D402): off until the owner or an admin turns it on for everyone or a team,
 * or a team lead for their team or themself. Only someone who may change it sees this. */
export function DialPadChoice({ notify, teams }) {
  const [pad, setPad] = useState(null);
  const [saving, setSaving] = useState(false);
  useEffect(() => {
    if (!dialerBase()) return undefined;
    let live = true;
    dialer.dialPad().then(value => live && setPad(value)).catch(() => {});
    return () => {
      live = false;
    };
  }, []);
  if (!pad?.can_change) return null;
  const change = async (who, on, team) => {
    if (saving) return;
    setSaving(true);
    try {
      setPad(await dialer.setDialPad(who, on, team?.id));
      const whose = who === "everyone" ? "everyone who calls" : who === "me" ? "you" : team.name;
      notify("Calls to numbers that are not leads are now " + (on ? "on" : "off") + " for " + whose);
    } catch (error) {
      notify("That could not be changed: " + (error?.message || "try again"));
    }
    setSaving(false);
  };
  const shown = pad.can_change_everyone ? teams : teams.filter(team => pad.leads.includes(team.id));
  return (
    <Card title="Dial pad" subtitle="Who may call numbers that are not leads. Do-not-call, calling hours and minutes apply to these calls too.">
      <div className="phone-number-teams">
        {pad.can_change_everyone && <Checkbox checked={pad.everyone} label="Everyone who calls" onChange={event => change("everyone", event.target.checked)} />}
        {!pad.everyone && (
          <>
            {shown.map(team => (
              <Checkbox key={team.id} checked={pad.teams.includes(team.id)} label={team.name} onChange={event => change("team", event.target.checked, team)} />
            ))}
            <Checkbox checked={pad.me} label="Me" onChange={event => change("me", event.target.checked)} />
          </>
        )}
      </div>
    </Card>
  );
}
