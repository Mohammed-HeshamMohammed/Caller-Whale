import { useEffect, useRef, useState } from "react";
import type { Me } from "@callerwhale/auth-client";
import { Link } from "../../nav.tsx";
import { profilePath } from "../../profile-path.ts";

const links = [
  { label: "Features", to: "/features" },
  { label: "Why Caller Whale", to: "/why-caller-whale" },
  { label: "Pricing", to: "/pricing" },
  { label: "Security", to: "/security" },
  { label: "Contact", to: "/contact" },
];

type Shown = { name?: string; email?: string; avatar?: unknown; username?: unknown };

/** `dashboard` is set on /dashboard: the website's links give way to the dashboard's own (DashboardBars.tsx puts them in), and a few of them
 * move into the account menu. It says where Profile and Settings open, so they stay inside a dashboard that has them. */
export function SiteHeader({ path, onDark = false, me, onSignOut, savedSession = false, cached = null, openCrm, dashboard }: { path: string; onDark?: boolean; me: Me | null | undefined; onSignOut: () => void; savedSession?: boolean; cached?: Shown | null; openCrm?: () => void; dashboard?: { profile: string; settings: string } }) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const [detached, setDetached] = useState(false);
  // Scrolling down the page moves the header out of the way; scrolling up brings it back.
  const [away, setAway] = useState(false);
  const lastY = useRef(0);
  const header = useRef<HTMLElement>(null);
  const accountMenu = useRef<HTMLDetailsElement>(null);
  useEffect(() => { setMobileOpen(false); if (accountMenu.current) accountMenu.current.open = false; }, [path]);
  useEffect(() => {
    const sync = () => { const y = window.scrollY; setDetached(y > 64); setAway(y > 400 && y > lastY.current); lastY.current = y; };
    sync();
    window.addEventListener("scroll", sync, { passive: true });
    return () => window.removeEventListener("scroll", sync);
  }, []);
  useEffect(() => {
    const close = (event: PointerEvent) => {
      if (accountMenu.current && !accountMenu.current.contains(event.target as Node)) accountMenu.current.open = false;
      if (header.current && !header.current.contains(event.target as Node)) setMobileOpen(false);
    };
    const escape = (event: KeyboardEvent) => { if (event.key === "Escape") { if (accountMenu.current) accountMenu.current.open = false; setMobileOpen(false); } };
    // The dashboard's links are put into the menu from outside, so a press on one is heard here, not through React.
    const picked = (event: MouseEvent) => {
      if ((event.target as Element).closest("#site-mobile-nav a")) setMobileOpen(false);
      if ((event.target as Element).closest(".account-popover a, .account-popover button") && accountMenu.current) accountMenu.current.open = false;
    };
    document.addEventListener("click", picked);
    document.addEventListener("pointerdown", close);
    document.addEventListener("keydown", escape);
    return () => { document.removeEventListener("click", picked); document.removeEventListener("pointerdown", close); document.removeEventListener("keydown", escape); };
  }, []);
  const nav = links.map(link => <Link key={link.to} to={link.to} aria-current={path === link.to || (link.to === "/features" && path.startsWith("/features/")) ? "page" : undefined}>{link.label}</Link>);
  const menu = (known: Shown) => <details className="account-menu" ref={accountMenu}>
    <summary aria-label={`Account menu for ${known.name || known.email}`} title="Account menu"><span className="avatar" aria-hidden="true">{known.avatar ? <img src={String(known.avatar)} alt="" /> : (known.name || known.email || "C").trim().charAt(0).toUpperCase()}</span></summary>
    <div className="account-popover"><span className="account-identity">{known.name || "Your account"}<small>{known.email}</small></span>{!dashboard && <Link to="/dashboard">Dashboard</Link>}{openCrm && <button type="button" onClick={openCrm}>Open CRM</button>}<Link to={dashboard?.profile || profilePath(known)}>Profile</Link><Link to={dashboard?.settings || "/account"}>Settings</Link>{dashboard && <span className="account-site"><Link to="/help">Help</Link><Link to="/pricing">Pricing</Link><Link to="/contact">Contact</Link></span>}<button type="button" onClick={onSignOut}>Sign out</button></div>
  </details>;
  // What is known at once: the person, or (while the session is still being checked) the last-known profile kept on this device.
  const known = me || (me === undefined && savedSession ? cached : null);
  const account = known ? menu(known) : me === undefined && savedSession ? <span className="avatar avatar-pending" aria-hidden="true" /> : <div className="site-auth"><Link className="site-signup" to="/signup">Start calling free <span aria-hidden="true">↗</span></Link></div>;
  return <header ref={header} className={`site-header${dashboard ? " is-dashboard" : ""}${onDark ? detached ? " is-detached" : " is-on-hero" : ""}${detached ? " is-compact" : ""}${away && !mobileOpen ? " is-away" : ""}`}>
    <Link className="site-brand" to="/"><img src="/favicon.svg" alt="" width="34" height="34" />Caller Whale</Link>
    {dashboard ? <nav id="dash-top" key="dash-top" className="site-nav" aria-label="Dashboard pages" /> : <nav className="site-nav" aria-label="Main">{nav}</nav>}
    <div className="site-header-end">{account}<button type="button" className="site-menu-toggle" aria-label="Toggle menu" aria-controls="site-mobile-nav" aria-expanded={mobileOpen} onClick={() => setMobileOpen(open => !open)}>{mobileOpen ? "✕" : "☰"}</button></div>
    <nav id="site-mobile-nav" className="site-mobile-nav" aria-label="Mobile" hidden={!mobileOpen}>{dashboard ? <div id="dash-mobile" /> : nav}{!me && !savedSession && <Link to="/signup">Start calling free</Link>}</nav>
  </header>;
}
