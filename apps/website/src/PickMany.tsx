import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";

export type Choice = { value: string; label: string };

/** Picks several from a list: a button that says what is picked and opens the list to tick. What was ticked counts once the list closes,
 * so a list that saves by itself saves once; Escape leaves everything as it was. */
export function PickMany({ label, choices, value, onChange, empty = "None", none = "Nobody to choose yet.", most, disabled }: { label: string; choices: Choice[]; value: string[]; onChange: (value: string[]) => void; empty?: string; none?: string; most?: number; disabled?: boolean }) {
  const id = useId();
  const button = useRef<HTMLButtonElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const [ticked, setTicked] = useState<string[]>([]);
  const [open, setOpen] = useState(false);
  const dropped = useRef(false);
  const shown = open ? ticked : value;
  const names = choices.filter(choice => shown.includes(choice.value)).map(choice => choice.label);
  /** Under its button, or over it where there is no room. */
  const place = () => {
    const at = button.current!.getBoundingClientRect(), box = list.current!;
    box.style.minWidth = `${at.width}px`;
    const left = Math.max(8, Math.min(at.left, document.documentElement.clientWidth - box.offsetWidth - 8));
    const under = at.bottom + 6 + box.offsetHeight <= window.innerHeight || at.top < box.offsetHeight + 6;
    box.style.left = `${left + window.scrollX}px`;
    box.style.top = `${(under ? at.bottom + 6 : at.top - box.offsetHeight - 6) + window.scrollY}px`;
  };
  // The dashboard scrolls inside its own panel: the open list goes along with its button.
  useEffect(() => {
    if (!open) return;
    document.addEventListener("scroll", place, { capture: true, passive: true });
    window.addEventListener("resize", place);
    return () => { document.removeEventListener("scroll", place, { capture: true }); window.removeEventListener("resize", place); };
  }, [open]);
  const toggled = (now: boolean) => {
    if (now) { dropped.current = false; setTicked(value); setOpen(true); place(); return; }
    setOpen(false);
    if (!dropped.current && (ticked.length !== value.length || ticked.some(one => !value.includes(one)))) onChange(ticked);
  };
  const drop = (event: KeyboardEvent) => { if (event.key === "Escape") dropped.current = true; };
  return <>
    <button ref={button} type="button" className="pick-many" popoverTarget={id} disabled={disabled} aria-label={`${label}: ${names.join(", ") || empty}`} title={names.join(", ")} onKeyDown={drop}><span className={names.length ? "" : "muted"}>{names.join(", ") || empty}</span></button>
    <div ref={list} id={id} popover="auto" className="pick-many-list" role="group" aria-label={label} onToggle={event => toggled(event.newState === "open")} onKeyDown={drop}>
      {choices.length === 0 ? <p className="muted">{none}</p> : <div>{choices.map(choice => <label key={choice.value}><input type="checkbox" checked={shown.includes(choice.value)} disabled={!shown.includes(choice.value) && most !== undefined && shown.length >= most} onChange={event => setTicked(event.target.checked ? [...ticked, choice.value] : ticked.filter(one => one !== choice.value))} /><span>{choice.label}</span></label>)}</div>}
      <button type="button" className="button primary" onClick={() => list.current?.hidePopover()}>Done</button>
    </div>
  </>;
}
