import { useEffect, useMemo, useRef, useState, type DragEvent, type ReactNode } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { GiveMembership, type Api, type Member } from "./OwnerViews.tsx";
import { workspaceRoleName } from "./roles.ts";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";

/**
 * The Members page of the staff dashboard: everyone with an account who is not staff. The server searches, filters, sorts and pages
 * (members_page.go), so every member can be reached. What each staff role can do here follows its job:
 * a viewer looks; support helps a member back in (confirmation, reset link, sign out, notes); a system admin keeps accounts safe
 * (disable, enable, bulk, export the picked); the owner and cofounder also give memberships and export everyone who matches.
 */

type Space = { org_id: string; name: string; roles: string[]; owner: boolean; owner_name?: string; people?: number };
type Row = Member & { spaces?: Space[]; plan?: string };
type Page = { members: Row[]; matched: number; page: number; per: number; total: number; counts: { members: number; new: number; inactive: number; no_two_step: number } };
type Agency = { org_id: string; name: string; owner_name: string; members: number };
type Column = "agency" | "plan" | "security" | "joined" | "last_seen";

const PER = 50;
const COLUMNS: { key: Column; label: string; sort?: string }[] = [
  { key: "agency", label: "Agency" },
  { key: "plan", label: "Plan" },
  { key: "security", label: "Security" },
  { key: "joined", label: "Joined", sort: "joined" },
  { key: "last_seen", label: "Last seen", sort: "last_seen" },
];
const CHIPS: { key: string; label: string }[] = [
  { key: "agency_owner", label: "Agency owners" },
  { key: "new", label: "Joined this month" },
  { key: "inactive", label: "Not seen in 30 days" },
  { key: "no_two_step", label: "Two-step off" },
  { key: "unconfirmed", label: "Email not confirmed" },
  { key: "no_workspace", label: "Not in an agency" },
  { key: "disabled", label: "Disabled" },
];
const STORE = "cw-members-columns";
const year = new Date().getFullYear();
/** "Dec 16", or "Dec 16, 2025" for another year; "Never" for no date. */
const day = (seconds: number) => {
  if (!seconds) return "Never";
  const date = new Date(seconds * 1000);
  return date.toLocaleDateString(undefined, date.getFullYear() === year ? { month: "short", day: "numeric" } : { month: "short", day: "numeric", year: "numeric" });
};
const number = (n: number) => n.toLocaleString();
const nameOf = (m: Row) => m.name || m.email;
const plural = (n: number, one: string, many = `${one}s`) => `${number(n)} ${n === 1 ? one : many}`;

function savedColumns(): { order: Column[]; hidden: Column[] } {
  const all = COLUMNS.map(c => c.key);
  try {
    const saved = JSON.parse(localStorage.getItem(STORE) || "{}");
    const order = (Array.isArray(saved.order) ? saved.order : []).filter((k: Column) => all.includes(k));
    return { order: [...order, ...all.filter(k => !order.includes(k))], hidden: (Array.isArray(saved.hidden) ? saved.hidden : []).filter((k: Column) => all.includes(k)) };
  } catch {
    return { order: all, hidden: [] };
  }
}

/** A small window over the page, for a confirmation, a reason or a note. Escape or Cancel closes it. */
function Ask({ title, children, onClose }: { title: string; children: ReactNode; onClose: () => void }) {
  useEffect(() => {
    const key = (event: KeyboardEvent) => event.key === "Escape" && onClose();
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  return <div className="members-ask-backdrop" onMouseDown={event => event.target === event.currentTarget && onClose()}>
    <div className="members-ask card" role="dialog" aria-modal="true" aria-label={title}><h3>{title}</h3>{children}</div>
  </div>;
}

/** A row's actions, behind ⋯. It closes on a click outside or Escape. */
function RowMenu({ label, items }: { label: string; items: { label: string; run: () => void; danger?: boolean }[] }) {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const away = (event: MouseEvent) => { if (!box.current?.contains(event.target as Node)) setOpen(false); };
    const key = (event: KeyboardEvent) => event.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", away);
    document.addEventListener("keydown", key);
    return () => { document.removeEventListener("mousedown", away); document.removeEventListener("keydown", key); };
  }, [open]);
  return <div className="members-menu" ref={box}>
    <button type="button" className="members-menu-button" aria-haspopup="menu" aria-expanded={open} aria-label={`Actions for ${label}`} onClick={() => setOpen(!open)}>⋯</button>
    {open && <div className="members-menu-list" role="menu">{items.map(item => <button key={item.label} type="button" role="menuitem" className={item.danger ? "danger" : ""} onClick={() => { setOpen(false); item.run(); }}>{item.label}</button>)}</div>}
  </div>;
}

