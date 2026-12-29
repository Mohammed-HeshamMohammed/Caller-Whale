import type { ReactNode } from "react";
import { STATUS, type Status } from "./content/features.ts";

/** A page's dark top: a label (or a breadcrumb), the title with its last words in italic (accent), and a line under it. */
export function PageHead({ eyebrow, crumbs, title, accent, lead, children }: { eyebrow?: string; crumbs?: ReactNode; title: string; accent?: string; lead?: string; children?: ReactNode }) {
  return (
    <header className="page-head">
      {crumbs}
      {eyebrow && <span className="eyebrow">{eyebrow}</span>}
      <h1>{title}{accent && <> <em>{accent}</em></>}</h1>
      {lead && <p className="lead">{lead}</p>}
      {children}
    </header>
  );
}

/** The shape of what is being loaded, in grey, where it will be: a few lines, a table's rows, or a page's figures over its table. The words
 *  are for screen readers. It shows only when the wait is long enough to notice. */
export function Loading({ kind = "lines", rows, children = "Loading…" }: { kind?: "lines" | "table" | "page"; rows?: number; children?: string }) {
  const lines = (count: number, columns: number) => Array.from({ length: count }, (_, row) => <span key={row} className="loading-row">{Array.from({ length: columns }, (_, column) => <i key={column} style={{ width: `${46 + ((row * 17 + column * 29) % 46)}%` }} />)}</span>);
  return <div className={`loading loading-${kind}`} role="status">
    <span className="sr-only">{children}</span>
    <div aria-hidden="true">
      {kind === "page" && <><b /><div className="loading-figures"><i /><i /><i /></div></>}
      {kind === "lines" ? lines(rows ?? 3, 1) : lines(rows ?? 6, 4)}
    </div>
  </div>;
}

/** How far along something is: in the app now, in preview, or coming at launch. */
export function StatusBadge({ status }: { status: Status }) {
  return <span className={`badge status-${status}`}>{STATUS[status]}</span>;
}

/** An app screenshot from public/screens, with the words a screen reader needs. */
export function Screen({ file, alt }: { file: string; alt: string }) {
  return <img className="screen" src={`/screens/${file}.webp`} alt={alt} loading="lazy" width={1280} height={800} />;
}
