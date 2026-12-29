import { createContext, useContext, useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { features } from "../content/features.ts";
import { helpArticles, searchHelp, withWritten, type HelpArticle } from "../content/help.ts";
import { hasCrmAccess } from "../crm-access.ts";
import { audienceOf, runs, sectionsFor, useWorkspace, type Viewer } from "../dashboard-link.ts";
import { Link } from "../nav.tsx";
import { COMPARE, CREDIT_USES, EXTRAS, PLANS, type Period } from "../pricing/plans.ts";
import { RoleBadges } from "../RoleBadges.tsx";
import { workspaceRoleName } from "../roles.ts";
import { loadStatus, STATE_WORDS } from "../Status.tsx";
import { Loading, StatusBadge } from "../ui.tsx";
import { authCall, isWorking, loadActivity, percent, planWords, takesSeat, type Members, type Plan } from "../workspace-data.ts";
import type { Room } from "./a2ui.ts";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

// The parts of a surface that hold something of this page's: prices, features, help, and the signed-in person's own account. The
// assistant names the part; the page fills it in, so none of it is sent to the assistant. Each shows more when there is more room.

export interface Chat extends Viewer {
  auth: Auth;
  authBase: string;
  room: Room;
  /** False on a phone, and when the chat is as big as it gets. */
  canGrow: boolean;
  grow: (to: "wide" | "full") => void;
}
export const ChatContext = createContext<Chat | null>(null);
export const useChat = () => useContext(ChatContext)!;

const byRoom = <T,>(room: Room, small: T, medium: T, large: T) => ({ small, medium, large })[room];

/** Something loaded for the person signed in now. `key` names what: a new key loads again. */
function useLoaded<T>(key: string, load: () => Promise<T>) {
  const [state, setState] = useState<{ data?: T; error?: string }>({});
  useEffect(() => {
    if (!key) return;
    let live = true;
    setState({});
    load().then(data => live && setState({ data }), cause => live && setState({ error: cause instanceof Error ? cause.message : "That could not be loaded." }));
    return () => { live = false; };
  }, [key]);
  return state;
}

const Waiting = ({ error, children = "Loading…" }: { error?: string; children?: string }) => (error ? <p className="fine" role="alert">{error}</p> : <Loading rows={2}>{children}</Loading>);
const SignedOut = () => <p className="fine">Sign in to see this. <Link to="/signin">Sign in</Link></p>;

export function PlanCard({ id, pay, compact }: { id: unknown; pay: string; compact: boolean }) {
  const { room } = useChat();
  const plan = PLANS.find(p => p.id === id);
  if (!plan?.price) return null;
  const period: Period = pay === "yearly" ? "yearly" : "monthly";
  return (
    <div className="a2ui-plan">
      <p><strong>{plan.name}</strong><span>{plan.who}</span></p>
      <p className="a2ui-price">${plan.price[period]}<span> / {plan.unit}{plan.from ? " a month" : plan.covers ? ` ${plan.covers}` : ""}</span></p>
      <p className="fine">Paid {period}</p>
      {!compact && <ul className="ticks small">{plan.includes.slice(0, byRoom(room, 3, 4, 5)).map(item => <li key={item}>{item}</li>)}</ul>}
    </div>
  );
}

export function PlanTable({ pay }: { pay: string }) {
  const period: Period = pay === "yearly" ? "yearly" : "monthly";
  const open = PLANS.filter(plan => plan.open && plan.price);
  return (
    <div className="a2ui-table"><table>
      <thead><tr><td />{open.map(plan => <th key={plan.id} scope="col">{plan.name}</th>)}</tr></thead>
      <tbody>
        <tr><th scope="row">Price, paid {period}</th>{open.map(plan => <td key={plan.id}>${plan.price![period]} a month{plan.from ? " a person" : ""}</td>)}</tr>
        <tr><th scope="row">Who it is for</th>{open.map(plan => <td key={plan.id}>{plan.who}</td>)}</tr>
        {COMPARE.map(row => <tr key={row.what}><th scope="row">{row.what}</th>{open.map(plan => <td key={plan.id}>{row.plans[plan.id]}</td>)}</tr>)}
      </tbody>
    </table></div>
  );
}

export function PriceList({ what }: { what: unknown }) {
  const rows = what === "credits" ? CREDIT_USES : what === "extras" ? EXTRAS.map((extra): [string, string] => [extra.name, `$${extra.price} ${extra.per}`]) : [];
  return (
    <section className="a2ui-prices">
      <strong>{what === "credits" ? "What a credit buys" : "Extras"}</strong>
      <dl>{rows.map(([name, price]) => <div key={name}><dt>{name}</dt><dd>{price}</dd></div>)}</dl>
    </section>
  );
}

export function FeatureList() {
  const { room } = useChat();
  return (
    <ul className={`a2ui-features is-${room}`}>
      {features.map(feature => (
        <li key={feature.slug}>
          <Link to={`/features/${feature.slug}`}>{feature.title}</Link> <StatusBadge status={feature.status} />
          {room !== "small" && <p>{feature.short}</p>}
          {room === "large" && <ul className="ticks small">{feature.points.slice(0, 2).map(point => <li key={point}>{point}</li>)}</ul>}
        </li>
      ))}
    </ul>
  );
}

export function HelpResults({ query }: { query: string }) {
  const { room, authBase } = useChat();
  const [articles, setArticles] = useState<HelpArticle[]>(helpArticles);
  useEffect(() => {
    let live = true;
    steadyFetch(`${authBase}/v1/help-articles`).then(response => (response.ok ? response.json() : null)).then(result => { if (live && result?.articles) setArticles(withWritten(result.articles)); }, () => undefined);
    return () => { live = false; };
  }, [authBase]);
  const found = searchHelp(query, articles);
  const shown = found.slice(0, byRoom(room, 4, 6, 10));
  if (!found.length) return <p className="fine" role="status">Nothing matches. Try one word, such as import.</p>;
  return (
    <div className={`a2ui-help is-${room}`}>
      {shown.map(article => <details key={article.slug}><summary>{article.title}</summary>{article.body.map(line => <p key={line}>{line}</p>)}</details>)}
      {found.length > shown.length && <p className="fine"><Link to="/help">See all {found.length}</Link></p>}
    </div>
  );
}

export function StatusList() {
  const { authBase, room } = useChat();
  const { data, error } = useLoaded("status", async () => {
    const status = await loadStatus(authBase, true);
    if (!status) throw new Error("The status cannot be read right now. Try again in a few minutes.");
    return status;
  });
  if (!data) return <Waiting error={error}>Checking…</Waiting>;
  return (
    <>
      <p><strong>{data.parts.every(part => part.state === "up") ? "Everything is working." : "Some parts are not working as they should."}</strong></p>
      <ul className={`a2ui-status is-${room}`}>{data.parts.map(part => <li key={part.id} className={`is-${part.state}`}><span>{part.name}</span><span>{STATE_WORDS[part.state]}</span></li>)}</ul>
      {data.open.map(incident => <p key={incident.id} className="fine">{incident.title}</p>)}
    </>
  );
}

export function AccountCard() {
  const { me, access } = useChat();
  if (!me) return <SignedOut />;
  return (
    <div className="a2ui-account">
      {me.avatar ? <img src={String(me.avatar)} alt="" width="44" height="44" /> : null}
      <div>
        <p><strong>{me.name || me.email}</strong></p>
        <p className="fine">{me.email}</p>
        {access && <RoleBadges access={access} />}
        {me.mfa_enrolled !== undefined && <p className="fine">Two-step sign-in is {me.mfa_enrolled ? "on" : "off"}.</p>}
      </div>
    </div>
  );
}

export function DashboardMenu({ act }: { act: (name: string, args: Record<string, string>) => void }) {
  const chat = useChat();
  const orgId = useWorkspace();
  if (!chat.me) return null;
  return (
    <div className="a2ui-grid" style={{ "--min": "140px" } as React.CSSProperties}>
      {sectionsFor(chat, orgId).filter(section => section.key !== "account").map(section => <button key={section.key} type="button" className="button raised" onClick={() => act("openDashboard", { section: section.key })}>{section.label}</button>)}
      {hasCrmAccess(chat.access) && <button type="button" className="button primary" onClick={() => act("openCrm", {})}>Open the CRM</button>}
    </div>
  );
}

/** The workspace the dashboard is on, or the first one this person runs. */
function useSpace() {
  const { me, access } = useChat();
  const orgId = useWorkspace();
  const spaces = me ? runs(access) : [];
  return spaces.find(space => space.org_id === orgId) || spaces[0];
}

export function WorkspaceCard() {
  const { me, access, auth, authBase } = useChat();
  const space = useSpace();
  const plan = useLoaded<Plan>(space ? `plan-${space.org_id}` : "", () => authCall(auth, authBase, `/v1/orgs/${space!.org_id}/standing`));
  const people = useLoaded<Members>(space ? `people-${space.org_id}` : "", () => authCall(auth, authBase, `/v1/orgs/${space!.org_id}/members`));
  if (!me) return <SignedOut />;
  if (!space) return access ? <p className="fine">You do not run a workspace.</p> : <Waiting />;
  const working = people.data?.members.filter(isWorking).length ?? 0;
  const calling = people.data?.members.filter(takesSeat).length ?? 0;
  const clients = (people.data?.members.length ?? 0) - working;
  const seats = plan.data?.seats;
  return (
    <div className="a2ui-grid a2ui-tiles" style={{ "--min": "140px" } as React.CSSProperties}>
      <div><span>Plan</span>{plan.data ? plan.data.plan ? <><strong>{plan.data.plan_name || plan.data.plan}</strong><small>{planWords(plan.data)}</small></> : <strong>No plan yet</strong> : <Waiting error={plan.error} />}</div>
      <div><span>People</span>{people.data ? <>
        <strong>{seats ? `${calling} of ${seats} ${seats === 1 ? "seat" : "seats"}` : working}</strong>
        {seats ? <meter min={0} max={seats} value={Math.min(calling, seats)} aria-label="Seats used" /> : null}
        <small>{[audienceOf({ me, access }, space.org_id) === "owner" ? `${people.data.teams.length} ${people.data.teams.length === 1 ? "team" : "teams"}` : "", clients ? `${clients} ${clients === 1 ? "client" : "clients"}` : ""].filter(Boolean).join(" · ")}</small>
      </> : <Waiting error={people.error} />}</div>
    </div>
  );
}

const number = (value?: number) => (value || 0).toLocaleString();

export function ActivityTable({ days }: { days: string }) {
  const { me, auth, room } = useChat();
  const space = useSpace();
  const range = [1, 7, 30].includes(Number(days)) ? Number(days) : 7;
  const { data, error } = useLoaded(space ? `${space.org_id}-${range}` : "", () => loadActivity(auth, space!.org_id, range));
  if (!me) return <SignedOut />;
  if (!space) return <p className="fine">You do not run a workspace.</p>;
  if (!data) return <Waiting error={error}>Counting…</Waiting>;
  if (!data.length) return <p className="fine">Nobody to show yet.</p>;
  const wide = room !== "small", all = room === "large";
  const rows = [...data].sort((a, b) => (b.dials || 0) - (a.dials || 0));
  const shown = rows.slice(0, byRoom(room, 5, 12, 40));
  return (
    <div className="a2ui-table"><table>
      <thead><tr><th scope="col">Person</th><th scope="col">Calls</th><th scope="col">Reached</th><th scope="col">Qualified</th>{wide && <><th scope="col">Callbacks</th><th scope="col">Tasks done</th></>}{all && <><th scope="col">Tasks open</th><th scope="col">Wrong / do not call</th><th scope="col">Leads held</th></>}</tr></thead>
      <tbody>{shown.map(row => <tr key={row.user_id}>
        <th scope="row">{row.name}{wide && <small>{row.roles.map(role => workspaceRoleName(role)).join(", ")}</small>}</th>
        <td>{number(row.dials)}</td><td>{number(row.connects)}{wide && <small>{percent(row.connects || 0, row.dials || 0)}</small>}</td><td>{number(row.qualified)}</td>
        {wide && <><td>{number(row.callbacks)}</td><td>{number(row.tasks_done)}</td></>}
        {all && <><td>{number(row.tasks_open)}</td><td>{number(row.bad_numbers)} / {number(row.do_not_call)}</td><td>{number(row.leads_held)}</td></>}
      </tr>)}</tbody>
    </table>{rows.length > shown.length && <p className="fine">The {shown.length} who called most, of {rows.length}.</p>}</div>
  );
}