/** Choose one agency by typing part of its name or its owner's. */
function AgencyPicker({ agencies, value, onChange }: { agencies: Agency[]; value: string; onChange: (org: string) => void }) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const chosen = agencies.find(a => a.org_id === value);
  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return agencies.filter(a => !q || `${a.name} ${a.owner_name}`.toLowerCase().includes(q)).slice(0, 30);
  }, [agencies, query]);
  return <label className="members-agency">Agency
    <span className="members-agency-box">
      <input role="combobox" aria-expanded={open} aria-autocomplete="list" autoComplete="off" placeholder="Any agency"
        value={open ? query : chosen ? chosen.name : ""} onFocus={() => { setOpen(true); setQuery(""); }} onBlur={() => setTimeout(() => setOpen(false), 150)} onChange={event => setQuery(event.target.value)} />
      {value && <button type="button" className="members-agency-clear" aria-label="Any agency" onClick={() => onChange("")}>×</button>}
      {open && <span className="members-agency-list" role="listbox">
        {shown.length === 0 ? <span className="muted">No agency matches.</span> : shown.map(a => <button key={a.org_id} type="button" role="option" aria-selected={a.org_id === value} onMouseDown={event => event.preventDefault()} onClick={() => { onChange(a.org_id); setOpen(false); }}>
          <strong>{a.name}</strong><small>{a.owner_name ? `${a.owner_name} · ` : ""}{plural(a.members, "person", "people")}</small>
        </button>)}
      </span>}
    </span>
  </label>;
}

/** The agency cell: what the person is where, and whose agency they work under. */
function AgencyCell({ m, onAgency }: { m: Row; onAgency: (org: string) => void }) {
  const spaces = m.spaces || [];
  if (!spaces.length) return m.workspaces ? <span>{plural(m.workspaces, "workspace")}</span> : <span className="muted">None</span>;
  return <span className="members-spaces">{spaces.map(space => <span key={space.org_id}>
    <button type="button" className="staff-text-button" onClick={() => onAgency(space.org_id)}>{space.name}</button>
    <small>{space.owner ? `Owner${space.people ? ` · ${plural(space.people, "person", "people")}` : ""}` : `${space.roles.map(r => workspaceRoleName(r)).join(", ") || "Member"}${space.owner_name ? ` · under ${space.owner_name}` : ""}`}</small>
  </span>)}</span>;
}

