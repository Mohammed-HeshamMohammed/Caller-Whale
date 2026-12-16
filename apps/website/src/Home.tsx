import type { CSSProperties, ReactNode } from "react";
import type { Me } from "@callerwhale/auth-client";
import { Link } from "./nav.tsx";
import { HeroSideTab } from "./Announcement.tsx";
import { STATUS, featureBySlug, type Feature } from "./content/features.ts";
import { Icon, featureGlyph, type Glyph } from "./icons.tsx";

const Arrow = () => <span className="lp-arr" aria-hidden="true">→</span>;
const i = (n: number) => ({ "--i": n }) as CSSProperties;

/* The problem, told as pairs: what a team does today, and what Caller Whale does instead. Every "with" is in the app now unless marked. */
const tools = ["Spreadsheet", "Skip tracing service", "Dialer", "Texting app", "CRM", "Group chat"];
const pairs: { icon: Glyph; before: string; after: string; status?: "preview" }[] = [
  { icon: "list", before: "Lists copied from tool to tool, with rows lost on the way", after: "Import once: every row kept, the original untouched" },
  { icon: "search", before: "No way to tell which of a lead's numbers to call first", after: "The strongest number first, with the reason" },
  { icon: "phone", before: "Calls in one app, texts in another, notes nowhere", after: "Calls, texts and notes on the lead's own record", status: "preview" },
  { icon: "clock", before: "Callbacks on sticky notes, or forgotten", after: "Every lead has an owner and a dated next step" },
  { icon: "handoff", before: "Deals handed to closers in a chat message", after: "Handoffs that move only when the closer accepts" },
];

/* The hub: every feature, with its own words and status from content/features.ts. */
const side = (slugs: string[]) => slugs.map(featureBySlug).filter((f): f is Feature => Boolean(f));
const left = side(["import-lists", "skip-tracing", "leads-map", "dialer-and-sms"]);
const right = side(["crm", "ai-campaigns", "exports", "backup-and-restore"]);
const facts = [
  ["50 MB", "per CSV import, every row kept"],
  ["Offline", "lists live on your computer"],
  ["$0", "to export your data, any time"],
  ["8", "features, all in one plan"],
];

/* The AI, built and in review: nothing here is live yet, and the section says so. */
const ai: { icon: Glyph; title: string; text: string }[] = [
  { icon: "sparkle", title: "Live captions", text: "of both sides of the call, as they are said" },
  { icon: "clock", title: "Callbacks heard on the call", text: "set as a task in the lead's own time" },
  { icon: "translate", title: "Spanish and English", text: "each line translated as it finishes" },
  { icon: "chat", title: "Summaries and drafted texts", text: "that you check before anything is sent" },
];

const queue = [
  { name: "Maria Reyes", area: "Tampa", tag: "On call", on: true },
  { name: "Daniel Ortiz", area: "Brandon", tag: "Next" },
  { name: "Lena Park", area: "Clearwater", tag: "Callback" },
  { name: "Omar Haddad", area: "St. Petersburg", tag: "New" },
  { name: "Grace Kim", area: "Largo", tag: "New" },
];
const initials = (name: string) => name.split(" ").map(part => part[0]).join("");

