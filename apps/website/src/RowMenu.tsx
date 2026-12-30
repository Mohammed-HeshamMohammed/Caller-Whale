import { useEffect, useId, useRef, useState } from "react";

/** note: a few words beside the label, such as how often it can still be done or when. */
export type RowAction = { label: string; run: () => void; danger?: boolean; note?: string; disabled?: boolean };

/** A row's actions, behind ⋯. It opens over everything, so a scrolling table never cuts it, and closes on a click outside, Escape or a scroll. */
export function RowMenu({ label, items, disabled }: { label: string; items: RowAction[]; disabled?: boolean }) {
  const id = useId();
  const button = useRef<HTMLButtonElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  useEffect(() => {
    if (!open) return;
    const close = () => list.current?.hidePopover();
    document.addEventListener("scroll", close, { capture: true, passive: true });
    window.addEventListener("resize", close);
    return () => { document.removeEventListener("scroll", close, { capture: true }); window.removeEventListener("resize", close); };
  }, [open]);
  /** Under its button, or over it where there is no room, inside the page's edges. */
  const place = () => {
    const at = button.current!.getBoundingClientRect(), box = list.current!;
    const under = at.bottom + 6 + box.offsetHeight <= window.innerHeight || at.top < box.offsetHeight + 6;
    box.style.left = `${Math.max(8, at.right - box.offsetWidth) + window.scrollX}px`;
    box.style.top = `${(under ? at.bottom + 6 : at.top - box.offsetHeight - 6) + window.scrollY}px`;
  };
  if (!items.length) return null;
  return <>
    <button ref={button} type="button" className="members-menu-button" popoverTarget={id} aria-haspopup="menu" aria-expanded={open} aria-label={`Actions for ${label}`} disabled={disabled}>⋯</button>
    <div ref={list} id={id} popover="auto" className="members-menu-list" role="menu" onToggle={event => { const now = event.newState === "open"; if (now) place(); setOpen(now); }}>
      {items.map(item => <button key={item.label} type="button" role="menuitem" className={item.danger ? "danger" : ""} disabled={item.disabled} onClick={() => { list.current?.hidePopover(); item.run(); }}>{item.label}{item.note && <small>{item.note}</small>}</button>)}
    </div>
  </>;
}
