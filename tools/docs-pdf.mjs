#!/usr/bin/env node
// Builds the product PDFs in docs/product/pdf/ from the Markdown docs, so the PDFs never drift from the pages.
//
//   node tools/docs-pdf.mjs            build every PDF in BOOKS
//   node tools/docs-pdf.mjs --html     write the HTML only (open it in a browser to check the diagrams)
//
// No npm packages: each book becomes one HTML page that draws the Markdown with marked and the diagrams with Mermaid (both
// pinned, from jsDelivr), and Chrome or Edge, headless, prints it. Set CHROME to the browser's path if it is not found.

import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { dirname, join, relative, resolve } from "node:path";
import { tmpdir } from "node:os";
import { fileURLToPath, pathToFileURL } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");

// dir: where the PDF goes. short: one page of the docs on its own, without a cover or contents.
const SIMPLE = "docs/product/simple/pdf";
const short = (file, title, part) => ({ dir: SIMPLE, file, title, short: true, parts: [`docs/product/simple/${part}`] });
const DETAILED = "docs/product/detailed/pdf";
const DETAILED_PAGES = [
  ["lists-and-importing", "Lists and importing"], ["skip-tracing", "Skip tracing"], ["dialer-and-sms", "Dialer and SMS"],
  ["crm", "CRM"], ["team-chat-and-inbox", "Team chat and inbox"], ["leads-map", "Leads map"], ["ai", "AI"],
  ["exports-backup-restore", "Exports, backup and restore"], ["accounts-security-billing", "Accounts, security and billing"],
  ["the-apps", "The apps"], ["roles", "A day with each role"], ["status", "Where each part stands"], ["glossary", "Words we use"],
];
const detailed = ([name, title]) => ({
  dir: DETAILED, file: `${name}.pdf`, title: `Caller Whale: ${title}`, short: true,
  parts: [`docs/product/detailed/${name}.md`],
});
const FLOW_SIMPLE = ["overview", "lead-journey", "a-list-comes-in", "checking-numbers", "a-call", "a-lead-calls-back", "a-text", "stopping-texts", "ready-to-text", "budgets", "passing-a-lead-on", "a-deal", "an-email", "team-chat", "signing-in", "keeping-leads-safe", "exporting", "getting-things-back", "a-data-request", "leads-from-outside", "ai-help", "the-map", "a-client-approves", "the-system"];
const FLOW_DETAILED = ["lead-journey", "list-import", "skip-tracing", "a-call", "incoming-call", "a-text", "a-text-thread", "stopping-texts-and-calls", "carrier-registration", "budgets", "a-handoff", "a-deal", "an-email", "team-chat", "sign-in", "exports", "getting-things-back", "a-data-request", "leads-from-outside", "ai-help", "merge-and-archive", "the-map", "client-approval", "system-map"];
const titleOf = path => readFileSync(join(root, path), "utf8").split(String.fromCharCode(10))[0].replace(/^# /, "").trim();
// A folder of pages: one PDF and one all-in-one page with all of them, and a short PDF of each.
const folderBooks = (base, names, title, all, first = []) => [
  { dir: `${base}/pdf`, file: `${all}.pdf`, title, allInOne: `${base}/all-in-one.md`, parts: [...first, ...names].map(n => `${base}/${n}.md`) },
  ...names.map(n => ({ dir: `${base}/pdf`, file: `${n.split("/").join("-")}.pdf`, short: true, title: titleOf(`${base}/${n}.md`), parts: [`${base}/${n}.md`] })),
];
const flowBooks = (folder, names, title, all) => folderBooks(`docs/flow-charts/${folder}`, names, title, all);
const TASK_AREAS = ["crm-backend", "calls-and-texts", "web-frontend", "data", "ai-and-connections", "security", "infrastructure",
  "mobile-and-desktop", "testing", "product-specs", "legal", "business", "docs"];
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
  "ai-connectors",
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
    file: "caller-whale-overview.pdf",
    title: "Caller Whale: overview",
    onePage: true,
    parts: ["docs/product/simple/one-page-overview.md"],
  },
  {
    dir: SIMPLE,
    file: "caller-whale-simply.pdf",
    allInOne: "docs/product/simple/all-in-one.md",
    title: "Caller Whale, simply",
    parts: [
      "docs/product/simple/what-is-caller-whale.md",
      "docs/product/simple/who-it-is-for.md",
      "docs/product/simple/how-it-works.md",
      "docs/product/simple/main-service.md",
      "docs/product/simple/other-features.md",
      "docs/product/simple/a-day.md",
    ],
  },
  {
    dir: SIMPLE,
    file: "caller-whale-explained-simply.pdf",
    title: "Caller Whale, explained simply",
    parts: ["docs/product/simple/explained-simply.md"],
  },
  short("what-is-caller-whale.pdf", "What is Caller Whale", "what-is-caller-whale.md"),
  short("who-it-is-for.pdf", "Who Caller Whale is for", "who-it-is-for.md"),
  short("how-it-works.pdf", "How Caller Whale works", "how-it-works.md"),
  short("calling-and-texting.pdf", "Caller Whale: calling and texting", "main-service.md"),
  short("everything-else.pdf", "Caller Whale: everything else", "other-features.md"),
  short("a-day.pdf", "A day with Caller Whale", "a-day.md"),
  {
    dir: DETAILED,
    file: "caller-whale-in-detail.pdf",
    allInOne: "docs/product/detailed/all-in-one.md",
    title: "Caller Whale in detail",
    parts: DETAILED_PAGES.map(([name]) => `docs/product/detailed/${name}.md`),
  },
  ...DETAILED_PAGES.map(detailed),
  ...flowBooks("simple", FLOW_SIMPLE, "Caller Whale: flow charts, simply", "caller-whale-flow-charts-simply"),
  ...flowBooks("detailed", FLOW_DETAILED, "Caller Whale: flow charts in detail", "caller-whale-flow-charts-in-detail"),
  ...folderBooks("docs/tasks/simple", ["overview", ...TASK_AREAS], "Caller Whale: tasks, simply", "caller-whale-tasks-simply"),
  ...folderBooks("docs/tasks/detailed", TASK_AREAS, "Caller Whale: tasks in detail", "caller-whale-tasks-in-detail", ["README"]),
  ...folderBooks("docs/plans/text/simple", ["overview", "people-teams-chats-clients", "messaging", "ai-connections", "provisioning", "web-rebuild"],
    "Caller Whale: plans, simply", "caller-whale-plans-simply"),
  ...folderBooks("docs/plans/text/detailed", PLANS_DETAILED, "Caller Whale: plans in detail", "caller-whale-plans-in-detail", ["README"]),
  ...folderBooks("docs/plans/project-management", PLANS_PM, "Caller Whale: the project plan", "caller-whale-project-plan"),
  {
    dir: "docs/product/pdf",
    file: "caller-whale-product-guide.pdf",
    allInOne: "docs/product/all-in-one.md",
    title: "Caller Whale: product guide",
    parts: [
      "docs/product/simple/what-is-caller-whale.md",
      "docs/product/simple/who-it-is-for.md",
      "docs/product/simple/how-it-works.md",
      "docs/product/simple/main-service.md",
      "docs/product/simple/other-features.md",
      "docs/product/simple/a-day.md",
      "docs/product/detailed/lists-and-importing.md",
      "docs/product/detailed/skip-tracing.md",
      "docs/product/detailed/dialer-and-sms.md",
      "docs/product/detailed/crm.md",
      "docs/product/detailed/team-chat-and-inbox.md",
      "docs/product/detailed/leads-map.md",
      "docs/product/detailed/ai.md",
      "docs/product/detailed/exports-backup-restore.md",
      "docs/product/detailed/accounts-security-billing.md",
      "docs/product/detailed/the-apps.md",
      "docs/product/detailed/roles.md",
      "docs/product/detailed/status.md",
      "docs/product/detailed/glossary.md",
      ...FLOW_DETAILED.map(n => `docs/flow-charts/detailed/${n}.md`),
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

// Colour for the diagrams. Nodes are coloured by meaning with classDef in the Markdown (see docs/product/pdf/README.md); these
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
  th, td { border: 1px solid #d6d6d6; padding: 3.5pt 5pt; text-align: left; vertical-align: top; }
  th { background: #f3efe9; }
  code { font: 9pt Consolas, monospace; background: #f3f3f3; padding: 0 2pt; border-radius: 2pt; }
  blockquote { margin: 6pt 0; padding: 5pt 9pt; border-left: 3pt solid #ecc394; background: #fbf6ef; }
  blockquote p { margin: 0; }
  a { color: #1D4ED8; text-decoration: underline; }
  .mermaid { text-align: center; margin: 8pt 0 10pt; page-break-inside: avoid; }
  .mermaid svg { max-width: 100%; height: auto; }
  h1, h2, h3 { break-after: avoid; page-break-after: avoid; }
  .part { page-break-before: always; }
  .cover { height: 250mm; display: flex; flex-direction: column; justify-content: center; }
  .cover h1 { font-size: 34pt; }
  .cover .line { font-size: 14pt; max-width: 135mm; margin-top: 10pt; }
  .cover .meta { margin-top: 30pt; color: #555; }
  .toc { page-break-before: always; }
  .toc ol { columns: 2; column-gap: 12mm; padding-left: 16pt; }
  .one-page body, .one-page { font-size: 9.6pt; }
  .one-page h1 { font-size: 19pt; }
  .one-page h2 { font-size: 11.5pt; margin-top: 9pt; }
  .one-page table { font-size: 8.8pt; margin-bottom: 5pt; }
  .one-page th, .one-page td { padding: 2.5pt 4pt; }
`;

function page(book, parts) {
  const data = JSON.stringify(parts).replace(/</g, "\\u003c");
  const cover = book.onePage || book.short
    ? ""
    : `<section class="cover"><h1>${book.title}</h1>
       <div class="line">A place for real-estate and calling teams, with a dialer built in and the easiest workflow, so a team gets the most done.</div>
       <div class="meta">Nothing is finished yet: Caller Whale is still being built. Made from docs/product and docs/flow-charts; the Markdown is the source.</div></section>
       <section class="toc"><h2>Contents</h2><ol id="toc"></ol></section>`;
  return `<!doctype html><html lang="en" class="${book.onePage ? "one-page" : ""}"><head><meta charset="utf-8">
<title>${book.title}</title><style>${css}</style>
<script src="${MARKED}"></script><script src="${MERMAID}"></script></head>
<body>${cover}<main id="book"></main>
<script>
const parts = ${data};
const book = document.getElementById("book");
const toc = document.getElementById("toc");
const renderer = new marked.Renderer();
renderer.code = ({ text, lang }) => lang === "mermaid"
  ? '<pre class="mermaid">' + text.replace(/&/g, "&amp;").replace(/</g, "&lt;") + "</pre>"
  : "<pre><code>" + text.replace(/&/g, "&amp;").replace(/</g, "&lt;") + "</code></pre>";
renderer.link = function ({ href, tokens }) {
  const inner = this.parser.parseInline(tokens);
  return /^(https?:|mailto:)/.test(href) ? '<a href="' + href + '">' + inner + "</a>" : inner;
};
for (const [i, part] of parts.entries()) {
  const section = document.createElement("section");
  section.className = "part";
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
// In a one-part book the first heading repeats the cover's title, and section rules (---) only matter on screen.
if (parts.length === 1 && toc) {
  book.querySelector("h1")?.remove();
  book.querySelectorAll("hr").forEach(rule => rule.remove());
}
mermaid.initialize({
  startOnLoad: false, theme: "base", securityLevel: "strict",
  flowchart: { htmlLabels: true, useMaxWidth: false },
  sequence: { wrap: true, width: 105, actorMargin: 18, messageMargin: 24, boxMargin: 6, mirrorActors: false, useMaxWidth: false },
  mindmap: { useMaxWidth: false }, timeline: { useMaxWidth: false },
  themeVariables: ${JSON.stringify(THEME)},
});
// Every diagram is drawn as large as the page allows, so its words stay readable: a flowchart is drawn both across and down,
// and the one that prints larger is kept; small diagrams are scaled up, to at most GROW times their size.
const PAGE = { width: 680, height: ${book.onePage ? 320 : book.short ? 800 : 870} }; // CSS pixels: the A4 text area, less room for a heading
const GROW = 1.35;
const scaleOf = svg => {
  const [, , w, h] = (svg.match(/viewBox="([^"]+)"/)?.[1] ?? "0 0 1 1").split(" ").map(Number);
  return { w, h, scale: Math.min(GROW, PAGE.width / w, PAGE.height / h) };
};
const flip = text => text.trimStart().replace(/^((?:flowchart|graph) +)(LR|RL|TB|TD|BT)(?![A-Z])/, (all, head, dir) =>
  head + (dir === "LR" || dir === "RL" ? "TB" : "LR"));
(async () => {
  let n = 0;
  for (const pre of document.querySelectorAll("pre.mermaid")) {
    const text = pre.textContent;
    const tries = [text];
    if (flip(text) !== text.trimStart()) tries.push(flip(text));
    let best = null;
    for (const t of tries) {
      const { svg } = await mermaid.render("d" + n++, t);
      const size = scaleOf(svg);
      if (!best || size.scale > best.scale + 0.05) best = { svg, ...size };
    }
    const box = document.createElement("div");
    box.className = "mermaid";
    box.innerHTML = best.svg;
    const el = box.querySelector("svg");
    el.removeAttribute("style");
    el.setAttribute("width", Math.round(best.w * best.scale));
    el.setAttribute("height", Math.round(best.h * best.scale));
    pre.replaceWith(box);
  }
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
function linkify(book, index, text) {
  const base = dirname(book.parts[index]);
  const inBook = new Set(book.parts);
  let fenced = false;
  return text.split(/\r?\n/).map(line => {
    if (line.startsWith("```")) fenced = !fenced;
    if (fenced || line.startsWith("```")) return line;
    return line.replace(/\[([^\]]*)\]\(([^)\s]+)\)/g, (all, words, href) => {
      if (/^(https?:|mailto:)/.test(href)) return all;
      const path = href.split("#")[0];
      if (!path) return words;
      const target = unix(join(base, path));
      if (target === book.parts[index]) return words;
      if (inBook.has(target)) return `${words} (in this PDF)`;
      const other = PDF_OF.get(target);
      return other ? `${words} (PDF: *${other.title}*, ${other.file})` : words;
    });
  }).join("\n");
}

const htmlOnly = process.argv.includes("--html");
const work = join(tmpdir(), "callerwhale-docs-pdf");
mkdirSync(work, { recursive: true });

for (const book of BOOKS) {
  const parts = book.parts.map((path, i) => ({ path, text: linkify(book, i, readFileSync(join(root, path), "utf8")) }));
  const html = join(work, book.file.replace(/\.pdf$/, ".html"));
  if (book.allInOne) allInOne(book);
  writeFileSync(html, page(book, parts));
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
  // Headless Chrome now and then hangs on a page that prints fine the next time, so a timed-out print is tried twice more.
  for (let attempt = 1; ; attempt++) {
    try {
      execFileSync(browser(), args, { stdio: "ignore", timeout: 180_000 });
      break;
    } catch (error) {
      if (attempt >= 3) throw error;
      console.log(`retry ${relative(root, pdf)} (${error.code ?? error.message})`);
    }
  }
  console.log(`pdf  ${relative(root, pdf)}`);
}
