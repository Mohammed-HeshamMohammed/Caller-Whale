import { useEffect, useState } from "react";
import { Link } from "./nav.tsx";
import { PageHead } from "./ui.tsx";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

// The public status page and the outage banner (D235). Both read GET /v1/status from the auth service.

type Part = { id: string; name: string; state: "up" | "degraded" | "down"; since: number | null };
type Incident = { id: string; components: string[]; severity: "degraded" | "down"; title: string; message: string; started_at: number; resolved_at: number | null; updates: { at: number; message: string }[] };
type Maintenance = { id: string; components: string[]; title: string; message: string; starts_at: number; ends_at: number };
type Status = { maintenance?: Maintenance[]; parts: Part[]; open: Incident[]; past: Incident[]; banner: { title: string; severity: string; link: string } | null };

let loading: Promise<Status | null> | null = null;
export const loadStatus = (authBase: string, fresh = false) => {
  if (fresh || !loading) loading = steadyFetch(`${authBase}/v1/status`).then(res => (res.ok ? (res.json() as Promise<Status>) : null), () => null);
  return loading;
};

const when = (seconds: number) => new Date(seconds * 1000).toLocaleString();
export const STATE_WORDS = { up: "Working", degraded: "Slow or partly working", down: "Not working" };

/** The banner every page shows while something is not working; it links to the status page. */
export function OutageBanner({ authBase }: { authBase: string }) {
  const [banner, setBanner] = useState<Status["banner"]>(null);
  useEffect(() => {
    let live = true;
    const check = () => loadStatus(authBase, true).then(s => { if (live) setBanner(s?.banner ?? null); });
    check();
    const timer = window.setInterval(check, 120000);
    return () => { live = false; window.clearInterval(timer); };
  }, [authBase]);
  if (!banner) return null;
  return (
    <div className={`announcement announcement-warning`} role="status">
      <span>{banner.title}</span> <Link to="/status">See the status</Link>
    </div>
  );
}

/** The public status page: each part of Caller Whale, what is happening now, and the last 30 days. */
export function StatusPage({ authBase }: { authBase: string }) {
  const [status, setStatus] = useState<Status | null | undefined>(undefined);
  useEffect(() => {
    let live = true;
    loadStatus(authBase, true).then(s => { if (live) setStatus(s); });
    return () => { live = false; };
  }, [authBase]);
  if (status === undefined) return <PageHead title="Status"><p className="lead" role="status">Checking…</p></PageHead>;
  if (status === null) return <PageHead title="Status" lead="The status cannot be read right now. If Caller Whale is not working for you, please try again in a few minutes." />;
  const allUp = status.parts.every(p => p.state === "up");
  return (
    <>
    <PageHead eyebrow="Status" title={allUp ? "Everything" : "Some parts of Caller Whale are not working as they should."} accent={allUp ? "is working." : undefined} />
    <section className="section status-page">
      <ul className="status-parts">
        {status.parts.map(p => (
          <li key={p.id} className={`status-${p.state}`}>
            <strong>{p.name}</strong> <span>{STATE_WORDS[p.state]}</span>{p.since && p.state !== "up" ? <span className="muted"> since {when(p.since)}</span> : null}
          </li>
        ))}
      </ul>
      {status.open.length > 0 && <h2>Now</h2>}
      {status.open.map(i => <IncidentCard key={i.id} incident={i} />)}
      {(status.maintenance || []).length > 0 && <h2>Planned maintenance</h2>}
      {(status.maintenance || []).map(m => <article key={m.id} className="status-incident"><h3>{m.title}</h3><p className="muted">{when(m.starts_at)} to {when(m.ends_at)}{m.starts_at * 1000 < Date.now() ? " · going on now" : ""}</p>{m.message && <p>{m.message}</p>}</article>)}
      <h2>The last 30 days</h2>
      {status.past.length === 0 ? <p className="muted">Nothing went wrong.</p> : status.past.map(i => <IncidentCard key={i.id} incident={i} />)}
      <p className="muted">Signed in, you can choose to get an email when something is down, in your account settings.</p>
    </section>
    </>
  );
}

function IncidentCard({ incident }: { incident: Incident }) {
  return (
    <article className="status-incident">
      <h3>{incident.title}</h3>
      <p className="muted">{when(incident.started_at)}{incident.resolved_at ? ` to ${when(incident.resolved_at)}` : " · still going on"}</p>
      {incident.message && <p>{incident.message}</p>}
      {incident.updates.map(u => <p key={u.at}><span className="muted">{when(u.at)}:</span> {u.message}</p>)}
    </article>
  );
}

/** The "This wasn't me" link from a new-device email: it signs that device out and emails a password reset link. */
export function NotMe({ authBase }: { authBase: string }) {
  const [message, setMessage] = useState("Signing that device out…");
  useEffect(() => {
    const token = new URLSearchParams(window.location.search).get("token") || "";
    steadyFetch(`${authBase}/v1/sessions/not-me`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ token }) })
      .then(res => res.json().then(body => ({ ok: res.ok, body })))
      .then(({ ok, body }) => setMessage(ok ? body.message : (typeof body.error === "string" ? body.error : body.error?.message) || "This link was used or has expired."),
        () => setMessage("We could not reach Caller Whale. Try the link again in a moment."));
  }, [authBase]);
  return <section className="form-wrap"><h1>This wasn't me</h1><p role="status">{message}</p></section>;
}