export function MembersPage({ request, auth, role, find = "", onOpen, onAgency }: { request: Api; auth: Auth; role: string; find?: string; onOpen: (user: string) => void; onAgency: (org: string) => void }) {
  const canHelp = ["support", "system_admin", "owner", "cofounder"].includes(role);
  const canSecure = ["system_admin", "owner", "cofounder"].includes(role);
  const isFounder = role === "owner" || role === "cofounder";
  const second = useSecondStep(auth, "This change needs a code entered just now.");

  const [typed, setTyped] = useState(find);
  const [q, setQ] = useState(find);
  useEffect(() => { if (find) { setTyped(find); setQ(find); } }, [find]);
  useEffect(() => { const wait = setTimeout(() => setQ(typed.trim()), 300); return () => clearTimeout(wait); }, [typed]);
  const [shows, setShows] = useState<string[]>([]);
  const [org, setOrg] = useState("");
  const [sort, setSort] = useState("joined");
  const [dir, setDir] = useState<"asc" | "desc">("desc");
  const [page, setPage] = useState(1);
  useEffect(() => setPage(1), [q, shows, org, sort, dir]);
  const [again, setAgain] = useState(0);
  const [data, setData] = useState<Page | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const query = useMemo(() => {
    const p = new URLSearchParams({ page: String(page), per: String(PER), sort, dir });
    if (q) p.set("q", q);
    if (shows.length) p.set("show", shows.join(","));
    if (org) p.set("org", org);
    return p.toString();
  }, [page, sort, dir, q, shows, org]);
  useEffect(() => {
    let live = true;
    setLoading(true);
    request("GET", `/v1/admin/members?${query}`).then(result => { if (live) { setData(result); setError(""); } }, reason => live && setError(reason instanceof Error ? reason.message : "Members could not be loaded.")).finally(() => live && setLoading(false));
    return () => { live = false; };
  }, [request, query, again]);
  const [agencies, setAgencies] = useState<Agency[]>([]);
  useEffect(() => { request("GET", "/v1/admin/agencies").then(result => setAgencies((result?.agencies || []).map((a: any) => ({ org_id: a.org_id, name: a.name || (a.owner_name ? `${a.owner_name}'s workspace` : "Workspace"), owner_name: a.owner_name || "", members: a.members || 0 })).sort((a: Agency, b: Agency) => a.name.localeCompare(b.name))), () => undefined); }, [request]);
  const [planNames, setPlanNames] = useState<Record<string, string>>({});
  useEffect(() => { request("GET", "/v1/admin/plans").then(result => setPlanNames(Object.fromEntries((result?.plans || []).map((p: any) => [p.key, p.name]))), () => undefined); }, [request]);

  // Columns: their order (drag a heading) and which show; kept on this computer.
  const [columns, setColumns] = useState(savedColumns);
  useEffect(() => { try { localStorage.setItem(STORE, JSON.stringify(columns)); } catch { /* private mode: not kept */ } }, [columns]);
  const [choosing, setChoosing] = useState(false);
  const dragged = useRef<Column | null>(null);
  const drop = (onto: Column) => (event: DragEvent) => {
    event.preventDefault();
    const from = dragged.current;
    dragged.current = null;
    if (!from || from === onto) return;
    const order = columns.order.filter(k => k !== from);
    order.splice(order.indexOf(onto), 0, from);
    setColumns({ ...columns, order });
  };
  const shown = columns.order.filter(k => !columns.hidden.includes(k));

  const [picked, setPicked] = useState<Record<string, Row>>({});
  const pickedRows = Object.values(picked);
  const rows = data?.members || [];
  const allPicked = rows.length > 0 && rows.every(m => picked[m.id]);
  const [openTeam, setOpenTeam] = useState<Record<string, Row[] | "loading">>({});
  const [message, setMessage] = useState<{ text: string; bad?: boolean } | null>(null);
  const [asking, setAsking] = useState<null | { kind: "note" | "disable" | "bulk-disable" | "bulk-sign-out" | "sign-out" | "reset" | "confirm"; who: Row[] }>(null);
  const [reason, setReason] = useState("");
  const [notes, setNotes] = useState<{ id: string; author: string; note: string; created_at: number }[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [giving, setGiving] = useState<Row | null>(null);

  const toggleShow = (key: string) => setShows(list => list.includes(key) ? list.filter(k => k !== key) : [...list, key]);
  const sortBy = (key: string) => { if (sort === key) setDir(dir === "asc" ? "desc" : "asc"); else { setSort(key); setDir(key === "name" ? "asc" : "desc"); } };
  const pickAll = () => setPicked(list => { const next = { ...list }; for (const m of rows) { if (allPicked) delete next[m.id]; else next[m.id] = m; } return next; });
  const pick = (m: Row) => setPicked(list => { const next = { ...list }; if (next[m.id]) delete next[m.id]; else next[m.id] = m; return next; });
  const ownedSpace = (m: Row) => (m.spaces || []).find(space => space.owner);

  const showTeam = (m: Row) => {
    const space = ownedSpace(m);
    if (!space) return;
    if (openTeam[m.id]) { setOpenTeam(({ [m.id]: _, ...rest }) => rest); return; }
    setOpenTeam(list => ({ ...list, [m.id]: "loading" }));
    request("GET", `/v1/admin/members?page=1&per=200&sort=name&dir=asc&org=${encodeURIComponent(space.org_id)}`).then(
      result => setOpenTeam(list => ({ ...list, [m.id]: (result.members as Row[]).filter(p => p.id !== m.id) })),
      () => setOpenTeam(list => ({ ...list, [m.id]: [] })));
  };

  /** One action for one or several people, one after another; it reports how many worked. */
  const run = (who: Row[], path: string, body: object | undefined, done: (n: number) => string) => second.guard(async () => {
    setBusy(true);
    setMessage(null);
    let ok = 0;
    const failed: string[] = [];
    for (const m of who) {
      try { await request("POST", `/v1/admin/people/${m.id}/${path}`, body); ok++; }
      catch (reason) {
        if (needsSecondStep(reason)) { setBusy(false); throw reason; }
        failed.push(`${nameOf(m)}: ${reason instanceof Error ? reason.message : "not done"}`);
      }
    }
    setBusy(false);
    setAsking(null);
    setReason("");
    setMessage({ text: [ok ? done(ok) : "", failed.length ? `Not done for ${failed.join("; ")}` : ""].filter(Boolean).join(" "), bad: failed.length > 0 && ok === 0 });
    setAgain(n => n + 1);
  });

  const openNotes = (m: Row) => {
    setNotes(null);
    setReason("");
    setAsking({ kind: "note", who: [m] });
    request("GET", `/v1/admin/people/${m.id}/notes`).then(result => setNotes(result.notes || []), () => setNotes([]));
  };
  const saveNote = async (m: Row) => {
    setBusy(true);
    try {
      const note = await request("POST", `/v1/admin/people/${m.id}/notes`, { note: reason.trim() });
      setNotes(list => [note, ...(list || [])]);
      setReason("");
    } catch (reason) { setMessage({ text: reason instanceof Error ? reason.message : "The note was not saved.", bad: true }); }
    setBusy(false);
  };

  const csv = (list: Row[]) => {
    const cell = (value: string) => /[",\n]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value;
    const lines = [["Name", "Email", "Agencies", "Plan", "Two-step", "Email confirmed", "Disabled", "Joined", "Last seen"].join(",")];
    for (const m of list) lines.push([m.name, m.email, (m.spaces || []).map(s => `${s.name} (${s.owner ? "owner" : s.roles.join("/")})`).join("; "), planNames[m.plan || ""] || m.plan || "", m.two_step ? "on" : "off", m.email_verified ? "yes" : "no", m.disabled ? "yes" : "no",
      m.joined_at ? new Date(m.joined_at * 1000).toISOString().slice(0, 10) : "", m.last_active ? new Date(m.last_active * 1000).toISOString().slice(0, 10) : ""].map(v => cell(String(v))).join(","));
    const link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([lines.join("\n")], { type: "text/csv" }));
    link.download = `caller-whale-members-${new Date().toISOString().slice(0, 10)}.csv`;
    link.click();
    URL.revokeObjectURL(link.href);
  };
  const exportAll = async () => {
    setBusy(true);
    try {
      const p = new URLSearchParams(query);
      p.delete("page"); p.delete("per");
      const result = await request("GET", `/v1/admin/members/export?${p}`);
      csv(result.members || []);
      setMessage({ text: `${plural((result.members || []).length, "member")} exported.` });
    } catch (reason) { setMessage({ text: reason instanceof Error ? reason.message : "The export failed.", bad: true }); }
    setBusy(false);
  };

  const menu = (m: Row) => {
    const items: { label: string; run: () => void; danger?: boolean }[] = [{ label: "Open", run: () => onOpen(m.id) }];
    items.push({ label: "Copy email", run: () => { void navigator.clipboard?.writeText(m.email); setMessage({ text: `Copied ${m.email}.` }); } });
    const space = ownedSpace(m);
    if (space) items.push({ label: "Open their agency", run: () => onAgency(space.org_id) });
    if (canHelp) {
      items.push({ label: "Notes", run: () => openNotes(m) });
      if (!m.email_verified) items.push({ label: "Resend confirmation email", run: () => void run([m], "confirmation", undefined, () => `A new confirmation link went to ${m.email}.`) });
      items.push({ label: "Send password-reset link", run: () => setAsking({ kind: "reset", who: [m] }) });
      items.push({ label: "Sign out everywhere", run: () => setAsking({ kind: "sign-out", who: [m] }) });
    }
    if (canSecure) items.push(m.disabled ? { label: "Enable the account", run: () => void run([m], "enable", undefined, () => `${nameOf(m)} can sign in again.`) } : { label: "Disable the account", danger: true, run: () => { setReason(""); setAsking({ kind: "disable", who: [m] }); } });
    if (isFounder) items.push({ label: "Give membership", run: () => setGiving(m) });
    return items;
  };

  const owners = (list: Row[]) => list.filter(m => ownedSpace(m));
  const teamNote = (list: Row[]) => {
    const own = owners(list);
    if (!own.length) return null;
    return <p className="notice warn">{own.length === 1 ? `${nameOf(own[0])} owns ${ownedSpace(own[0])!.name}${ownedSpace(own[0])!.people ? `, with ${plural(ownedSpace(own[0])!.people!, "person", "people")}` : ""}.` : `${plural(own.length, "agency owner")} among them.`} The people in the agency keep their own access; the agency has no owner who can sign in until the account is enabled again.</p>;
  };

  const cell = (m: Row, key: Column) => {
    if (key === "agency") return <AgencyCell m={m} onAgency={onAgency} />;
    if (key === "plan") return m.plan ? <span className="owner-badge">{planNames[m.plan] || m.plan}</span> : <span className="muted">—</span>;
    if (key === "security") return <span className="members-badges"><span className={`owner-badge ${m.two_step ? "good" : ""}`}>{m.two_step ? "Two-step on" : "Two-step off"}</span>{!m.email_verified && <span className="owner-badge warn">Email not confirmed</span>}{m.disabled && <span className="owner-badge bad">Disabled</span>}</span>;
    if (key === "joined") return day(m.joined_at);
    return day(m.last_active);
  };
  const cards: { key: string; label: string; value: number; hint: string }[] = data ? [
    { key: "", label: "Members", value: data.counts.members, hint: "Everyone who isn't staff" },
    { key: "new", label: "New this month", value: data.counts.new, hint: "Joined since the 1st" },
    { key: "inactive", label: "Not seen in 30 days", value: data.counts.inactive, hint: "May need a nudge" },
    { key: "no_two_step", label: "Two-step off", value: data.counts.no_two_step, hint: "Easier to take over" },
  ] : [];
  const filtered = q || shows.length || org;
  const from = data ? (data.page - 1) * data.per : 0;
  const lastPage = data ? Math.max(1, Math.ceil(data.matched / data.per)) : 1;

  return <section className="admin-team card members-page" aria-labelledby="members-title">
    <h2 id="members-title" className="sr-only">Members</h2>
    {second.prompt}
    <div className="admin-metrics members-cards">{cards.map(card => {
      const on = card.key ? shows.length === 1 && shows[0] === card.key : !filtered;
      return <button key={card.label} type="button" aria-pressed={on} className={on ? "is-on" : ""} onClick={() => { setShows(card.key ? [card.key] : []); if (!card.key) { setTyped(""); setOrg(""); } }}>
        <span>{card.label}</span><strong>{number(card.value)}</strong><small>{card.hint}</small>
      </button>;
    })}</div>

    <div className="members-tools">
      <label className="members-search">Search<input type="search" placeholder="Name or email" value={typed} onChange={event => setTyped(event.target.value)} /></label>
      <AgencyPicker agencies={agencies} value={org} onChange={setOrg} />
      <div className="members-tool-buttons">
        <button type="button" className="button raised" aria-expanded={choosing} onClick={() => setChoosing(!choosing)}>Columns</button>
        {isFounder && <button type="button" className="button raised" disabled={busy || !data?.matched} onClick={() => void exportAll()}>Export {filtered ? "these" : "all"}</button>}
      </div>
      <div className="members-chips" role="group" aria-label="Show only">
        {CHIPS.map(chip => <button key={chip.key} type="button" className="members-chip" aria-pressed={shows.includes(chip.key)} onClick={() => toggleShow(chip.key)}>{chip.label}</button>)}
        {filtered && <button type="button" className="staff-text-button" onClick={() => { setShows([]); setTyped(""); setOrg(""); }}>Clear filters</button>}
      </div>
      {choosing && <div className="members-columns" role="group" aria-label="Columns to show">
        {columns.order.map(key => <label key={key}><input type="checkbox" checked={!columns.hidden.includes(key)} onChange={() => setColumns({ ...columns, hidden: columns.hidden.includes(key) ? columns.hidden.filter(k => k !== key) : [...columns.hidden, key] })} />{COLUMNS.find(c => c.key === key)!.label}</label>)}
        <small className="muted">Drag a column's heading to move it.</small>
      </div>}
    </div>

    <p className="members-status" role="status" aria-live="polite">
      {message ? <span className={message.bad ? "bad" : ""}>{message.text}</span> : error ? <span className="bad">{error}</span> : data ? (filtered ? `${plural(data.matched, "member")} match.` : `${plural(data.total, "member")}.`) : "Loading members…"}
    </p>

    {canHelp && pickedRows.length > 0 && <div className="members-bulk" role="region" aria-label="Picked members">
      <strong>{plural(pickedRows.length, "person", "people")} picked</strong>
      <button type="button" className="button raised" disabled={busy} onClick={() => setAsking({ kind: "bulk-sign-out", who: pickedRows })}>Sign out everywhere</button>
      {canSecure && <button type="button" className="button raised danger" disabled={busy} onClick={() => { setReason(""); setAsking({ kind: "bulk-disable", who: pickedRows }); }}>Disable</button>}
      {canSecure && <button type="button" className="button raised" onClick={() => csv(pickedRows)}>Export CSV</button>}
      <button type="button" className="staff-text-button" onClick={() => setPicked({})}>Clear</button>
    </div>}

    {!data && !error ? <p className="muted" role="status">Loading members…</p> : data && data.total === 0 ? <div className="admin-empty"><h3>No members yet</h3><p>People who sign up will appear here.</p></div> : data && rows.length === 0 ? <div className="admin-empty"><h3>No matches</h3><p>Try a different name, email, agency or filter.</p><button type="button" className="button raised" onClick={() => { setShows([]); setTyped(""); setOrg(""); }}>Clear filters</button></div> : data &&
      <div className={`admin-table-wrap${loading ? " is-loading" : ""}`}><table className="admin-table members-table">
        <thead><tr>
          {canHelp && <th scope="col" className="members-pick"><input type="checkbox" aria-label="Pick everyone on this page" checked={allPicked} onChange={pickAll} /></th>}
          <th scope="col" aria-sort={sort === "name" ? (dir === "asc" ? "ascending" : "descending") : "none"}><button type="button" className="members-sort" onClick={() => sortBy("name")}>Member{sort === "name" ? (dir === "asc" ? " ↑" : " ↓") : ""}</button></th>
          {shown.map(key => {
            const col = COLUMNS.find(c => c.key === key)!;
            return <th key={key} scope="col" draggable onDragStart={() => { dragged.current = key; }} onDragOver={event => event.preventDefault()} onDrop={drop(key)} aria-sort={col.sort && sort === col.sort ? (dir === "asc" ? "ascending" : "descending") : undefined}>
              {col.sort ? <button type="button" className="members-sort" onClick={() => sortBy(col.sort!)}>{col.label}{sort === col.sort ? (dir === "asc" ? " ↑" : " ↓") : ""}</button> : col.label}
            </th>;
          })}
          <th scope="col"><span className="sr-only">Actions</span></th>
        </tr></thead>
        <tbody>{rows.map(m => {
          const team = openTeam[m.id];
          const space = ownedSpace(m);
          return [<tr key={m.id} className={picked[m.id] ? "is-picked" : ""}>
            {canHelp && <td className="members-pick"><input type="checkbox" aria-label={`Pick ${nameOf(m)}`} checked={Boolean(picked[m.id])} onChange={() => pick(m)} /></td>}
            <td data-label="Member"><span className="admin-person"><span className="admin-person-avatar" aria-hidden="true">{nameOf(m).charAt(0).toUpperCase()}</span><span>
              <strong><button type="button" className="staff-text-button" onClick={() => onOpen(m.id)}>{nameOf(m)}</button></strong><small className="members-email">{m.email}</small>
              {space && (space.people || 0) > 1 && <button type="button" className="members-team-toggle" aria-expanded={Boolean(team)} onClick={() => showTeam(m)}>{team ? "Hide their team" : `Show their team (${number((space.people || 1) - 1)})`}</button>}
            </span></span></td>
            {shown.map(key => <td key={key} data-label={COLUMNS.find(c => c.key === key)!.label}>{cell(m, key)}</td>)}
            <td data-label="Actions" className="members-actions"><RowMenu label={nameOf(m)} items={menu(m)} /></td>
          </tr>,
          team && <tr key={`${m.id}-team`} className="members-team-row"><td colSpan={shown.length + (canHelp ? 3 : 2)}>
            {team === "loading" ? <p className="muted">Loading their team…</p> : team.length === 0 ? <p className="muted">Nobody else is in {space?.name}.</p> : <>
              <div className="members-team-head"><strong>{space?.name}: {plural(team.length, "person", "people")} under {nameOf(m)}</strong>
                {canHelp && <button type="button" className="staff-text-button" onClick={() => setPicked(list => ({ ...list, ...Object.fromEntries(team.map(p => [p.id, p])) }))}>Pick all {number(team.length)}</button>}
                <button type="button" className="staff-text-button" onClick={() => setOrg(space!.org_id)}>Show only this agency</button></div>
              <ul className="members-team">{team.map(p => {
                const there = (p.spaces || []).find(s => s.org_id === space?.org_id);
                return <li key={p.id}>
                  {canHelp && <input type="checkbox" aria-label={`Pick ${nameOf(p)}`} checked={Boolean(picked[p.id])} onChange={() => pick(p)} />}
                  <button type="button" className="staff-text-button" onClick={() => onOpen(p.id)}>{nameOf(p)}</button>
                  <small>{there ? there.roles.map(r => workspaceRoleName(r)).join(", ") : "Member"} · last seen {day(p.last_active)}</small>
                  {p.disabled && <span className="owner-badge bad">Disabled</span>}
                  <RowMenu label={nameOf(p)} items={menu(p)} />
                </li>;
              })}</ul></>}
          </td></tr>];
        })}</tbody>
      </table></div>}

    {data && data.matched > data.per && <nav className="members-pager" aria-label="Pages">
      <span className="muted">{number(from + 1)}–{number(Math.min(from + data.per, data.matched))} of {number(data.matched)}</span>
      <button type="button" className="button raised" disabled={page <= 1 || loading} onClick={() => setPage(page - 1)}>Previous</button>
      <span>Page {page} of {number(lastPage)}</span>
      <button type="button" className="button raised" disabled={page >= lastPage || loading} onClick={() => setPage(page + 1)}>Next</button>
    </nav>}

    {asking && <Ask title={{ note: "Notes", disable: "Disable the account", "bulk-disable": "Disable these accounts", "bulk-sign-out": "Sign them out everywhere", "sign-out": "Sign out everywhere", reset: "Send a password-reset link", confirm: "" }[asking.kind]} onClose={() => { setAsking(null); setReason(""); }}>
      {asking.kind === "note" ? <>
        <p className="muted">About {nameOf(asking.who[0])}. Every staff member can read these; they are kept in the access history.</p>
        <textarea rows={3} value={reason} maxLength={2000} placeholder="What happened, e.g. called about billing" onChange={event => setReason(event.target.value)} />
        <div className="members-ask-buttons"><button type="button" className="button primary" disabled={busy || !reason.trim()} onClick={() => void saveNote(asking.who[0])}>Save note</button><button type="button" className="button raised" onClick={() => setAsking(null)}>Close</button></div>
        {notes === null ? <p className="muted">Loading notes…</p> : notes.length === 0 ? <p className="muted">No notes yet.</p> : <ol className="members-notes">{notes.map(n => <li key={n.id}><p>{n.note}</p><small className="muted">{n.author || "Staff"} · {day(n.created_at)}</small></li>)}</ol>}
      </> : <>
        <p>{{
          reset: `A link to choose a new password goes to ${asking.who[0]?.email}. You never see it.`,
          "sign-out": `${nameOf(asking.who[0])} is signed out on every device and has to sign in again.`,
          "bulk-sign-out": `${plural(asking.who.length, "person", "people")} are signed out on every device and have to sign in again.`,
          disable: `${nameOf(asking.who[0])} is signed out everywhere and can't sign in until the account is enabled. Each agency they are in is told they are suspended, not why.`,
          "bulk-disable": `${plural(asking.who.length, "account")} are signed out everywhere and can't sign in until enabled. Each agency is told they are suspended, not why.`,
          note: "", confirm: "",
        }[asking.kind]}</p>
        {(asking.kind === "disable" || asking.kind === "bulk-disable") && <>{teamNote(asking.who)}<label className="members-reason">Why (kept in the history)<textarea rows={2} value={reason} onChange={event => setReason(event.target.value)} /></label></>}
        <div className="members-ask-buttons">
          <button type="button" className={`button primary${asking.kind.includes("disable") ? " danger" : ""}`} disabled={busy || (asking.kind.includes("disable") && !reason.trim())} onClick={() => {
            const who = asking.who;
            if (asking.kind === "reset") void run(who, "password-reset", undefined, () => `A reset link went to ${who[0].email}.`);
            else if (asking.kind === "sign-out" || asking.kind === "bulk-sign-out") void run(who, "sign-out", undefined, n => `${plural(n, "person", "people")} signed out everywhere.`).then(() => setPicked({}));
            else void run(who, "disable", { reason: reason.trim() }, n => `${plural(n, "account")} disabled.`).then(() => setPicked({}));
          }}>{busy ? "Working…" : asking.kind === "reset" ? "Send the link" : asking.kind.includes("disable") ? `Disable ${asking.who.length > 1 ? plural(asking.who.length, "account") : "the account"}` : `Sign out ${asking.who.length > 1 ? plural(asking.who.length, "person", "people") : ""}`.trim()}</button>
          <button type="button" className="button raised" onClick={() => { setAsking(null); setReason(""); }}>Cancel</button>
        </div>
      </>}
    </Ask>}
    {giving && <GiveMembership request={request} auth={auth} member={giving} onClose={() => setGiving(null)} onGiven={text => { setGiving(null); setMessage({ text }); setAgain(n => n + 1); }} />}
  </section>;
}
