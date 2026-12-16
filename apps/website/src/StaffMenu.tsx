import { useEffect, useState } from "react";
import type { AdminView } from "./Dashboard.tsx";

/** The staff dashboard's menu: the daily pages, then the rest in groups that open on a click (on a phone, one row of everything). */
const DAILY: AdminView[] = ["overview", "work", "reviews"];
const GROUPS: { name: string; pages: AdminView[] }[] = [
  { name: "Customers", pages: ["agencies", "members", "health", "help"] },
  { name: "Money", pages: ["usage", "costs"] },
  { name: "Platform", pages: ["team", "access", "operations", "switches", "signals", "announcement", "monitoring"] },
];
const YOURS: AdminView[] = ["profile", "account"];
/** Pages only people who manage the platform have. */
const MANAGERS: AdminView[] = ["usage", "costs", "access", "switches", "signals", "announcement", "monitoring"];

export function StaffMenu({ view, titles, canManage, waiting, onOpen }: { view: AdminView; titles: Record<AdminView, string>; canManage: boolean; waiting: number; onOpen: (view: AdminView) => void }) {
  const shown = view === "person" ? "members" : view; // one person's page belongs to Members
  const [open, setOpen] = useState<string[]>(["Customers"]);
  useEffect(() => {
    const group = GROUPS.find(item => item.pages.includes(shown))?.name;
    if (group) setOpen(current => (current.includes(group) ? current : [...current, group]));
  }, [shown]);
  const link = (key: AdminView) => (!canManage && MANAGERS.includes(key) ? null : <a key={key} href={`#${key}`} aria-current={shown === key ? "page" : undefined} onClick={event => { event.preventDefault(); onOpen(key); }}>{titles[key]}{key === "reviews" && waiting > 0 && <span className="reviews-count" aria-label={`${waiting} waiting`}>{waiting}</span>}</a>);
  return <>
    {DAILY.map(link)}
    {GROUPS.filter(group => canManage || group.pages.some(page => !MANAGERS.includes(page))).map(group => {
      const isOpen = open.includes(group.name);
      return <div key={group.name} className={`admin-menu-group${isOpen ? " is-open" : ""}`}>
        <button type="button" aria-expanded={isOpen} onClick={() => setOpen(current => (isOpen ? current.filter(name => name !== group.name) : [...current, group.name]))}>{group.name}</button>
        <div>{group.pages.map(link)}</div>
      </div>;
    })}
    <div className="admin-menu-yours">{YOURS.map(link)}</div>
  </>;
}
