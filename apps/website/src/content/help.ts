// The help pages, searchable on /help. Short answers in plain words; the in-app assistant answers the rest.
export type HelpArticle = { slug: string; title: string; topic: string; roles: string[]; body: string[] };

export const helpArticles: HelpArticle[] = [
  { slug: "start", title: "Getting started as an owner", topic: "Setup", roles: ["owner"], body: [
    "Open the CRM from your dashboard. Invite your people from Dashboard → Invitations, then upload your first list under Source lists.",
    "Before you text people in the United States, register with the phone carriers in the CRM under Settings → Carrier registration, as an individual or as a company. Calls do not need it.",
  ] },
  { slug: "invite", title: "Inviting people and roles", topic: "People", roles: ["owner", "admin", "manager"], body: [
    "Invite by email from Dashboard → Invitations. Choose the role (caller, closer, researcher, team lead, admin or client) and the team.",
    "Team leads invite callers, closers and researchers into the teams they lead. Every seat is counted except clients.",
  ] },
  { slug: "import", title: "Importing a list", topic: "Leads", roles: ["owner", "admin", "manager", "researcher"], body: [
    "In the CRM open Source lists, choose Upload a list, pick a CSV or Excel file and say what each column is.",
    "Repeats of leads you already have are shown for you to merge or keep apart. Numbers on your block list come in marked do-not-call.",
  ] },
  { slug: "call", title: "Calling leads", topic: "Calls", roles: [], body: [
    "Set your status to Taking calls, in the menu under your picture. Then open a lead and press Call, or work through the list on Calls. While the phone is still being set up, the app says calling is not connected yet.",
    "Calls go out only in the hours your agency set. After the call choose what happened. Callbacks become tasks; a lead who asks not to be called is blocked at once.",
  ] },
  { slug: "text", title: "Texting leads and consent", topic: "Texts", roles: [], body: [
    "You can text a lead who texted you first, agreed on a form or a call, or whose list the agency confirmed consent for.",
    "STOP and similar replies block the number straight away. A reply that might be an opt-out waits for you to choose.",
  ] },
  { slug: "do-not-call", title: "The block list (do not call)", topic: "Leads", roles: [], body: [
    "Anyone can mark a number not to be called or texted. Lifting a block is not in the app yet.",
    "A number that came blocked with a lead from another agency stays blocked.",
  ] },
  { slug: "files", title: "Files on leads", topic: "Leads", roles: [], body: [
    "Add PDFs, Word and Excel files and photos up to 25 MB to a lead. Each is checked for harmful content before anyone can open it.",
    "A file is kept inside your team unless you choose to share it with the lead's client.",
  ] },
  { slug: "texting-standing", title: "Why texting can be limited", topic: "Texts", roles: ["owner", "admin"], body: [
    "When many people opt out of or complain about an agency's texts, Caller Whale warns the owner, then limits texting, then suspends it until we review it.",
    "This protects every agency's numbers with the carriers. To ask for a review, the owner or an admin writes to us from the dashboard.",
  ] },
  { slug: "security", title: "Two-step sign-in and devices", topic: "Account", roles: [], body: [
    "Turn on two-step sign-in on callerwhale.com under Dashboard → Settings → Security. The owner can require it of everyone in the agency.",
    "Each new device sign-in is emailed to you. If it wasn't you, the email's link signs that device out.",
  ] },
  { slug: "support", title: "Getting help from Caller Whale", topic: "Account", roles: [], body: [
    "Ask the helper chat on callerwhale.com first, the round button at the bottom right.",
    "Owners and admins can open a support conversation from the dashboard. Members ask their agency's owner, who can ask us.",
    "Use Send feedback on your dashboard, or in your own menu in the CRM, to tell us what to improve. It sends the page and the app version, never your leads.",
  ] },
  { slug: "early-features", title: "Early features", topic: "Account", roles: ["owner"], body: [
    "Owners can switch on features before they reach everyone, under Dashboard → Settings → Early features. They may still change.",
  ] },
];

export type WrittenArticle = { slug: string; topic: string; title: string; body: string; hidden: boolean };

/** The built-in articles with what the staff wrote: theirs replaces one of the same address, or hides it, or is added. */
export function withWritten(written: WrittenArticle[]): HelpArticle[] {
  const own = new Map(written.map(article => [article.slug, article]));
  const shown = written.filter(article => !article.hidden).map(article => ({ slug: article.slug, topic: article.topic, title: article.title, roles: [], body: article.body.split(/\n\s*\n/).map(part => part.trim()).filter(Boolean) }));
  const at = new Map(shown.map(article => [article.slug, article]));
  const built = helpArticles.filter(article => !own.get(article.slug)?.hidden).map(article => at.get(article.slug) || article);
  return [...built, ...shown.filter(article => !helpArticles.some(x => x.slug === article.slug))];
}

/** Articles matching every word of the search, in title, topic or text. */
export function searchHelp(query: string, articles = helpArticles): HelpArticle[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (!words.length) return articles;
  return articles.filter(article => {
    const text = `${article.title} ${article.topic} ${article.body.join(" ")}`.toLowerCase();
    return words.every(word => text.includes(word));
  });
}
