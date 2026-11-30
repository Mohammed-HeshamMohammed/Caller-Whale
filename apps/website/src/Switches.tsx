import { useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { describeEntry, type HistoryEntry } from "./AccessHistory.tsx";
import { FEATURES } from "./Agencies.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";

type Agency = { org_id: string; name: string; owner_name: string; features: string[] };

/** The feature switches across agencies: each switch, every agency that has it on, and who changed it when. */
export function Switches({ request, auth, onAgency }: { request: Api; auth: Auth; onAgency: (org: string) => void }) {
  const [agencies, setAgencies] = useState<Agency[] | null>(null);
  const [everywhere, setEverywhere] = useState<string[]>([]);
  const [log, setLog] = useState<HistoryEntry[] | null>(null);
  const [again, setAgain] = useState(0);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [add, setAdd] = useState<Record<string, string>>({});
  const second = useSecondStep(auth, "Changing a switch needs a code entered just now.");
  useEffect(() => {
    request("GET", "/v1/admin/agencies").then(result => { setAgencies(result.agencies || []); setEverywhere(result.everywhere || []); }, error => { setAgencies([]); setMessage(error instanceof Error ? error.message : "Agencies could not be loaded."); });
    request("GET", "/v1/admin/access-log?days=730&action=staff.feature_set,feature.set_by_owner").then(result => setLog(result.entries || []), () => setLog([]));
  }, [again]);
  const set = (name: string, agency: Agency, on: boolean) => second.guard(async () => {
    setBusy(true); setMessage("");
    try { await request("PUT", `/v1/admin/workspaces/${agency.org_id}/features/${name}`, { on }); setMessage(`${agency.name || "The agency"}: ${on ? "on" : "off"}.`); setAdd({}); setAgain(n => n + 1); }
    catch (error) { if (needsSecondStep(error)) { setBusy(false); throw error; } setMessage(error instanceof Error ? error.message : "That could not be changed."); }
    setBusy(false);
  });
  if (!agencies) return <p className="muted" role="status">Loading…</p>;
  // A switch an agency still has on but this page has no words for is shown too, by its key.
  const names = [...new Set([...Object.keys(FEATURES), ...agencies.flatMap(agency => agency.features)])];
  return <section className="admin-manage card" aria-label="Feature switches">
    <div><span className="eyebrow">Switches</span><h2>Feature switches</h2><p className="muted">What is on for which agency. Owners can also turn early features on themselves.</p></div>
    {second.prompt}
    {message && <p className="notice" role="status">{message}</p>}
    {names.map(name => {
      const on = agencies.filter(agency => agency.features.includes(name));
      const off = agencies.filter(agency => !agency.features.includes(name));
      const chosen = off.find(agency => agency.org_id === add[name]);
      return <div key={name}>
        <h3>{FEATURES[name] || name} <span className="muted">{everywhere.includes(name) ? "on for everyone" : `${on.length} of ${agencies.length}`}</span></h3>
        {everywhere.includes(name) ? <p className="muted">This one is on for every agency by the server's settings, so an agency's own switch changes nothing.</p> : <>
          {on.length > 0 && <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Agency</th><th>Owner</th><th>Action</th></tr></thead><tbody>
            {on.map(agency => <tr key={agency.org_id}><td><button type="button" className="staff-text-button" onClick={() => onAgency(agency.org_id)}>{agency.name || "Unnamed agency"}</button></td><td>{agency.owner_name || "—"}</td><td><button type="button" className="staff-text-button" disabled={busy} onClick={() => void set(name, agency, false)}>Turn off</button></td></tr>)}
          </tbody></table></div>}
          {off.length > 0 && <div className="access-history-tools"><label>Turn on for<select value={add[name] || ""} onChange={event => setAdd({ ...add, [name]: event.target.value })}><option value="">Choose an agency</option>{off.map(agency => <option key={agency.org_id} value={agency.org_id}>{agency.name || agency.owner_name || agency.org_id}</option>)}</select></label><button type="button" className="button raised" disabled={busy || !chosen} onClick={() => chosen && void set(name, chosen, true)}>Turn on</button></div>}
        </>}
      </div>;
    })}
    <h3>Changes</h3>
    {log === null ? <p className="muted" role="status">Loading…</p> : log.length === 0 ? <p className="muted">No change is recorded yet.</p> : <ol className="access-history-list">{log.map(entry => <li key={String(entry.id)}><time>{new Date(entry.at * 1000).toLocaleString()}</time><span>{describeEntry(entry, "platform")}</span></li>)}</ol>}
  </section>;
}
