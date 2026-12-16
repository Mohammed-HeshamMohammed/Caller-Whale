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

/** How far along something is: in the app now, in preview, or coming at launch. */
export function StatusBadge({ status }: { status: Status }) {
  return <span className={`badge status-${status}`}>{STATUS[status]}</span>;
}

/** An app screenshot from public/screens, with the words a screen reader needs. */
export function Screen({ file, alt }: { file: string; alt: string }) {
  return <img className="screen" src={`/screens/${file}.webp`} alt={alt} loading="lazy" width={1280} height={800} />;
}
