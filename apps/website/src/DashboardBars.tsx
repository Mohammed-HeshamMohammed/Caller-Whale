import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";

// The bars around a dashboard: links in the site's top bar, a bar on the left, and one on the right for management.
// Both side bars can be minimized to icons, and each remembers how it was left.

/** 24 by 24 line drawings, one per page. */
const ICONS: Record<string, string> = {
  overview: "M4 4h7v9H4zM13 4h7v5h-7zM13 12h7v8h-7zM4 16h7v4H4z",
  work: "M9 5H5v15h14V5h-4M9 3h6v4H9zM8.5 13.5l2.5 2.5 4.5-5",
  reviews: "M4 13l3-9h10l3 9v7H4zM4 13h5l1.5 3h3L15 13h5",
  agencies: "M4 20V8l8-4 8 4v12M2.5 20h19M10 20v-5h4v5M8 11h.01M12 11h.01M16 11h.01",
  members: "M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM2.5 20c.5-4 3-6 6.5-6s6 2 6.5 6M16 4.5a3.5 3.5 0 0 1 0 6.5M18 14.5c2 .8 3.2 2.7 3.5 5.5",
  health: "M3 12h4l2.5-6 4 12 2.5-6h5",
  help: "M4 5h16v11H11l-5 4v-4H4zM8 9h8M8 12h5",
  team: "M12 3l7.5 3v5.5c0 4.5-3 7.8-7.5 9.5-4.5-1.7-7.5-5-7.5-9.5V6zM9 12l2.2 2.2L15.2 10",
  operations: "M6 3h3l1.5 5-2 1.5a12 12 0 0 0 6 6l1.5-2 5 1.5v3c0 1.5-1 2-2 2C11 20 4 13 4 5c0-1 .5-2 2-2z",
  usage: "M4 20V4M4 20h16M8.5 16v-4M12.5 16V8M16.5 16v-6",
  costs: "M5 3h14v18l-2.5-1.5L14 21l-2-1.5L10 21l-2.5-1.5L5 21zM9 8h6M9 12h6",
  access: "M8 15.5a4.5 4.5 0 1 0 0-9 4.5 4.5 0 0 0 0 9zM12.5 11H21M17.5 11v4M21 11v3",
  switches: "M8 6h8a3 3 0 0 1 0 6H8a3 3 0 0 1 0-6zM8 9h.01M8 15h8a3 3 0 0 1 0 6H8a3 3 0 0 1 0-6zM16 18h.01",
  signals: "M5 12l4 4L19 6M5 19h14",
  announcement: "M4 10v4l11 4V6zM15 9c2 0 3 1.3 3 3s-1 3-3 3M7 15l1 5h3l-1-4",
  monitoring: "M3 4h18v12H3zM9 20h6M12 16v4M7 11l2.5-3 2.5 4 2-2h3",
  activity: "M3 12h4l2.5-6 4 12 2.5-6h5",
  support: "M4 5h16v11H11l-5 4v-4H4zM8 9h8M8 12h5",
  numbers: "M5 4h4l2 5-2.5 1.5a11 11 0 0 0 5 5L15 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2",
  invitations: "M3 6h18v12H3zM3 7l9 6 9-6",
};

export interface BarItem { key: string; label: string; current?: boolean; badge?: number; onOpen: () => void }

/** One link of a bar. Minimized, its name is a tip beside the icon (and is always read out). */
function BarLink({ item }: { item: BarItem }) {
  return <a href={`#${item.key}`} data-tip={item.label} aria-current={item.current ? "page" : undefined} onClick={event => { event.preventDefault(); item.onOpen(); }}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d={ICONS[item.key] || ICONS.overview} /></svg>
    <span className="dash-link-name">{item.label}</span>
    {Boolean(item.badge) && <span className="reviews-count" aria-label={`${item.badge} waiting`}>{item.badge}</span>}
  </a>;
}

/** Shows something in a place kept for it elsewhere: the dashboard's links in the site's header (site-header.tsx), and what needs a
 * decision beside the overview's tabs. */
