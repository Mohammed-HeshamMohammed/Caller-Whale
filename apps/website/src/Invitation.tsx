import { useEffect, useRef, useState } from "react";
import type { Auth, Me } from "@callerwhale/auth-client";
import { Link, go } from "./nav.tsx";
import { ApiError } from "./SecondStep.tsx";
import { givesWords, type Invitation } from "./AccessManagement.tsx";
import { rememberInvitationLink } from "./invitation-link.ts";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

// The page every invitation link opens (/dashboard?invitation=<id>&key=<key>), emailed or copied, signed in or not. It says who the
// invitation is from and what it gives, shows the steps (an account, a confirmed email, the access), and does each one it can:
// signed in with the right account, the invitation is claimed (an open link) and accepted at once.

type Preview = { id: string; named?: boolean; card_name?: string; card_message?: string; email: string; org_name: string; owner_name: string; inviter_name: string; account_exists: boolean; scope: string; staff?: boolean; gives: string; open: boolean; email_hidden?: boolean; expires_at?: number };
type About = { from: string; inviter: string; gives: string[]; expiresAt: number; email: string; open: boolean; accountExists: boolean; named?: boolean; emailHidden?: boolean; cardName?: string; cardMessage?: string };
type Phase =
  | { kind: "loading" }
  | { kind: "signed-out" }
  | { kind: "working"; step: string }
  | { kind: "confirm" }
  | { kind: "done"; gives: string[] }
  | { kind: "own" }
  | { kind: "other"; message: string }
  | { kind: "ended"; message: string; accepted?: boolean; notNeeded?: boolean }
  | { kind: "offline" };

async function ask(auth: Auth, base: string, method: string, path: string, body?: object) {
  const token = await auth.accessToken();
  if (!token) throw new ApiError("Sign in again to continue.", "signed_out");
  const response = await steadyFetch(`${base}${path}`, { method, headers: { Authorization: `Bearer ${token}`, ...(body ? { "Content-Type": "application/json" } : {}) }, body: body ? JSON.stringify(body) : undefined });
  const result = await response.json().catch(() => null);
  if (!response.ok) throw new ApiError(result?.error || "The request could not be completed.", result?.code || "");
  return result;
}

const splitGives = (words: string) => words.split(/, plus | \+ /).map(part => part.trim()).filter(Boolean).map(part => part.replace(/of their own/, "of your own")).map(part => part.charAt(0).toUpperCase() + part.slice(1));
/** Where an invitation is into: Caller Whale's own team only when it gives a place on it, not when it only gives an agency. */
const fromOf = (scope: string, org: string, staff = true) => scope === "platform" ? staff ? "the Caller Whale team" : "Caller Whale" : org || "an agency";
function untilWords(at: number) {
  if (!at) return "";
  const hours = Math.round((at * 1000 - Date.now()) / 3_600_000);
  if (hours <= 0) return "it ends soon";
  if (hours < 48) return `for the next ${hours} ${hours === 1 ? "hour" : "hours"}`;
  return `until ${new Date(at * 1000).toLocaleDateString(undefined, { weekday: "long", day: "numeric", month: "long" })}`;
}

