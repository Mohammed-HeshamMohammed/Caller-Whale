#!/usr/bin/env node
// Builds every PDF in docs/pdf-library/ from the Markdown docs, so the PDFs never drift from the pages.
//
//   node tools/docs-pdf.mjs            build every PDF in BOOKS
//   node tools/docs-pdf.mjs --html     write the HTML only (open it in a browser to check the diagrams)
//
// No npm packages: each book becomes one HTML page that draws the Markdown with marked and the diagrams with Mermaid (both
// pinned, from jsDelivr), and Chrome or Edge, headless, prints it. Set CHROME to the browser's path if it is not found.

import { existsSync, mkdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { dirname, join, relative, resolve } from "node:path";
import { tmpdir } from "node:os";
import { fileURLToPath, pathToFileURL } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");

// dir: where the PDF goes. short: one page of the docs on its own, without a cover or contents.
const SIMPLE = "docs/pdf-library/product/at-a-glance";
const short = (file, title, part) => ({ dir: SIMPLE, file, title, short: true, parts: [`docs/1-product/what-it-is/at-a-glance/${part}`] });
const DETAILED = "docs/pdf-library/product/in-depth";
const DETAILED_PAGES = [
  ["lists-and-importing", "Lists and importing"], ["skip-tracing", "Skip tracing"], ["dialer-and-sms", "Dialer and SMS"],
  ["crm", "CRM"], ["team-chat-and-inbox", "Team chat and inbox"], ["leads-map", "Leads map"], ["ai", "AI"],
  ["exports-backup-restore", "Exports, backup and restore"], ["accounts-security-billing", "Accounts, security and billing"],
  ["staff-dashboard", "The staff dashboard"], ["the-apps", "The apps"], ["roles", "A day with each role"], ["status", "Where each part stands"], ["glossary", "Words we use"],
];
const detailed = ([name, title]) => ({
  dir: DETAILED, file: `${name}.pdf`, title: `Caller Whale: ${title}`, short: true,
  parts: [`docs/1-product/what-it-is/in-depth/${name}.md`],
});
const FLOW_SIMPLE = ["overview", "lead-journey", "a-list-comes-in", "checking-numbers", "a-call", "a-lead-calls-back", "the-browser-phone", "a-text", "stopping-texts", "ready-to-text", "budgets", "passing-a-lead-on", "a-deal", "an-email", "team-chat", "an-invitation", "signing-in", "keeping-leads-safe", "exporting", "getting-things-back", "a-data-request", "leads-from-outside", "ai-help", "the-map", "a-client-approves", "the-system"];
const FLOW_DETAILED = ["lead-journey", "list-import", "skip-tracing", "a-call", "incoming-call", "sip-and-the-browser-phone", "a-text", "a-text-thread", "stopping-texts-and-calls", "carrier-registration", "budgets", "a-handoff", "a-deal", "an-email", "team-chat", "an-invitation", "sign-in", "exports", "getting-things-back", "a-data-request", "leads-from-outside", "ai-help", "merge-and-archive", "the-map", "client-approval", "system-map"];
const titleOf = path => readFileSync(join(root, path), "utf8").split(String.fromCharCode(10))[0].replace(/^# /, "").trim();
// A folder of pages: one PDF and one all-in-one page with all of them, and a short PDF of each. The PDFs go in the PDF library,
// in the same place as the folder: docs/2-work/tasks/engineering/in-depth -> docs/pdf-library/tasks/engineering/in-depth.
const libraryOf = base => base.replace(/^docs\/\d-[a-z]+\//, "docs/pdf-library/").replace("/what-it-is", "/product");
const folderBooks = (base, names, title, all, first = []) => [
  { dir: libraryOf(base), file: `${all}.pdf`, title, allInOne: `${base}/all-in-one.md`, parts: [...first, ...names].map(n => `${base}/${n}.md`) },
  ...names.map(n => ({ dir: libraryOf(base), file: `${n.split("/").join("-")}.pdf`, short: true, title: titleOf(`${base}/${n}.md`), parts: [`${base}/${n}.md`] })),
];
const flowBooks = (folder, names, title, all) => folderBooks(`docs/1-product/flow-charts/${folder}`, names, title, all);
// The tasks are split by field (engineering, product, company); each field has its areas, at a glance and in depth.
const TASK_FIELDS = [
  ["engineering", "engineering", ["crm-backend", "calls-and-texts", "web-frontend", "data", "ai-and-connections", "security",
    "infrastructure", "mobile-and-desktop", "testing", "tech-research"]],
  ["product", "product", ["product-specs", "docs"]],
  ["company", "company", ["business", "legal"]],
];
const PLANS_DETAILED = [
  "people-teams-chats-clients/README",
  "people-teams-chats-clients/01-people-and-invitations",
  "people-teams-chats-clients/02-teams-and-leads",
  "people-teams-chats-clients/03-chats",
  "people-teams-chats-clients/04-clients",
  "people-teams-chats-clients/05-calls-and-budgets",
  "people-teams-chats-clients/06-do-not-call",
  "people-teams-chats-clients/07-platform-and-rollout",
  "people-teams-chats-clients/08-for-the-lawyer",
  "people-teams-chats-clients/09-repository-and-releases",
  "people-teams-chats-clients/checks-by-hand",
  "messaging-sms-voice",
  "messaging-sms-voice-detail",
  "calls-and-texts/README",
  "calls-and-texts/01-how-a-caller-calls",
  "calls-and-texts/02-dialing-style",
  "calls-and-texts/03-when-someone-answers",
  "ai-connectors",
  "staff-dashboard",
  "provisioning-service",
  "web-rebuild/README",
  "web-rebuild/01-experience",
  "web-rebuild/02-discovery",
  "web-rebuild/03-security",
  "web-rebuild/04-delivery",
  "web-rebuild/05-selected-direction",
  "web-rebuild/06-architecture-contracts",
  "web-rebuild/07-journeys-permissions",
  "web-rebuild/08-content-assets-communications",
  "web-rebuild/09-components-interactions",
  "web-rebuild/10-operations-runbooks",
  "web-rebuild/11-work-breakdown-decisions",
  "web-rebuild/12-verification-matrix",
  "web-rebuild/13-future-scope",
  "web-rebuild/14-web-session-target",
  "web-rebuild/15-web-artifacts",
  "web-rebuild/pages/admin-mode",
  "web-rebuild/pages/compare",
  "web-rebuild/pages/contact",
  "web-rebuild/pages/dashboard-account",
  "web-rebuild/pages/dashboard-downloads",
  "web-rebuild/pages/dashboard-security",
  "web-rebuild/pages/dashboard-usage",
  "web-rebuild/pages/dashboard",
  "web-rebuild/pages/features",
  "web-rebuild/pages/forgot-password",
  "web-rebuild/pages/home",
  "web-rebuild/pages/not-found",
  "web-rebuild/pages/pricing",
  "web-rebuild/pages/privacy",
  "web-rebuild/pages/reset-password",
  "web-rebuild/pages/security",
  "web-rebuild/pages/signin",
  "web-rebuild/pages/signup",
  "web-rebuild/pages/staff-audit",
  "web-rebuild/pages/staff-invitations",
  "web-rebuild/pages/staff-monitoring",
  "web-rebuild/pages/staff-people",
  "web-rebuild/pages/staff-roles",
  "web-rebuild/pages/staff-workspaces",
  "web-rebuild/pages/terms",
  "web-rebuild/pages/verify",
];
const PLANS_PM = ["overview", "charter", "phases", "time-plan", "milestones", "work-breakdown", "critical-path", "roles", "risks", "resources-and-costs", "quality", "communication", "change-control", "status", "decisions", "launch-readiness"];
const BOOKS = [
  {
    dir: SIMPLE,
    file: "one-page-overview.pdf",
    title: "Caller Whale: overview",
    onePage: true,
    parts: ["docs/1-product/what-it-is/at-a-glance/one-page-overview.md"],
  },
  {
    dir: SIMPLE,
    file: "product-at-a-glance.pdf",
    allInOne: "docs/1-product/what-it-is/at-a-glance/all-in-one.md",
    title: "Caller Whale at a glance",
    parts: [
      "docs/1-product/what-it-is/at-a-glance/what-is-caller-whale.md",
      "docs/1-product/what-it-is/at-a-glance/who-it-is-for.md",
      "docs/1-product/what-it-is/at-a-glance/how-it-works.md",
      "docs/1-product/what-it-is/at-a-glance/main-service.md",
      "docs/1-product/what-it-is/at-a-glance/other-features.md",
      "docs/1-product/what-it-is/at-a-glance/a-day.md",
    ],
  },
  {
    dir: SIMPLE,
    file: "explained-simply.pdf",
    title: "Caller Whale, explained simply",
    parts: ["docs/1-product/what-it-is/at-a-glance/explained-simply.md"],
  },
  short("what-is-caller-whale.pdf", "What is Caller Whale", "what-is-caller-whale.md"),
  short("who-it-is-for.pdf", "Who Caller Whale is for", "who-it-is-for.md"),
  short("how-it-works.pdf", "How Caller Whale works", "how-it-works.md"),
  short("calling-and-texting.pdf", "Caller Whale: calling and texting", "main-service.md"),
  short("everything-else.pdf", "Caller Whale: everything else", "other-features.md"),
  short("a-day.pdf", "A day with Caller Whale", "a-day.md"),
  {
    dir: DETAILED,
    file: "product-in-depth.pdf",
    allInOne: "docs/1-product/what-it-is/in-depth/all-in-one.md",
    title: "Caller Whale in depth",
    parts: DETAILED_PAGES.map(([name]) => `docs/1-product/what-it-is/in-depth/${name}.md`),
  },
  ...DETAILED_PAGES.map(detailed),
  ...flowBooks("at-a-glance", FLOW_SIMPLE, "Caller Whale: flow charts at a glance", "flow-charts-at-a-glance"),
  ...flowBooks("in-depth", FLOW_DETAILED, "Caller Whale: flow charts in depth", "flow-charts-in-depth"),
  ...TASK_FIELDS.flatMap(([f, title, areas]) => [
    ...folderBooks(`docs/2-work/tasks/${f}/at-a-glance`, areas, `Caller Whale: ${title} tasks at a glance`, `${f}-tasks-at-a-glance`),
    ...folderBooks(`docs/2-work/tasks/${f}/in-depth`, areas, `Caller Whale: ${title} tasks in depth`, `${f}-tasks-in-depth`),
  ]),
  { dir: "docs/pdf-library/tasks", file: "tasks-at-a-glance.pdf", title: "Caller Whale: tasks at a glance",
    parts: ["docs/2-work/tasks/overview.md", ...TASK_FIELDS.flatMap(([f, , areas]) => areas.map(a => `docs/2-work/tasks/${f}/at-a-glance/${a}.md`))] },
  { dir: "docs/pdf-library/tasks", file: "tasks-in-depth.pdf", title: "Caller Whale: tasks in depth",
    parts: ["docs/2-work/tasks/README.md", "docs/2-work/tasks/by-phase.md", ...TASK_FIELDS.flatMap(([f, , areas]) => areas.map(a => `docs/2-work/tasks/${f}/in-depth/${a}.md`))] },
  { dir: "docs/pdf-library/tasks", file: "overview.pdf", short: true, title: "Caller Whale: all the tasks at a glance", parts: ["docs/2-work/tasks/overview.md"] },
  { dir: "docs/pdf-library/tasks", file: "by-phase.pdf", short: true, title: "Caller Whale: tasks by phase", parts: ["docs/2-work/tasks/by-phase.md"] },
  ...folderBooks("docs/2-work/plans/at-a-glance", ["overview", "people-teams-chats-clients", "messaging", "calls-and-texts", "ai-connections", "provisioning", "web-rebuild"],
    "Caller Whale: plans at a glance", "plans-at-a-glance"),
  ...folderBooks("docs/2-work/plans/in-depth", PLANS_DETAILED, "Caller Whale: plans in depth", "plans-in-depth", ["README"]),
  ...folderBooks("docs/3-company/team", ["mohammed", "ahmed", "magdy", "reem", "nadra", "joojoo", "geeha", "joe", "how-we-work"],
    "Caller Whale: the team", "team", ["README"]),
  ...folderBooks("docs/2-work/plans/project-management", PLANS_PM, "Caller Whale: the project plan", "project-plan"),
  { dir: "docs/pdf-library/research", file: "tech-research-topics.pdf", short: true, title: "Caller Whale: tech research topics",
    parts: ["docs/2-work/research/tech-research-topics.md"] },
  {
    dir: "docs/pdf-library/product",
    file: "product-guide.pdf",
    allInOne: "docs/1-product/what-it-is/all-in-one.md",
    title: "Caller Whale: product guide",
    parts: [
      "docs/1-product/what-it-is/at-a-glance/what-is-caller-whale.md",
      "docs/1-product/what-it-is/at-a-glance/who-it-is-for.md",
      "docs/1-product/what-it-is/at-a-glance/how-it-works.md",
      "docs/1-product/what-it-is/at-a-glance/main-service.md",
      "docs/1-product/what-it-is/at-a-glance/other-features.md",
      "docs/1-product/what-it-is/at-a-glance/a-day.md",
      "docs/1-product/what-it-is/in-depth/lists-and-importing.md",
      "docs/1-product/what-it-is/in-depth/skip-tracing.md",
      "docs/1-product/what-it-is/in-depth/dialer-and-sms.md",
      "docs/1-product/what-it-is/in-depth/crm.md",
      "docs/1-product/what-it-is/in-depth/team-chat-and-inbox.md",
      "docs/1-product/what-it-is/in-depth/leads-map.md",
      "docs/1-product/what-it-is/in-depth/ai.md",
      "docs/1-product/what-it-is/in-depth/exports-backup-restore.md",
      "docs/1-product/what-it-is/in-depth/accounts-security-billing.md",
      "docs/1-product/what-it-is/in-depth/staff-dashboard.md",
      "docs/1-product/what-it-is/in-depth/the-apps.md",
      "docs/1-product/what-it-is/in-depth/roles.md",
      "docs/1-product/what-it-is/in-depth/status.md",
      "docs/1-product/what-it-is/in-depth/glossary.md",
      ...FLOW_DETAILED.map(n => `docs/1-product/flow-charts/in-depth/${n}.md`),
    ],
  },
];

const MARKED = "https://cdn.jsdelivr.net/npm/marked@15.0.12/marked.min.js";
const MERMAID = "https://cdn.jsdelivr.net/npm/mermaid@11.6.0/dist/mermaid.min.js";

function browser() {
  const candidates = [
    process.env.CHROME,
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "/usr/bin/google-chrome",
    "/usr/bin/chromium",
  ].filter(Boolean);
  const found = candidates.find(path => existsSync(path));
  if (!found) throw new Error("No Chrome or Edge found. Set CHROME to its path.");
  return found;
}

// Colour for the diagrams. Nodes are coloured by meaning with classDef in the Markdown (see docs/pdf-library/product/README.md); these
// are the defaults. cScale colours the branches of mind maps and timelines, in order from cScale1: so a "where it stands" map
// listing In progress, Built, Planned comes out blue, teal, amber.
const THEME = {
  fontFamily: '"Segoe UI", system-ui, sans-serif',
  primaryColor: "#E0F2FE", primaryBorderColor: "#0284C7", primaryTextColor: "#0C4A6E",
  secondaryColor: "#FEF3C7", tertiaryColor: "#F1F5F9",
  lineColor: "#475569", textColor: "#1E293B",
  clusterBkg: "#F8FAFC", clusterBorder: "#94A3B8", edgeLabelBackground: "#FFFFFF",
  pie1: "#2563EB", pie2: "#D97706", pie3: "#0D9488", pie4: "#0891B2", pie5: "#9333EA", pie6: "#64748B",
  pieStrokeColor: "#FFFFFF", pieOuterStrokeColor: "#FFFFFF", pieSectionTextColor: "#FFFFFF", pieSectionTextSize: "16px",
  pieLegendTextSize: "16px", pieTitleTextSize: "20px",
  actorBkg: "#E0F2FE", actorBorder: "#0284C7", signalColor: "#334155", noteBkgColor: "#FEF3C7", noteBorderColor: "#D97706",
  ...Object.fromEntries(["#1E3A8A", "#2563EB", "#0D9488", "#D97706", "#9333EA", "#16A34A", "#DB2777", "#EA580C", "#4F46E5",
    "#059669", "#0891B2", "#7C3AED"].flatMap((colour, i) => [[`cScale${i}`, colour], [`cScaleLabel${i}`, "#FFFFFF"]])),
};

const css = `
  @page { size: A4; margin: 16mm 15mm; }
  * { box-sizing: border-box; }
  body { font: 10.5pt/1.45 "Segoe UI", system-ui, -apple-system, sans-serif; color: #121212; margin: 0; }
  h1 { font-size: 20pt; margin: 0 0 6pt; line-height: 1.15; }
  h2 { font-size: 13.5pt; margin: 16pt 0 5pt; border-bottom: 1px solid #ddd; padding-bottom: 3pt; }
  h3 { font-size: 11.5pt; margin: 12pt 0 4pt; }
  p, ul, ol { margin: 0 0 7pt; }
  li { margin: 1.5pt 0; }
  table { border-collapse: collapse; width: 100%; margin: 4pt 0 9pt; font-size: 9.5pt; page-break-inside: auto; }
  tr { page-break-inside: avoid; }
  th, td { border: 1px solid #d6d6d6; padding: 3.5pt 5pt; text-align: left; vertical-align: top; overflow-wrap: break-word; }
  td code, td a, th code { overflow-wrap: anywhere; }
  th { background: #f3efe9; }
  code { font: 9pt Consolas, monospace; background: #f3f3f3; padding: 0 2pt; border-radius: 2pt; overflow-wrap: anywhere; }
  pre, pre code { white-space: pre-wrap; overflow-wrap: anywhere; }
  /* Nothing may be wider than the page: Chrome would print every page of the book smaller to make it fit. */
  p, li, a { overflow-wrap: break-word; }
  blockquote { margin: 6pt 0; padding: 5pt 9pt; border-left: 3pt solid #ecc394; background: #fbf6ef; }
  blockquote p { margin: 0; }
  a { color: #1D4ED8; text-decoration: underline; }
  .mermaid { text-align: center; margin: 8pt 0 10pt; page-break-inside: avoid; }
  .mermaid svg { max-width: 100%; height: auto; }
  .chart-title { font-weight: 600; font-size: 12pt; color: #1E293B; margin: 0 0 5pt; text-align: center; }
  .own-page { margin: 0; }
  .lead { text-align: left; margin: 0 0 8pt; }
  .mermaid > .lead:last-child { margin: 8pt 0 0; }
  .key { font-size: 9.5pt; color: #334155; }
  .key .item { display: inline-block; margin: 0 10pt 3pt 0; }
  .key .sw { display: inline-block; width: 10pt; height: 10pt; border-radius: 2pt; vertical-align: -1pt; margin-right: 3pt; }
  h1, h2, h3 { break-after: avoid; page-break-after: avoid; }
  .part { page-break-before: always; }
  .cover { height: 250mm; display: flex; flex-direction: column; justify-content: center; }
  .cover h1 { font-size: 34pt; }
  .toc { page-break-before: always; }
  .toc ol { columns: 2; column-gap: 12mm; padding-left: 16pt; }
  .one-page body, .one-page { font-size: 9.6pt; }
  .one-page h1 { font-size: 19pt; }
  .one-page h2 { font-size: 11.5pt; margin-top: 9pt; }
  .one-page table { font-size: 8.8pt; margin-bottom: 5pt; }
  .one-page th, .one-page td { padding: 2.5pt 4pt; }
  .mark { display: block; height: 0; margin: 0; }
  .marks { position: absolute; top: 0; left: 0; width: 1px; height: 1px; overflow: hidden; opacity: 0; }
  @media screen { body { width: 180mm; } }
`;

function page(book, parts, keys) {
  const data = JSON.stringify(parts).replace(/</g, "\\u003c");
  const cover = book.onePage || book.short
    ? ""
    : `<section class="cover"><h1>${book.title}</h1>
</section>
       <section class="toc"><h2>Contents</h2><ol id="toc"></ol>${keys.size ? "<h2>Colours</h2>" + keyHtml(keys) : ""}</section>`;
  return `<!doctype html><html lang="en" class="${book.onePage ? "one-page" : ""}"><head><meta charset="utf-8">
<title>${book.title}</title><style>${css}</style>
<script src="${MARKED}"></script><script src="${MERMAID}"></script></head>
<body>${cover}<main id="book"></main>
<script>
const parts = ${data};
const ONE_PAGE = ${Boolean(book.onePage)};
const SHORT = ${Boolean(book.short)};
const FIX = ${JSON.stringify(book.fix || {})};
const book = document.getElementById("book");
const toc = document.getElementById("toc");
const renderer = new marked.Renderer();
renderer.code = ({ text, lang }) => lang === "mermaid"
  ? '<pre class="mermaid">' + text.replace(/&/g, "&amp;").replace(/</g, "&lt;") + "</pre>"
  : "<pre><code>" + text.replace(/&/g, "&amp;").replace(/</g, "&lt;") + "</code></pre>";
renderer.link = function ({ href, tokens }) {
  const inner = this.parser.parseInline(tokens);
  return /^(https?:|mailto:|#)/.test(href) ? '<a href="' + href + '">' + inner + "</a>" : inner;
};
for (const [i, part] of parts.entries()) {
  const section = document.createElement("section");
  section.className = "part";
  section.id = "part-" + i;
  section.innerHTML = marked.parse(part.text, { renderer });
  book.appendChild(section);
  // One part: its sections are the contents. Several: each part's title.
  const headings = parts.length === 1 ? section.querySelectorAll("h2") : section.querySelectorAll("h1");
  for (const heading of toc ? headings : []) {
    const li = document.createElement("li");
    li.textContent = heading.textContent;
    toc.appendChild(li);
  }
}
// Words joined by / or _ in a table may break after those marks, so a table is never wider than the page. Links and code
// are left as they are, so they copy cleanly; they may break anywhere instead.
const ZWSP = String.fromCharCode(8203);
for (const cell of book.querySelectorAll("td, th")) {
  // A short code such as a task ID (WEB-29) never breaks.
  if (cell.textContent.trim().length <= 10 && !/ /.test(cell.textContent.trim())) cell.style.whiteSpace = "nowrap";
  const walker = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) if (!node.parentElement.closest("a, code")) node.data = node.data.split("/").join("/" + ZWSP).split("_").join("_" + ZWSP);
}
// In a one-part book the first heading repeats the cover's title, and section rules (---) only matter on screen.
// A PDF says once, under its first title, that nothing is finished; one without a cover gives its colour key there too.
const NOTE = ${JSON.stringify("<p><strong>Nothing is finished yet.</strong> Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.</p>")};
book.querySelector("h1")?.insertAdjacentHTML("afterend", toc ? NOTE : NOTE + ${JSON.stringify(keyHtml(keys))});
if (parts.length === 1 && toc) {
  book.querySelector("h1")?.remove();
  book.querySelectorAll("hr").forEach(rule => rule.remove());
}
mermaid.initialize({
  startOnLoad: false, theme: "base", securityLevel: "strict",
  flowchart: { htmlLabels: true, useMaxWidth: false },
  sequence: { wrap: true, width: 105, actorMargin: 18, messageMargin: 24, boxMargin: 6, mirrorActors: false, useMaxWidth: false },
  mindmap: { useMaxWidth: false }, gantt: { useWidth: 1900, useMaxWidth: false }, timeline: { useMaxWidth: false },
  themeVariables: ${JSON.stringify(THEME)},
});
// A mind map is drawn as a tree growing down the page, its branches in colour: Mermaid's own mind map layout lets long labels
// run over each other.
const toFlow = text => {
  const NL = String.fromCharCode(10);
  const lines = text.split(NL).filter(l => l.trim() && !l.trim().startsWith("%%") && !l.trim().startsWith("::icon") && !l.trim().startsWith(":::"));
  if (!lines.length || lines[0].trim() !== "mindmap") return text;
  const SHAPES = [["((", "))"], ["{{", "}}"], ["))", "(("], ["[", "]"], ["(", ")"], [")", "("]];
  const label = raw => {
    let t = raw.trim();
    for (const [open, close] of SHAPES) {
      const at = t.indexOf(open);
      if (at >= 0 && t.endsWith(close) && !t.slice(0, at).includes(" ") && t.length >= at + open.length + close.length) {
        t = t.slice(at + open.length, t.length - close.length);
        break;
      }
    }
    return t.split('"').join("#quot;");
  };
  const COL = [["#2563EB", "#DBEAFE"], ["#0D9488", "#CCFBF1"], ["#D97706", "#FEF3C7"], ["#9333EA", "#F3E8FF"], ["#16A34A", "#DCFCE7"],
    ["#DB2777", "#FCE7F3"], ["#EA580C", "#FFEDD5"], ["#4F46E5", "#E0E7FF"], ["#0891B2", "#CFFAFE"], ["#DC2626", "#FEE2E2"]];
  const out = ["flowchart LR"];
  const links = [];
  const stack = [];
  let n = 0;
  let branch = -1;
  const deep = lines.slice(1).some(l => l.length - l.trimStart().length > (lines[2] || "").length - (lines[2] || "").trimStart().length);
  for (const line of lines.slice(1)) {
    const depth = line.length - line.trimStart().length;
    while (stack.length && stack[stack.length - 1].depth >= depth) stack.pop();
    const id = "m" + n++;
    const level = stack.length;
    if (level === 1) branch++;
    const col = COL[Math.max(branch, 0) % COL.length];
    const words = label(line);
    if (level === 0) {
      out.push("    " + id + '(("' + words + '"))', "    style " + id + " fill:#1E3A8A,stroke:#172554,color:#FFFFFF");
    } else {
      out.push("    " + stack[stack.length - 1].id + " --- " + id + '["' + words + '"]');
      out.push("    style " + id + (level === 1 && deep
        ? " fill:" + col[0] + ",stroke:" + col[0] + ",color:#FFFFFF"
        : " fill:" + col[1] + ",stroke:" + col[0] + ",color:#0F172A"));
      links.push("    linkStyle " + links.length + " stroke:" + col[0] + ",stroke-width:2px");
    }
    stack.push({ id, depth });
  }
  return out.concat(links).join(NL);
};
// Every diagram is drawn as large as the page allows, so its words stay readable: a flowchart is drawn both across and down,
// and the one that prints larger is kept; small diagrams are scaled up, to at most GROW times their size. A diagram that would
// have to shrink on an A4 page gets a page of its own: A4 turned sideways, or, when even that is too small, a page cut to the
// diagram's full size. These are PDFs to read on a screen, so a page can be any size.
const MM = 96 / 25.4;
const PAGE = { width: 680, height: ONE_PAGE ? 320 : SHORT ? 800 : 870 }; // CSS pixels: the A4 text area, less room for a heading
const LAND = { width: Math.round(267 * MM), height: Math.round(178 * MM) - 40 };
const GROW = 1.35;
const flip = text => text.trimStart().replace(/^((?:flowchart|graph) +)(LR|RL|TB|TD|BT)(?![A-Z])/, (all, head, dir) =>
  head + (dir === "LR" || dir === "RL" ? "TB" : "LR"));
const STRUCTURE = "pre, .mermaid, pre.mermaid, .chart-title"; // what short text gathered onto a diagram's page never takes
const pages = document.createElement("style");
document.head.appendChild(pages);
// No page is left holding only a line or two. Once every diagram has its place, the pages are counted by Chrome itself: a run
// of pages is laid out for a moment in columns as tall as a page, which Chrome breaks by the same rules it breaks pages by. A
// short part then shares a page with the part before or after it when it fits there, and a run of pages whose last page would
// hold only a little is printed on pages a little taller, so that last bit moves up. These PDFs are read on a screen, so a
// page can be any size.
const PH = Math.round(265 * MM); // the A4 text height
const ROOM = PH - 64; // counted a little short: the printer and the columns differ by a line or so
const lab = document.createElement("div");
lab.style.cssText = "position: absolute; left: 0; top: 0; width: 180mm; column-width: 180mm; column-gap: 0; column-fill: auto;";
const count = (els, height) => {
  if (!els.length) return { pages: 0, fill: 0, least: 0 };
  document.body.appendChild(lab);
  lab.style.height = height + "px";
  const spots = els.map(el => {
    const spot = document.createComment("");
    el.before(spot);
    return spot;
  });
  lab.append(...els);
  const box = lab.getBoundingClientRect();
  const fills = [];
  for (const el of lab.querySelectorAll("*:not(svg *)")) {
    for (const r of el.getClientRects()) {
      if (!r.height) continue;
      const column = Math.max(0, Math.floor((r.left - box.left + 1) / box.width));
      fills[column] = Math.max(fills[column] || 0, r.bottom - box.top);
    }
  }
  // The printer repeats a table's header row on each page the table runs onto; the columns do not, so that is added here.
  let heads = 0;
  for (const table of lab.querySelectorAll("table")) {
    const parts = table.getClientRects().length;
    if (parts > 1 && table.tHead) heads += (parts - 1) * table.tHead.getBoundingClientRect().height;
  }
  spots.forEach((spot, i) => spot.replaceWith(els[i]));
  lab.remove();
  const used = fills.map(f => f || 0);
  let last = used[used.length - 1] + heads;
  if (last > height) {
    used.push(last - height);
    last -= height;
  }
  used[used.length - 1] = last;
  return { pages: used.length, fill: last, least: used.length > 1 ? Math.min(...used.slice(0, -1)) : Infinity };
};
const own = el => el.classList.contains("own-page");
const OWN = {}; // the size of each page a diagram has to itself
function settle() {
  // A short table is kept on one page.
  for (const table of book.querySelectorAll("table")) if (table.offsetHeight < 0.45 * PH) table.style.breakInside = "avoid";
  const sections = [...book.children];
  const joined = new Set();
  // A short part that fits on the last page of the part before, or on the first page of the part after, goes there.
  for (const [i, section] of sections.entries()) {
    const els = [...section.children];
    if (i === 0 || joined.has(section) || !els.length || els.some(own)) continue;
    const alone = count(els, ROOM);
    if (alone.pages !== 1 || alone.fill > 0.45 * PH) continue;
    const prev = sections[i - 1];
    const prevEls = [...prev.children];
    const prevTail = prevEls.slice(prevEls.findLastIndex(own) + 1);
    if (prevTail.length && !joined.has(prev) && count(prevTail.concat(els), ROOM).pages === count(prevTail, ROOM).pages) {
      section.style.breakBefore = "auto";
      joined.add(section);
      continue;
    }
    const next = sections[i + 1];
    if (!next) continue;
    const nextEls = [...next.children];
    const cut = nextEls.findIndex(own);
    const nextHead = cut < 0 ? nextEls : nextEls.slice(0, cut);
    if (nextHead.length && count(els.concat(nextHead), ROOM).pages === count(nextHead, ROOM).pages) {
      next.style.breakBefore = "auto";
      joined.add(next);
    }
  }
  // Runs of pages: each starts with a part (one that did not join the part before) or after a diagram on its own page.
  const runs = [];
  let run = null;
  for (const section of sections) {
    if (!joined.has(section) || !run) runs.push(run = []);
    for (const el of section.children) {
      if (own(el)) {
        run.next = el;
        runs.push(run = []);
        run.prev = el;
      } else run.push(el);
    }
  }
  // A page or less of text beside a diagram on a page of its own goes on the diagram's page, which grows to hold it.
  for (const els of runs) {
    if (!els.length || count(els, ROOM).pages !== 1 || count(els, ROOM).fill > 0.45 * PH) continue;
    const box = [els.prev, els.next].find(b => b && b.closest("section") === els[0].closest("section") && b.closest("section") === els[els.length - 1].closest("section"));
    if (!box) continue;
    const high = els[els.length - 1].getBoundingClientRect().bottom - els[0].getBoundingClientRect().top;
    const [w, h] = OWN[box.style.page].split(" ").map(v => v.endsWith("mm") ? parseFloat(v) * MM : parseFloat(v));
    OWN[box.style.page] = Math.ceil(w) + "px " + Math.ceil(h + high + 24) + "px";
    pages.textContent += "@page " + box.style.page + " { size: " + OWN[box.style.page] + "; margin: 16mm 15mm; } ";
    const holder = document.createElement("div");
    holder.className = "lead";
    holder.append(...els);
    if (box === els.prev) box.append(holder);
    else box.prepend(holder);
    els.length = 0;
  }
  let fitted = 0;
  const marks = document.createElement("div");
  marks.className = "marks";
  document.body.appendChild(marks);
  for (const [k, els] of runs.filter(r => r.length).entries()) {
    const now = count(els, ROOM);
    // A page is too empty when its text stops before 45% of the page: the last page, or one before a diagram too big to follow.
    const empty = c => c.pages > 1 && Math.min(c.fill, c.least) < 0.45 * PH;
    let extra = 0;
    if (empty(now) || empty(count(els, PH))) {
      for (let add = 8; add <= PH; add += 8) {
        const then = count(els, ROOM + add);
        // The pages before the last must come out full enough here, measured on the taller page; a short last page is put
        // right after printing.
        if (then.pages < now.pages && (then.pages === 1 || then.least >= 0.45 * (ROOM + add))) { extra = add; break; }
      }
    }
    // The build reads from the printed PDF where each run starts and ends (two marks, and hidden links to them so that Chrome
    // records where they land). A run whose last page still came out nearly empty is printed again with taller pages.
    extra += FIX[k] || 0;
    // Taller pages can leave a page before the last emptier than before (a small diagram whose neighbours are both big):
    // the pages grow on until that page is full enough too.
    const after = extra && count(els, ROOM + extra);
    if (after && after.pages > 1 && after.least < 0.45 * (ROOM + extra)) {
      for (let add = extra + 8; add <= extra + PH; add += 8) {
        const then = count(els, ROOM + add);
        if (then.pages === 1 || then.least >= 0.45 * (ROOM + add)) { extra = add; break; }
      }
    }
    const start = document.createElement("i");
    const end = document.createElement("i");
    start.className = end.className = "mark";
    start.id = "cw-run-" + k + "-start";
    end.id = "cw-run-" + k + "-end";
    els[0].before(start);
    els[els.length - 1].after(end);
    marks.insertAdjacentHTML("beforeend", '<a href="#' + start.id + '">.</a><a href="#' + end.id + '">.</a>');
    const name = extra ? "fit" + fitted++ : null;
    if (name) pages.textContent += "@page " + name + " { size: 210mm " + Math.ceil(PH + extra + 32 * MM) + "px; margin: 16mm 15mm; } ";
    for (const el of [start, ...els, end]) if (name) el.style.page = name;
    if (!name && els[0].style.page) start.style.page = end.style.page = els[0].style.page;
  }
}
(async () => {
  let n = 0;
  let named = 0;
  for (const pre of document.querySelectorAll("pre.mermaid")) {
    const text = toFlow(pre.textContent);
    const tries = [text];
    if (flip(text) !== text.trimStart()) tries.push(flip(text));
    const drawn = [];
    for (const t of tries) {
      const { svg } = await mermaid.render("d" + n++, t);
      const [, , w, h] = (svg.match(/viewBox="([^"]+)"/)?.[1] ?? "0 0 1 1").split(" ").map(Number);
      drawn.push({ svg, w, h });
    }
    const fit = (d, area) => Math.min(GROW, area.width / d.w, area.height / d.h);
    const best = area => drawn.reduce((a, b) => (fit(b, area) > fit(a, area) + 0.05 ? b : a));
    let pick = best(PAGE);
    let scale = fit(pick, PAGE);
    let size = null;
    let own = scale < 0.92 && !ONE_PAGE;
    // A diagram too big for A4 gets a page of its own: A4 turned sideways if that is enough, or a page cut to its size.
    const ownPick = () => {
      const land = best(LAND);
      if (fit(land, LAND) >= 0.92) return [land, fit(land, LAND)];
      const over = d => Math.max(d.w / LAND.width, d.h / LAND.height);
      return [drawn.reduce((a, b) => (over(b) < over(a) ? b : a)), 1];
    };
    if (own) [pick, scale] = ownPick();
    const cap = pre.previousElementSibling?.classList.contains("chart-title") ? pre.previousElementSibling : null;
    const box = document.createElement("div");
    box.className = "mermaid";
    box.innerHTML = pick.svg;
    let el = box.querySelector("svg");
    el.removeAttribute("style");
    pre.replaceWith(box);
    if (cap) box.prepend(cap);
    // The heading and short text just before a diagram print with it, so a title is never left at the foot of a page or
    // on a page of its own.
    const lead = document.createElement("div");
    lead.className = "lead";
    let chars = 0;
    let prev = box.previousElementSibling;
    // A diagram on a page of its own takes all the short text back to the start of its part, headings too, when there is little
    // of it: otherwise that text would print alone on the page before.
    const earlier = [];
    for (let p = prev; p && !p.matches(STRUCTURE); p = p.previousElementSibling) earlier.unshift(p);
    const textOf = list => list.reduce((sum, p) => sum + p.textContent.length, 0);
    if (own && !ONE_PAGE && !(earlier[0] ?? box).previousElementSibling && textOf(earlier) < 900) {
      lead.append(...earlier);
      prev = null;
      // A short part just before, with no diagram or table of its own, joins this page too, so it is not a page by itself.
      const part = box.closest("section").previousElementSibling;
      const its = part ? [...part.children] : [];
      if (part && part.id !== "part-0" && its.length && !its.some(e => e.matches("table, " + STRUCTURE)) && textOf(its) + textOf(earlier) < 900) {
        lead.prepend(...its);
        lead.id = part.id;
        part.remove();
      }
    }
    while (!ONE_PAGE && prev && !prev.classList.contains("mermaid") && !prev.matches("table, ul, ol, pre, blockquote, section") && chars + prev.textContent.length < 700) {
      chars += prev.textContent.length;
      const before = prev.previousElementSibling;
      lead.prepend(prev);
      prev = prev.matches("h1, h2, h3") ? null : before;
    }
    if (lead.children.length) box.prepend(lead);
    if (!own && !ONE_PAGE) {
      // A short closing line after it stays with it too when that fits, so it does not start a page by itself.
      const tail = document.createElement("div");
      tail.className = "lead";
      const next = box.nextElementSibling;
      if (next && next.matches("p") && next.textContent.length < 300) {
        tail.appendChild(next);
        box.appendChild(tail);
      }
      // On an A4 page the diagram makes room for its lead-in, shrinking a little if it must, or else takes a page of its own.
      let avail = PAGE.height + 40 - (lead.children.length ? lead.offsetHeight + 12 : 0) - (cap ? cap.offsetHeight + 10 : 0);
      if (tail.children.length) {
        if (Math.min(scale, (avail - tail.offsetHeight - 12) / pick.h) >= 0.85) avail -= tail.offsetHeight + 12;
        else box.after(tail.firstElementChild), tail.remove();
      }
      if (pick.h * scale > avail) {
        const smaller = Math.min(scale, avail / pick.h);
        if (smaller >= 0.85) scale = smaller;
        else {
          own = true;
          const [next, nextScale] = ownPick();
          if (next !== pick) {
            const holder = document.createElement("div");
            holder.innerHTML = next.svg;
            const fresh = holder.querySelector("svg");
            fresh.removeAttribute("style");
            el.replaceWith(fresh);
            el = fresh;
          }
          pick = next;
          scale = nextScale;
        }
      }
    }
    if (own) {
      // Short text right after it, up to the next heading, goes on that page too, so it never sits alone on the next one.
      const tail = document.createElement("div");
      tail.className = "lead";
      chars = 0;
      let next = box.nextElementSibling;
      // When all that is left of the part is a little text, headings included, it all goes on this page.
      const rest = [];
      for (let p = next; p && !p.matches(STRUCTURE); p = p.nextElementSibling) rest.push(p);
      if (rest.length && !rest[rest.length - 1].nextElementSibling && rest.reduce((sum, p) => sum + p.textContent.length, 0) < 700) {
        tail.append(...rest);
        next = null;
      }
      while (next && !next.matches("h1, h2, h3, table, ul, ol, pre, blockquote, .mermaid, .chart-title, pre.mermaid") && chars + next.textContent.length < 500) {
        chars += next.textContent.length;
        const after = next.nextElementSibling;
        tail.appendChild(next);
        next = after;
      }
      if (tail.children.length) box.appendChild(tail);
      // Its text is measured at the width it prints at, so the page is cut tall enough for it.
      box.style.width = LAND.width + "px";
      const extra = (lead.children.length ? lead.offsetHeight + 12 : 0) + (tail.children.length ? tail.offsetHeight + 12 : 0) + (cap ? cap.offsetHeight + 10 : 0) + 48;
      const room = Math.round(178 * MM) - extra;
      let size = "297mm 210mm";
      if (pick.w * scale > LAND.width || pick.h * scale > room) {
        const smaller = Math.min(scale, room / pick.h, LAND.width / pick.w);
        if (smaller >= 0.92) scale = smaller;
        else {
          scale = Math.max(scale, 1);
          const tall = pick.h > pick.w;
          size = Math.max(tall ? 794 : 1123, Math.ceil(pick.w * scale + 30 * MM + 24)) + "px " + Math.max(tall ? 1123 : 794, Math.ceil(pick.h * scale + extra + 32 * MM + 30)) + "px";
        }
      }
      box.style.width = "";
      const name = "cw" + named++;
      OWN[name] = size;
      pages.textContent += "@page " + name + " { size: " + size + "; margin: 16mm 15mm; } ";
      box.style.page = name;
      box.classList.add("own-page");
    }
    el.setAttribute("width", Math.round(pick.w * scale));
    el.setAttribute("height", Math.round(pick.h * scale));
  }
  if (!ONE_PAGE) settle();
})()
  .then(() => { document.body.dataset.ready = "yes"; })
  .catch(error => { document.body.dataset.ready = "error"; document.title = "MERMAID ERROR: " + error.message; console.error(error); });
</script></body></html>`;
}

// A book with allInOne is also written as one Markdown page holding all its parts, to read on GitHub in one go. Each part's
// headings move down one level, and its links are rewritten so they still point at the same files.
const NOT_FINISHED = "**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.";
const slug = text => text.toLowerCase().replace(/[^\p{L}\p{N} -]/gu, "").trim().replace(/ /g, "-");
const unix = path => path.split("\\").join("/");
function allInOne(book) {
  const target = join(root, book.allInOne);
  const here = dirname(target);
  // GitHub numbers repeated heading anchors (-1, -2...) in page order, so the contents links count every heading the same way.
  const seen = new Map();
  const anchorOf = text => {
    const base = slug(text);
    const n = seen.get(base) ?? 0;
    seen.set(base, n + 1);
    return n ? `${base}-${n}` : base;
  };
  const title = `${book.title}, all in one`;
  anchorOf(title);
  anchorOf("Contents");
  const contents = [];
  const pages = [];
  for (const part of book.parts) {
    const from = dirname(join(root, part));
    let fenced = false;
    let first = true;
    const lines = readFileSync(join(root, part), "utf8").split(/\r?\n/).map(line => {
      if (line.startsWith("```")) fenced = !fenced;
      if (fenced || line.startsWith("```")) return line;
      if (/^#{1,5} /.test(line)) {
        line = "#" + line;
        const text = line.replace(/^#+ /, "");
        const anchor = anchorOf(text);
        if (first) contents.push(`- [${text}](#${anchor})`);
        first = false;
      }
      return line.replace(/\]\(([^)#\s]+)(#[^)]*)?\)/g, (all, href, anchor = "") =>
        /^(https?:|mailto:)/.test(href) ? all : `](${unix(relative(here, resolve(from, href))) || "."}${anchor})`);
    });
    pages.push(lines.join("\n").trim());
  }
  const pdf = unix(relative(here, join(root, book.dir, book.file)));
  const head = [
    `# ${title}`,
    "",
    NOT_FINISHED,
    "",
    `Every page in one, made by \`tools/docs-pdf.mjs\` from the pages themselves: change a page, never this file. The same as a PDF: [${book.file}](${pdf}).`,
    "",
    "## Contents",
    "",
    ...contents,
  ].join("\n");
  writeFileSync(target, head + "\n\n---\n\n" + pages.join("\n\n---\n\n") + "\n");
  console.log(`md   ${book.allInOne}`);
}

// PDFs are sent around and saved anywhere, so they never link to another file: a link to another page says in words which
// PDF holds it, by its title and file name, or "in this PDF". A folder's README points to the folder's all-of-them PDF.
// Web addresses stay as they are.
const PDF_OF = new Map();
for (const b of BOOKS) if (b.parts.length === 1 && !PDF_OF.has(b.parts[0])) PDF_OF.set(b.parts[0], b);
for (const b of BOOKS) if (b.allInOne) {
  const folder = unix(dirname(b.allInOne));
  for (const page of [`${folder}/README.md`, b.allInOne]) if (!PDF_OF.has(page)) PDF_OF.set(page, b);
}
// Links in a PDF work wherever the PDF goes: a page in the same PDF is a jump inside it, and any other page is a link to it on
// GitHub. A page with its own PDF is linked as that PDF, and the PDF is also named, so it can be found without the link.
const GITHUB = (() => {
  try {
    const url = execFileSync("git", ["config", "--get", "remote.origin.url"], { cwd: root, encoding: "utf8" }).trim();
    const m = url.match(/github\.com[:/](.+?)(\.git)?$/);
    return m ? `https://github.com/${m[1]}` : null;
  } catch {
    return null;
  }
})();
const onGitHub = path => {
  if (!GITHUB || !existsSync(join(root, path))) return null;
  return `${GITHUB}/${statSync(join(root, path)).isDirectory() ? "tree" : "blob"}/main/${encodeURI(path)}`;
};
function linkify(book, index, text) {
  const base = dirname(book.parts[index]);
  let fenced = false;
  return text.split(/\r?\n/).map(line => {
    if (line.startsWith("```")) fenced = !fenced;
    if (fenced || line.startsWith("```")) return line;
    return line.replace(/\[([^\]]*)\]\(([^)\s]+)\)/g, (all, words, href) => {
      if (/^(https?:|mailto:)/.test(href)) return all;
      const [path, hash] = href.split("#");
      if (!path) return words;
      const target = unix(join(base, path));
      if (target === book.parts[index]) return words;
      const at = book.parts.indexOf(target);
      if (at >= 0) return `[${words}](#part-${at})`;
      const other = PDF_OF.get(target);
      if (other) {
        const url = onGitHub(`${other.dir}/${other.file}`);
        const name = `(PDF: *${other.title}*, ${other.file})`;
        return url ? `[${words}](${url}) ${name}` : `${words} ${name}`;
      }
      const url = onGitHub(target);
      return url ? `[${words}](${url}${hash ? "#" + hash : ""})` : words;
    });
  }).join("\n");
}

// A PDF says things once. "Nothing is finished" is on its cover (or under its title), colour keys are gathered into one key at
// the start, the bold line under a page's title goes, and a heading over a diagram becomes the diagram's own title (or goes,
// when the diagram has a title already), so it always prints on the same page as its diagram.
const COLOURS = { Blue: "#2563EB", Amber: "#D97706", Green: "#16A34A", Red: "#DC2626", Teal: "#0D9488", Purple: "#7C3AED",
  Grey: "#64748B", Gray: "#64748B", Orange: "#EA580C", Yellow: "#CA8A04", Pink: "#DB2777" };
function tidy(text, keys) {
  const lines = text.split(/\r?\n/);
  const out = [];
  let fenced = false;
  let afterTitle = false;
  for (let i = 0; i < lines.length; i++) {
    let line = lines[i];
    if (line.startsWith("```")) fenced = !fenced;
    if (fenced || line.startsWith("```")) {
      out.push(line);
      continue;
    }
    line = line.replace(NOT_FINISHED, "").replace("**Nothing is finished yet.** ", "").trimEnd();
    if (/^# /.test(line)) {
      afterTitle = true;
      out.push(line);
      continue;
    }
    if (afterTitle && line.trim()) {
      afterTitle = false;
      if (/^\*\*[^*]+\*\*\.?$/.test(line.trim())) continue;
    }
    const sentences = line.trim().split(/(?<=\.)\s+/).filter(Boolean);
    const pairs = sentences.map(s => s.match(/^([A-Z][a-z]+):\s*(.+?)\.?$/)).filter(m => m && COLOURS[m[1]]);
    if (sentences.length && pairs.length === sentences.length) {
      for (const [, colour, meaning] of pairs) {
        if (!keys.has(colour)) keys.set(colour, new Set());
        keys.get(colour).add(meaning.replace(/`/g, ""));
      }
      continue;
    }
    const heading = line.match(/^#{2,3} (.+)$/);
    if (heading) {
      let j = i + 1;
      while (j < lines.length && !lines[j].trim()) j++;
      if (lines[j]?.startsWith("```mermaid")) {
        let k = j + 1;
        let titled = false;
        for (; k < lines.length && !lines[k].startsWith("```"); k++) if (/^\s*title[ :]/.test(lines[k])) titled = true;
        // A mind map whose centre already says the heading has its title.
        const body = lines.slice(j + 1, k).filter(l => l.trim() && !l.trim().startsWith("%%"));
        if (body[0]?.trim() === "mindmap" && body[1]?.toLowerCase().includes(heading[1].toLowerCase())) titled = true;
        if (!titled) out.push(`<div class="chart-title">${heading[1].replace(/</g, "&lt;")}</div>`);
        continue;
      }
    }
    out.push(line);
  }
  return out.join("\n");
}
const keyHtml = keys => keys.size
  ? `<p class="key">${[...keys].map(([colour, meanings]) =>
    `<span class="item"><span class="sw" style="background:${COLOURS[colour]}"></span><b>${colour}</b>: ${[...meanings].join("; ")}</span>`).join(" ")}</p>`
  : "";

const htmlOnly = process.argv.includes("--html");
const work = join(tmpdir(), "callerwhale-docs-pdf");
mkdirSync(work, { recursive: true });

for (const book of BOOKS) {
  const keys = new Map();
  const parts = book.parts.map((path, i) => ({ path, text: tidy(linkify(book, i, readFileSync(join(root, path), "utf8")), keys) }));
  const html = join(work, book.file.replace(/\.pdf$/, ".html"));
  if (book.allInOne) allInOne(book);
  writeFileSync(html, page(book, parts, keys));
  if (htmlOnly) {
    console.log(`html ${html}`);
    continue;
  }
  const dir = join(root, book.dir);
  mkdirSync(dir, { recursive: true });
  const pdf = join(dir, book.file);
  const args = [
    "--headless=new",
    "--disable-gpu",
    "--no-pdf-header-footer",
    "--virtual-time-budget=30000",
    "--run-all-compositor-stages-before-draw",
    `--print-to-pdf=${pdf}`,
    pathToFileURL(html).href,
  ];
  // A run of pages whose last page still came out nearly empty is printed again with taller pages, at most five times more,
  // adding more each time: a table kept on one page may need a lot more room before it moves up.
  book.fix = {};
  for (let pass = 1; ; pass++) {
    writeFileSync(html, page(book, parts, keys));
    print(args, pdf);
    const more = emptyEnds(pdf);
    if (!Object.keys(more).length || pass === 6) break;
    for (const [k, add] of Object.entries(more)) book.fix[k] = (book.fix[k] || 0) + add * pass;
  }
  console.log(`pdf  ${relative(root, pdf)}`);
}

// Headless Chrome now and then hangs on a page that prints fine the next time, so a timed-out print is tried twice more.
function print(args, pdf) {
  for (let attempt = 1; ; attempt++) {
    try {
      execFileSync(browser(), args, { stdio: "ignore", timeout: 180_000 });
      return;
    } catch (error) {
      if (attempt >= 3) throw error;
      console.log(`retry ${relative(root, pdf)} (${error.code ?? error.message})`);
    }
  }
}

// Where each run of pages starts and ends in the printed PDF, from the destinations Chrome writes for its marks: a run whose
// last page holds less than 45% of a page gets that much more height, spread over its other pages, in CSS pixels.
function emptyEnds(pdf) {
  const text = readFileSync(pdf).toString("latin1");
  const starts = new Map([...text.matchAll(/(?:^|\n)(\d+) 0 obj/g)].map(m => [m[1], m.index + m[0].length]));
  const object = id => (starts.has(id) ? text.slice(starts.get(id), text.indexOf("endobj", starts.get(id))) : "");
  const order = [];
  const walk = id => {
    const body = object(id);
    const kids = body.match(/\/Kids \[([^\]]*)\]/);
    if (kids && /\/Type \/Pages/.test(body)) for (const [, kid] of kids[1].matchAll(/(\d+) 0 R/g)) walk(kid);
    else order.push({ id, height: Number(body.match(/\/MediaBox \[[^\]]*?([\d.]+)\]/)?.[1] ?? 842) });
  };
  const tree = text.match(/\/Type \/Catalog[\s\S]*?\/Pages (\d+) 0 R/)?.[1];
  if (!tree) return {};
  walk(tree);
  const at = new Map(order.map((p, i) => [p.id, i]));
  const dests = object(text.match(/\/Dests (\d+) 0 R/)?.[1] ?? "x");
  const marks = {};
  for (const [, k, side, pageId, y] of dests.matchAll(/\/cw-run-(\d+)-(start|end) \[(\d+) 0 R \/XYZ [\d.-]+ ([\d.-]+)/g)) {
    (marks[k] ??= {})[side] = { page: at.get(pageId), y: Number(y) };
  }
  const more = {};
  for (const [k, { start, end }] of Object.entries(marks)) {
    if (!start || !end || end.page <= start.page) continue;
    const top = order[end.page].height - (order[start.page].height - start.y);
    const fill = (top - end.y) * 96 / 72;
    const room = (order[end.page].height * 96 / 72) - 32 * 96 / 25.4;
    if (fill < 0.45 * room) more[k] = Math.ceil((fill + 60) / (end.page - start.page));
  }
  return more;
}