export function PutIn({ place, children }: { place: "dash-top" | "dash-mobile" | "overview-todo"; children: ReactNode }) {
  const [box, setBox] = useState<HTMLElement | null>(null);
  useEffect(() => setBox(document.getElementById(place)), [place]);
  return box ? createPortal(children, box) : null;
}
export const TopLinks = ({ items }: { items: BarItem[] }) => <>{items.map(item => <BarLink key={item.key} item={item} />)}</>;

export function usePhone() {
  const [phone, setPhone] = useState(() => typeof window !== "undefined" && matchMedia("(max-width: 760px)").matches);
  useEffect(() => {
    const query = matchMedia("(max-width: 760px)");
    const sync = () => setPhone(query.matches);
    sync();
    query.addEventListener("change", sync);
    return () => query.removeEventListener("change", sync);
  }, []);
  return phone;
}

const keyOf = (side: string) => `cw-dashboard-bar:${side}`;

/** How a bar stands. With room it is open or minimized, as the person left it. Without room (a laptop, or the chat open wide) it is
 * minimized, and opens over the page until a link or anything outside it is pressed. */
function useBar(side: "left" | "right", roomFrom: number) {
  const bar = useRef<HTMLElement>(null);
  const [room, setRoom] = useState(() => typeof window === "undefined" || window.innerWidth - 46 >= roomFrom); // close enough to start without a jump; measured below
  const [small, setSmall] = useState(() => { try { return localStorage.getItem(keyOf(side)) === "small"; } catch { return false; } });
  const [over, setOver] = useState(false);
  useLayoutEffect(() => {
    const layout = bar.current?.closest<HTMLElement>(".admin-layout");
    if (!layout) return;
    const measure = () => setRoom(layout.clientWidth >= roomFrom);
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(layout);
    return () => watch.disconnect();
  }, [roomFrom]);
  useEffect(() => { if (room) setOver(false); }, [room]);
  useEffect(() => {
    if (!over) return;
    const outside = (event: PointerEvent) => { if (!bar.current?.contains(event.target as Node)) setOver(false); };
    const escape = (event: KeyboardEvent) => { if (event.key === "Escape") setOver(false); };
    document.addEventListener("pointerdown", outside);
    document.addEventListener("keydown", escape);
    return () => { document.removeEventListener("pointerdown", outside); document.removeEventListener("keydown", escape); };
  }, [over]);
  const open = room ? !small : over;
  const toggle = () => {
    if (!room) { setOver(value => !value); return; }
    setSmall(!small);
    try { localStorage.setItem(keyOf(side), small ? "open" : "small"); } catch { /* not remembered */ }
  };
  return { bar, open, over: !room && over, toggle, picked: () => setOver(false) };
}

/** A bar of links on one side of the dashboard. On a phone the left one is a row that swipes (styles in public.css). */
export function SideBar({ side, label, head, groups, before, children }: { side: "left" | "right"; label: string; head: ReactNode; groups: { items: BarItem[] }[]; before?: ReactNode; children?: ReactNode }) {
  const phone = usePhone();
  const { bar, over, toggle, picked, ...state } = useBar(side, side === "left" ? 1100 : 1400);
  const open = phone || state.open; // the row on a phone always shows names
  const chevron = (side === "left") === open ? "M14 7l-5 5 5 5" : "M10 7l5 5-5 5";
  return <div className={`admin-sidebar-slot dash-bar dash-bar-${side}${open ? " is-open" : " is-small"}${over && !phone ? " is-over" : ""}`}>
    <aside ref={bar} className="admin-sidebar" aria-label={label}>
      <div className="admin-sidebar-brand">{head}</div>
      {children}
      {groups.length > 0 && <nav aria-label={label} onClick={event => { if ((event.target as Element).closest("a")) picked(); }}>
        {before}
        {groups.filter(group => group.items.length).map((group, index) => <div key={index} className="dash-bar-group">
          {group.items.map(item => <BarLink key={item.key} item={item} />)}
        </div>)}
      </nav>}
      <button type="button" className="dash-bar-toggle" aria-expanded={open} data-tip={open ? undefined : "Open the bar"} aria-label={`${open ? "Minimize" : "Open"} the ${label.toLowerCase()} bar`} onClick={toggle}><svg viewBox="0 0 24 24" aria-hidden="true"><path d={chevron} /></svg><span className="dash-link-name">Minimize</span></button>
    </aside>
  </div>;
}
