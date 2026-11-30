import { useEffect, useMemo, useRef, useState } from "react";
import type { Api } from "./OwnerViews.tsx";
import { findInStaffLists, type Found, type StaffLists } from "./staff-search.ts";

/** Search everything: Ctrl+K (or ⌘K) anywhere in the staff dashboard, or the button in its sidebar. Agencies, people, invitations and
 * support conversations; opening one goes to its view. The lists are read each time it opens and filtered here. */
export function StaffSearch({ request, onOpen }: { request: Api; onOpen: (found: Found) => void }) {
  const box = useRef<HTMLDialogElement>(null);
  const [lists, setLists] = useState<StaffLists | null>(null);
  const [problem, setProblem] = useState("");
  const [query, setQuery] = useState("");
  const [at, setAt] = useState(0);
  const open = () => {
    if (box.current?.open) return;
    setQuery(""); setAt(0); setProblem("");
    box.current?.showModal();
    const failed: string[] = [];
    const read = (name: string, path: string, key: string) => request("GET", path).then(result => result[key] || [], () => { failed.push(name); return []; });
    void Promise.all([read("agencies", "/v1/admin/agencies", "agencies"), read("people", "/v1/admin/members", "members"), read("staff", "/v1/admin/staff", "staff"), read("invitations", "/v1/admin/invitations", "invitations"),
      read("open conversations", "/v1/admin/support-chats", "chats"), read("closed conversations", "/v1/admin/support-chats?status=closed", "chats")])
      .then(([agencies, members, staff, invitations, openChats, closedChats]) => {
        setLists({ agencies, members, staff, invitations, chats: [...openChats, ...closedChats] });
        if (failed.length) setProblem(`Not searched, because they could not be loaded: ${failed.join(", ")}.`);
      });
  };
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && event.key.toLowerCase() === "k") { event.preventDefault(); open(); }
    };
    addEventListener("keydown", onKey);
    return () => removeEventListener("keydown", onKey);
  });
  const results = useMemo(() => (lists ? findInStaffLists(lists, query) : []), [lists, query]);
  const choose = (found?: Found) => { if (!found) return; box.current?.close(); onOpen(found); };
  const onKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (results.length) setAt(current => (current + (event.key === "ArrowDown" ? 1 : results.length - 1)) % results.length);
    } else if (event.key === "Enter") { event.preventDefault(); choose(results[at]); }
  };
  useEffect(() => { document.getElementById(`staff-search-${at}`)?.scrollIntoView({ block: "nearest" }); }, [at]);
  return <>
    <button type="button" className="staff-search-open" onClick={open}>Search <kbd>Ctrl K</kbd></button>
    <dialog ref={box} className="staff-search" aria-label="Search everything" onClick={event => { if (event.target === box.current) box.current?.close(); }}>
      <input type="search" autoFocus role="combobox" aria-expanded={results.length > 0} aria-controls="staff-search-results" aria-activedescendant={results.length ? `staff-search-${at}` : undefined} aria-label="Search agencies, people, invitations and conversations" placeholder="Agency, person, email, conversation…" value={query} onChange={event => { setQuery(event.target.value); setAt(0); }} onKeyDown={onKeyDown} />
      {problem && <p className="notice bad" role="status">{problem}</p>}
      {!lists ? <p className="muted" role="status">Loading…</p> : !query.trim() ? <p className="muted">Type a name, an email or an agency.</p> : results.length === 0 ? <p className="muted" role="status">Nothing matches.</p> : null}
      <ul id="staff-search-results" role="listbox" aria-label="Results">{results.map((found, index) => <li key={`${found.kind}-${found.id}-${index}`} id={`staff-search-${index}`} role="option" aria-selected={index === at} onMouseMove={() => setAt(index)} onClick={() => choose(found)}>
        <span><strong>{found.title}</strong><small>{found.detail}</small></span><em>{found.kindName}</em>
      </li>)}</ul>
    </dialog>
  </>;
}