/** A picture of the app during a call, drawn in HTML so it stays sharp and light. Sample data only. */
function Stage() {
  return <div className="lp-stage" role="img" aria-label="Caller Whale during a call, with sample data: the call queue, the lead's card with her best number first, the live call, and live captions translated from Spanish with a suggested callback.">
    <div className="lp-window">
      <div className="lp-bar"><i /><i /><i /><span>Calls · Tampa absentee owners</span><b>Preview · sample data</b></div>
      <div className="lp-body">
        <div className="lp-rail">{(["list", "pin", "phone", "board", "chat"] as Glyph[]).map(g => <span key={g} className={g === "phone" ? "is-on" : undefined}><Icon name={g} /></span>)}</div>
        <div className="lp-queue">
          <p className="lp-label">Queue <span>12 of 48</span></p>
          {queue.map(lead => <div key={lead.name} className={`lp-q${lead.on ? " is-on" : ""}`}><span className="lp-av">{initials(lead.name)}</span><span><strong>{lead.name}</strong><small>{lead.area}</small></span><em>{lead.tag}</em></div>)}
        </div>
        <div className="lp-call">
          <div className="lp-who"><span className="lp-av is-lg">MR</span><span><strong>Maria Reyes</strong><small>Absentee owner · Tampa, FL</small></span><em>Motivated</em></div>
          <div className="lp-nums">
            <div className="is-best"><b>1</b><span><strong>(813) 555-0142</strong><small>Best number · mobile</small></span></div>
            <div><b>2</b><span><strong>(813) 555-0187</strong><small>Landline</small></span></div>
          </div>
          <div className="lp-props"><span><strong>3 bd · 2 ba</strong><small>House</small></span><span><strong>1,840 sq ft</strong><small>Built 1998</small></span><span><strong>14 years</strong><small>Owned</small></span></div>
          <div className="lp-live">
            <span className="lp-live-dot" /><strong>Live</strong><time>00:42</time>
            <span className="lp-wave">{Array.from({ length: 18 }, (_, n) => <i key={n} style={i(n)} />)}</span>
            <small>From your local (813) number</small>
          </div>
          <div className="lp-ctrl"><span><Icon name="mic" /></span><span><Icon name="keypad" /></span><span className="is-end"><Icon name="phone" /></span></div>
          <div className="lp-outcomes"><span>Interested</span><span className="is-picked"><Icon name="sparkle" />Callback</span><span>Voicemail</span><span>Not now</span></div>
        </div>
        <div className="lp-cap">
          <p className="lp-label"><Icon name="sparkle" />Live captions <span>ES → EN</span></p>
          <p className="lp-line is-you" style={i(0)}><b>You</b>Hi Maria, this is Sam with Bay Homes.</p>
          <p className="lp-line is-them" style={i(1)}><b>Maria</b>Puedo vender, pero llámeme el martes a las cinco.</p>
          <p className="lp-line is-tr" style={i(2)}>I could sell, but call me Tuesday at five.</p>
          <div className="lp-suggest" style={i(3)}><small><Icon name="sparkle" />Suggested</small><strong>Callback · Tue 5:00 PM</strong><span>In Maria's time zone</span><em>Add</em></div>
        </div>
      </div>
    </div>
    <div className="lp-float is-a"><span className="lp-ok"><Icon name="check" /></span><span><strong>Callback set</strong><small>Tue 5:00 PM, Maria's time</small></span></div>
    <div className="lp-float is-b"><span className="lp-live-dot" /><span><strong>Next call in 3 s</strong><small>Daniel Ortiz · Brandon</small></span></div>
  </div>;
}

function Node({ feature }: { feature: Feature }) {
  return <li><Link className="lp-node" to={`/features/${feature.slug}`}>
    <span className="lp-node-icon"><Icon name={featureGlyph[feature.slug] || "sparkle"} /></span>
    <span className="lp-node-text"><strong>{feature.title}</strong><small>{feature.pitch}</small></span>
    <span className={`lp-status is-${feature.status}`}>{STATUS[feature.status]}</span>
  </Link></li>;
}

const Head = ({ n, label, id, title, accent, children, center = false, extra }: { n: string; label: string; id: string; title: string; accent: string; children: ReactNode; center?: boolean; extra?: ReactNode }) =>
  <header className={`lp-head${center ? " is-center" : ""}`}>
    <p className="lp-eyebrow"><span>{n}</span>{label}{extra}</p>
    <h2 id={id}>{title} <em>{accent}</em></h2>
    <p>{children}</p>
  </header>;