export function InvitationPage({ me, auth, authBase }: { me: Me | null; auth: Auth; authBase: string }) {
  const query = new URLSearchParams(window.location.search);
  const raw = query.get("invitation") || "";
  // A named link (callerwhale.com/dashboard?invitation=rana-the-smartest) carries its name in place of the id, and the name is its key;
  // the preview says which invitation it is.
  const named = raw !== "" && !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(raw);
  const key = named ? raw.toLowerCase() : query.get("key") || "";
  const [id, setId] = useState(named ? "" : raw);
  const [about, setAbout] = useState<About | null>(null);
  const [phase, setPhase] = useState<Phase>({ kind: "loading" });
  const [busy, setBusy] = useState(false);
  const [note, setNote] = useState("");
  const [copied, setCopied] = useState(false);
  const started = useRef(false);

  // What the link says, before anyone is signed in (the key proves the link; it is used up once the invitation is claimed or used).
  useEffect(() => {
    if (!key) { if (!me) setPhase({ kind: "signed-out" }); return; }
    steadyFetch(`${authBase}/v1/invitations/${encodeURIComponent(named ? key : raw)}/preview?key=${encodeURIComponent(key)}`)
      .then(async response => {
        const body: Preview = await response.json().catch(() => ({}));
        if (!response.ok) { if (!me || named) setPhase({ kind: "ended", message: (body as { error?: string }).error || "This invitation link has ended or was already used." }); return; }
        setAbout({ from: fromOf(body.scope, body.org_name, body.staff), inviter: body.inviter_name || body.owner_name, gives: splitGives(body.gives || ""), expiresAt: body.expires_at || 0, email: body.email, open: body.open, accountExists: Boolean(body.account_exists), named: Boolean(body.named), emailHidden: Boolean(body.email_hidden), cardName: body.card_name || "", cardMessage: body.card_message || "" });
        if (body.id) setId(body.id);
        if (!me) {
          // Signing in or up comes back here, with the key for an open link (it is claimed with it).
          rememberInvitationLink(body.id || raw);
          try { window.sessionStorage.setItem("cw-after-signin", `/dashboard?invitation=${encodeURIComponent(body.id || raw)}${body.open ? `&key=${encodeURIComponent(key)}` : ""}`); } catch { /* signing in then opens the dashboard */ }
          setPhase({ kind: "signed-out" });
        }
      })
      .catch(() => { if (!me || named) setPhase({ kind: "offline" }); });
  }, [authBase, raw, key, me, named]);

  // Signed in: claim an open link, then accept. Each answer the server gives becomes a step the person can act on.
  const run = async () => {
    setBusy(true); setNote("");
    try {
      if (key) { setPhase({ kind: "working", step: "Checking your invitation…" }); await ask(auth, authBase, "POST", `/v1/me/invitations/${encodeURIComponent(id)}/claim`, { key }); }
      setPhase({ kind: "working", step: "Checking your invitation…" });
      const item: Invitation = (await ask(auth, authBase, "GET", `/v1/me/invitations/${encodeURIComponent(id)}`)).invitation;
      setAbout(current => ({ from: fromOf(item.scope, item.org_name || "", Boolean(item.role)), inviter: item.inviter_name || item.owner_name || current?.inviter || "", gives: splitGives(givesWords(item)), expiresAt: item.expires_at, email: item.email, open: Boolean(item.open_link), accountExists: true, cardName: item.card_name || current?.cardName || "", cardMessage: item.card_message || current?.cardMessage || "" }));
      if (item.status === "blocked") { setPhase({ kind: "ended", message: `This invitation cannot be used yet: ${item.status_reason || "the agency has to fix something first."} Ask whoever invited you.` }); return; }
      setPhase({ kind: "working", step: "Giving you access…" });
      await ask(auth, authBase, "POST", `/v1/me/invitations/${encodeURIComponent(id)}/accept`);
      setPhase({ kind: "done", gives: splitGives(givesWords(item)) });
    } catch (cause) {
      if (!(cause instanceof ApiError)) { setPhase({ kind: "offline" }); return; }
      const code = cause.code;
      const message = cause instanceof Error ? cause.message : "This invitation cannot be opened.";
      if (code === "own_link") setPhase({ kind: "own" });
      else if (code === "email_unverified") setPhase({ kind: "confirm" });
      else if (code === "other_address") setPhase({ kind: "other", message });
      else if (code === "accepted") setPhase({ kind: "ended", message: "You already accepted this invitation, so the access is yours.", accepted: true });
      else setPhase({ kind: "ended", message, notNeeded: code === "not_needed" });
    } finally { setBusy(false); }
  };
  useEffect(() => { if (me && id && !started.current) { started.current = true; void run(); } }, [me, id]);

  const resend = async () => {
    setBusy(true); setNote("");
    try { await ask(auth, authBase, "POST", "/v1/email/resend"); setNote(`A new confirmation email is on its way to ${me?.email}.`); }
    catch (cause) { setNote(cause instanceof Error ? cause.message : "Could not send the email."); }
    setBusy(false);
  };
  const confirmedNow = async () => { try { await auth.refresh(); } catch { /* the check below says what is still missing */ } void run(); };
  const switchAccount = async () => {
    setBusy(true);
    try { window.sessionStorage.setItem("cw-after-signin", `/dashboard?invitation=${encodeURIComponent(id)}${key ? `&key=${encodeURIComponent(key)}` : ""}`); } catch { /* signing in then opens the dashboard */ }
    await auth.signOut();
    window.location.replace(key ? window.location.href : "/signin");
  };
  const copy = async () => { try { await navigator.clipboard.writeText(window.location.href); setCopied(true); } catch { setCopied(false); } };

  // The steps: an account, a confirmed email (an open link's new account), the access.
  const confirmStep = phase.kind === "confirm" || Boolean(about?.open) || Boolean(about?.named && !about.accountExists);
  const at = phase.kind === "done" ? 3 : phase.kind === "confirm" ? 2 : me ? (confirmStep ? 2 : 3) : 1;
  const steps = [
    { n: 1, label: me ? "Signed in" : about?.accountExists ? "Sign in" : "Your account" },
    ...(confirmStep ? [{ n: 2, label: "Confirm your email" }] : []),
    { n: 3, label: "You're in" },
  ];
  const gives = phase.kind === "done" ? phase.gives : about?.gives || [];
  const signUpTo = `/signup?invitation=${encodeURIComponent(id)}&key=${encodeURIComponent(key)}`;
  // A named link's address is masked (it can be guessed): the person types it in full.
  const signInTo = `/signin${about?.email && !about.emailHidden ? `?email=${encodeURIComponent(about.email)}` : ""}`;

  return <div className="invite-page">
    <section className="invite-card card" aria-labelledby="invite-title">
      <header className="invite-head">
        <span className="invite-mark" aria-hidden="true">✉</span>
        <span className="eyebrow">Invitation</span>
        <h1 id="invite-title">{phase.kind === "done" ? (about?.cardName ? `You're in, ${about.cardName}` : "You're in") : phase.kind === "ended" && phase.notNeeded ? "You don't need this invitation" : about?.cardName ? `${about.cardName}, you're invited` : about ? `Join ${about.from}` : phase.kind === "ended" ? "This invitation can't be used" : phase.kind === "offline" ? "We couldn't open this invitation" : "You're invited"}</h1>
        {about?.inviter && phase.kind !== "done" && <p className="muted">{about.inviter} invited you{about.cardName ? ` to join ${about.from}` : ""}{about.email ? <> as <strong>{about.email}</strong></> : ""}.</p>}
        {about?.cardMessage && phase.kind !== "ended" && <blockquote className="invite-message">“{about.cardMessage}”{about.inviter ? <footer className="muted"> — {about.inviter}</footer> : null}</blockquote>}
      </header>

      {gives.length > 0 && phase.kind !== "ended" && <div className="invite-gives">
        <h2>{phase.kind === "done" ? "Your access" : "What you get"}</h2>
        <ul>{gives.map(item => <li key={item}><span aria-hidden="true">✓</span>{item}</li>)}</ul>
      </div>}

      {phase.kind !== "ended" && phase.kind !== "own" && phase.kind !== "other" && phase.kind !== "offline" && <ol className="invite-steps" aria-label="Steps">
        {steps.map(step => <li key={step.n} className={step.n < at || phase.kind === "done" ? "done" : step.n === at ? "current" : ""} aria-current={step.n === at && phase.kind !== "done" ? "step" : undefined}><span>{step.n < at || phase.kind === "done" ? "✓" : steps.indexOf(step) + 1}</span>{step.label}</li>)}
      </ol>}

      <div className="invite-body" aria-live="polite">
        {phase.kind === "loading" && <p className="muted" role="status">Opening your invitation…</p>}
        {phase.kind === "working" && <p className="invite-working" role="status"><span className="invite-spinner" aria-hidden="true" />{phase.step}</p>}

        {phase.kind === "signed-out" && !key && <>
          <p>Sign in to see this invitation. If you don't have an account yet, open the link from your invitation again.</p>
          <div className="invite-actions"><Link className="button primary" to="/signin">Sign in</Link></div>
        </>}
        {phase.kind === "signed-out" && key && about && (about.open
          ? <>
            <p>This link works once{about.expiresAt ? `, ${untilWords(about.expiresAt)}` : ""}. Create your account, or sign in if you already have one: the access is given as soon as you're in.</p>
            <div className="invite-actions"><Link className="button primary" to={signUpTo}>Create my account</Link><Link className="button raised" to="/signin">I have an account</Link></div>
            <p className="invite-small muted">A new account confirms its email first: we send you a link.</p>
          </>
          : <>
            <p>It works only for <strong>{about.email}</strong>{about.expiresAt ? `, ${untilWords(about.expiresAt)}` : ""}. {about.accountExists ? "Sign in with that address and the access is given straight away." : about.named ? "Create your account with that address, then confirm your email: the access is given right after." : "Create your account with that address and the access is given straight away."}</p>
            <div className="invite-actions">{about.accountExists ? <Link className="button primary" to={signInTo}>Sign in as {about.email}</Link> : <Link className="button primary" to={signUpTo}>Create my account</Link>}</div>
          </>)}

        {phase.kind === "confirm" && <>
          <p>One more step: confirm your email. We sent a link to <strong>{me?.email}</strong>. Open it, then come back here; the access is given as soon as it's confirmed.</p>
          <div className="invite-actions"><button type="button" className="button primary" disabled={busy} onClick={() => void confirmedNow()}>I've confirmed it</button><button type="button" className="button raised" disabled={busy} onClick={() => void resend()}>Send the email again</button></div>
          {note && <p className="invite-small muted" role="status">{note}</p>}
        </>}

        {phase.kind === "done" && <>
          <p>Everything above is yours now{about?.inviter ? `, from ${about.inviter}` : ""}.</p>
          <div className="invite-actions"><button type="button" className="button primary" onClick={() => window.location.assign("/dashboard")}>Open my dashboard</button></div>
        </>}

        {phase.kind === "own" && <>
          <p>This is your invitation link. Send it to the person you're inviting: opening it yourself doesn't use it.</p>
          <div className="invite-actions"><button type="button" className="button primary" onClick={() => void copy()}>{copied ? "Link copied" : "Copy the link"}</button><button type="button" className="button raised" onClick={() => go("/dashboard")}>Back to my dashboard</button></div>
        </>}

        {phase.kind === "other" && <>
          <p>{phase.message}</p>
          <p className="muted">You're signed in as <strong>{me?.email}</strong>.</p>
          <div className="invite-actions"><button type="button" className="button primary" disabled={busy} onClick={() => void switchAccount()}>Sign out and use the invited address</button><button type="button" className="button raised" onClick={() => go("/dashboard")}>Keep this account</button></div>
        </>}

        {phase.kind === "offline" && <>
          <p>Caller Whale didn't answer just now. Check your connection and try again: the link still works.</p>
          <div className="invite-actions"><button type="button" className="button primary" onClick={() => window.location.reload()}>Try again</button></div>
        </>}

        {phase.kind === "ended" && <>
          <p>{phase.message}</p>
          {!phase.accepted && !phase.notNeeded && <p className="muted">Ask whoever invited you for a new link.</p>}
          <div className="invite-actions">{me ? <button type="button" className="button primary" onClick={() => window.location.assign("/dashboard")}>Open my dashboard</button> : <Link className="button primary" to="/">Go to Caller Whale</Link>}</div>
        </>}
      </div>
    </section>
    <p className="invite-foot muted">Not expecting this? You can ignore it: nothing happens unless you sign in and continue.</p>
  </div>;
}
