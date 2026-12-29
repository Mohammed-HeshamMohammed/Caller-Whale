import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";

type Set = { buying: { stopped: boolean; reason: string; included: number | null; updated_by: string }; plan_included: number | null; paid_places?: number; paid_status?: string; open?: boolean };

/** Staff say how many numbers an agency's owner can take without paying, or stop it with a reason the owner reads (D440). */
export function NumberBuying({ auth, org, canManage, onIncluded }: { auth: Auth; org: string; canManage: boolean; onIncluded: (included: number | null) => void }) {
  const path = `/api/v1/platform/agencies/${org}/number-buying`;
  const [set, setSet] = useState<Set | null>(null);
  const [stopped, setStopped] = useState(false);
  const [reason, setReason] = useState("");
  const [included, setIncluded] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const show = (found: Set) => {
    setSet(found); setStopped(found.buying.stopped); setReason(found.buying.reason); setIncluded(found.buying.included === null ? "" : String(found.buying.included));
    const free = found.buying.included ?? found.plan_included;
    onIncluded(free === null ? null : free + (found.paid_places || 0));
  };
  useEffect(() => {
    let live = true;
    gatewayCall(auth, "GET", path).then(found => live && show(found), problem => live && setMessage(problem.message));
    return () => { live = false; };
  }, [auth, path]);
  const save = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true); setMessage("");
    try { show(await gatewayCall(auth, "PUT", path, { stopped, reason, included: included === "" ? null : Number(included) })); setMessage("Saved."); }
    catch (problem) { setMessage(problem instanceof Error ? problem.message : "That could not be saved."); }
    setBusy(false);
  };
  if (!set) return message ? <p className="notice" role="status">{message}</p> : null;
  const plan = set.plan_included === null ? "The plan's number can't be read now" : `The plan's: ${set.plan_included}`;
  return <details className="number-buying"><summary>The owner taking numbers: {set.open === false ? "closed for now: you give the numbers" : set.buying.stopped ? `stopped (${set.buying.reason})` : `up to ${set.buying.included ?? set.plan_included ?? "the plan's number"}`}{set.paid_places ? `, and it pays for ${set.paid_places} more` : ""}{set.paid_status === "past_due" ? " (unpaid this month)" : ""}</summary>
    {canManage ? <form className="phone-add" onSubmit={event => void save(event)}>
      <label><span>Numbers it may have</span><input type="number" min={0} max={200} value={included} placeholder={plan} onChange={event => setIncluded(event.target.value)} /></label>
      <label><span>The owner can take new ones</span><select value={stopped ? "no" : "yes"} onChange={event => setStopped(event.target.value === "no")}><option value="yes">Yes</option><option value="no">No, stop it</option></select></label>
      {stopped && <label><span>Why? The owner reads this.</span><input value={reason} maxLength={300} required onChange={event => setReason(event.target.value)} /></label>}
      <button type="submit" className="button raised" disabled={busy || (stopped && !reason.trim())}>Save</button>
      <small className="muted">Leave the number empty to use the plan's. If its owner took more than that, those are stopped after 7 days unless paid for; the ones staff gave stay.</small>
    </form> : <p className="muted">{plan}.</p>}
    {message && <p className="notice" role="status">{message}</p>}
  </details>;
}