/** The public home page: the problem, how Caller Whale solves it, the AI on the way, and where to start. Feature claims come from content/features.ts. */
export function Home({ me, authBase }: { me: Me | null | undefined; authBase: string }) {
  return <>
    <section className="lp-hero" aria-labelledby="lp-hero-title">
      <div className="lp-hero-copy">
        <p className="lp-pill"><b>AI</b>Live call captions, coming at launch</p>
        <h1 id="lp-hero-title">Stop juggling tools.<br /><em>Start closing deals.</em></h1>
        <p className="lp-hero-lead">One workspace for your lists, skip tracing, calls, texts and deals. Every lead keeps an owner and a next step, so nothing slips between apps.</p>
        <div className="lp-actions">
          {me !== undefined && <Link className="lp-btn" to={me ? "/account" : "/signup"}>{me ? "Open your profile" : "Start calling free"} <Arrow /></Link>}
          <Link className="lp-btn is-ghost" to="/features">Explore features</Link>
        </div>
      </div>
      <Stage />
      {me === null && <HeroSideTab authBase={authBase} />}
    </section>

    <section className="lp-problem" aria-labelledby="lp-problem-title">
      <Head n="01" label="The problem" id="lp-problem-title" title="A calling team juggles" accent="six tools." center>
        A spreadsheet for the list, a skip tracing service, a dialer, a texting app, a CRM and a group chat. Every switch costs time, and a lead can slip through any gap.
      </Head>
      <div className="lp-versus">
        <article className="lp-vs is-before">
          <header><span className="lp-vs-mark"><Icon name="cross" /></span><h3>Without Caller Whale</h3></header>
          <ul className="lp-tools" aria-label="Six separate tools">{tools.map((tool, n) => <li key={tool} style={i(n)}>{tool}</li>)}</ul>
          <ul className="lp-vs-list">{pairs.map(pair => <li key={pair.before}><Icon name={pair.icon} />{pair.before}</li>)}</ul>
        </article>
        <div className="lp-vs-arrow" aria-hidden="true"><Icon name="arrow" /></div>
        <article className="lp-vs is-with">
          <header><span className="lp-vs-mark"><Icon name="check" /></span><h3>With Caller Whale</h3></header>
          <div className="lp-one"><img src="/favicon.svg" alt="" width="34" height="34" /><span><strong>One workspace</strong><small>All six jobs, one record per lead</small></span></div>
          <ul className="lp-vs-list">{pairs.map(pair => <li key={pair.after}><Icon name={pair.icon} /><span>{pair.after}{pair.status && <em className="lp-tag">{STATUS[pair.status]}</em>}</span></li>)}</ul>
        </article>
      </div>
    </section>

    <section className="lp-how" aria-labelledby="lp-how-title">
      <Head n="02" label="How it works" id="lp-how-title" title="Every feature plugs into" accent="one lead record.">
        Eight features, all in one plan and each marked with how far along it is.
      </Head>
      <div className="lp-hub">
        <ul className="lp-hub-side is-left">{left.map(f => <Node key={f.slug} feature={f} />)}</ul>
        <div className="lp-core">
          <span className="lp-core-logo"><img src="/favicon.svg" alt="" width="44" height="44" /></span>
          <strong>Caller Whale</strong>
          <small>One record for each lead</small>
          <ul><li><Icon name="user" />An owner</li><li><Icon name="clock" />A dated next step</li><li><Icon name="list" />The full history</li></ul>
        </div>
        <ul className="lp-hub-side is-right">{right.map(f => <Node key={f.slug} feature={f} />)}</ul>
      </div>
      <dl className="lp-stats">{facts.map(([big, small]) => <div key={big}><dt>{big}</dt><dd>{small}</dd></div>)}</dl>
    </section>

    <section className="lp-ai" aria-labelledby="lp-ai-title">
      <div className="lp-ai-copy">
        <Head n="03" label="AI on every call" id="lp-ai-title" title="A second pair of ears" accent="on every call." extra={<b className="lp-soon">{STATUS.soon}</b>}>
          The assistant listens with your callers, writes down both sides and turns what a lead says into the next step. It is built and being checked now.
        </Head>
        <ul className="lp-ai-list">{ai.map(item => <li key={item.title}><span><Icon name={item.icon} /></span><p><strong>{item.title}</strong> {item.text}</p></li>)}</ul>
      </div>
      <div className="lp-ai-visual" role="img" aria-label="Live captions of a call, with sample data: the lead's Spanish line, its English translation and a suggested callback in her time zone.">
        <span className="lp-ring" />
        <div className="lp-ai-card">
          <p className="lp-label"><Icon name="sparkle" />Live captions <span>ES → EN</span></p>
          <p className="lp-line is-them"><b>Maria</b>Puedo vender, pero llámeme el martes a las cinco.</p>
          <p className="lp-line is-tr">I could sell, but call me Tuesday at five.</p>
          <div className="lp-suggest"><small><Icon name="sparkle" />Suggested</small><strong>Callback · Tue 5:00 PM</strong><span>In Maria's time zone</span><em>Add</em></div>
        </div>
        <span className="lp-orbit is-1"><Icon name="chat" />Text drafted, waiting for you</span>
        <span className="lp-orbit is-2"><Icon name="check" />Wrap-up: Callback</span>
        <span className="lp-orbit is-3"><Icon name="list" />Summary added to the lead</span>
      </div>
    </section>

    <section className="lp-cta" aria-labelledby="lp-cta-title">
      <h2 id="lp-cta-title">One plan. <em>Everything in it.</em></h2>
      <p>Lists, skip tracing, calls, texts, the map, AI campaigns and the CRM for one draft price.</p>
      <div className="lp-actions">
        <Link className="lp-btn" to="/pricing">See pricing <Arrow /></Link>
        {me === null && <Link className="lp-btn is-ghost" to="/signup">Start calling free</Link>}
      </div>
      <Link className="lp-quiet" to="/security"><Icon name="shield" />How we keep your leads safe</Link>
    </section>
  </>;
}
