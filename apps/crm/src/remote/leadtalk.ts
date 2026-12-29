// Texts and emails with leads in a signed-in workspace, shaped the way the Inbox and Mail already draw conversations. Texts live in the
// phone service (services/telnyx), emails in the CRM (services/crm-core): the servers send, receive and keep them, and decide who may
// write to whom and when. This keeps a copy for the screen, asks for what changed every few seconds, and passes on why a text or an
// email may not go, so the page can say it and offer what helps.

import { phoneWords } from "@callerwhale/phone-numbers";
import { api, type EmailConversation, type LeadEmail } from "./api.ts";
import { dialer, dialerBase, type LeadText, type MayWrite, type TextConversation, type TextThread } from "./dialer.ts";
import { messageTime } from "./messaging.ts";

type Person = { id: string; name: string };
type Lead = { id: string; name?: string; phone?: string; address?: string };
/** Where the two lists stand: "off" means this build has no phone service. `sending` is whether the agency can email leads at all. */
export type TalkStatus = { texts: "loading" | "ready" | "off" | "error"; emails: "loading" | "ready" | "error"; sending: MayWrite | null };
export type Answer = { ok: true; id?: string } | { ok: false; error: string; code: string };

const NO_PHONE: MayWrite = { allowed: false, code: "no_phone_service", message: "This app is not connected to the phone service, so it cannot text." };
const lower = (id: string | null) => String(id || "").toLowerCase();
export const textId = (leadId: string) => "sms:" + leadId;
/** What a conversation by text is kept under: its lead, or the id of a number that is no lead yet. */
const keyOf = (item: TextConversation) => item.lead_id || item.stranger_id || "";
export const emailId = (conversation: string) => "email:" + conversation;

/** "14:05" for today, "Nov 12, 14:05" for another day. */
export function exactTime(iso: string, now = new Date()) {
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return "";
  const clock = at.toLocaleTimeString("en-US", { hour: "2-digit", minute: "2-digit", hour12: false });
  return at.toDateString() === now.toDateString() ? clock : messageTime(iso, now) + ", " + clock;
}

/** What became of something we sent, in plain words; "" for what the lead wrote. */
export function deliveryOf(message: { direction: string; status: string; send_at?: string | null }, now = new Date()) {
  if (message.direction === "incoming") return "";
  switch (message.status) {
    case "queued":
    case "sending": return "Sending…";
    case "sent": return "Sent";
    case "delivered": return "Delivered";
    case "scheduled": return "Goes out " + exactTime(message.send_at || "", now);
    case "cancelled": return "Not sent";
    case "bounced": return "Not delivered: the address does not take mail";
    case "complained": return "They reported it as spam";
    default: return "Not delivered";
  }
}
/** No answer is not a refusal: what was sent may have gone, so the person looks before sending it twice. */
const unsure = (answer: Answer): Answer => (answer.ok === false && answer.code === "offline" ? { ...answer, error: "The server did not answer. Look at the conversation before you send it again." } : answer);
const undelivered = new Set(["failed", "cancelled", "bounced", "complained"]);

/** `me` is the signed-in person's id; nameOf answers "" for nobody. */
type Names = { nameOf: (id: string | null) => string; now: Date; me?: string };
const AUTOMATIC = "Sent automatically";

export function toText(text: LeadText, lead: string, { nameOf, now, me }: Names) {
  return {
    id: text.id,
    from: text.direction === "incoming" ? lead : nameOf(text.user_id) || AUTOMATIC,
    incoming: text.direction === "incoming",
    byOther: text.direction === "outgoing" && lower(text.user_id) !== me,
    text: text.body,
    at: exactTime(text.created_at, now),
    delivery: deliveryOf(text, now),
    problem: undelivered.has(text.status) ? text.error || "The carrier did not deliver it." : "",
    question: text.opt_out_question === "waiting",
  };
}

/** A lead's texts as an Inbox conversation. Until it is opened it holds the latest text only. */
export function textThread(item: TextConversation, view: TextThread | undefined, names: Names, was: string[] = []) {
  const stranger = !item.lead_id, title = stranger ? phoneWords(item.phone) : item.name;
  const latest = item.at ? [{ id: "latest", from: item.direction === "incoming" ? title : names.nameOf(item.user_id) || AUTOMATIC, incoming: item.direction === "incoming", text: item.body, at: exactTime(item.at, names.now), delivery: deliveryOf(item, names.now) }] : [];
  const messages = view ? view.messages.map(text => toText(text, title, names)) : latest;
  return {
    id: textId(keyOf(item)), talk: true, loaded: Boolean(view), channel: "SMS", leadId: item.lead_id, title, phone: item.phone, address: item.address,
    // A number that is no lead yet, and what this person may make of it; `was` are the conversations this lead's texts were in before.
    stranger, mayAdd: Boolean(view?.may_add), mayLink: Boolean(view?.may_link), was,
    shared: false, unread: item.unread, archived: item.archived, latestAt: item.at, when: item.at ? messageTime(item.at, names.now) : "",
    preview: item.body || "New conversation", messages, writing: view?.texting || null,
    answeredBy: view ? names.nameOf(view.sender_id) : "", mine: Boolean(view?.may_send), takeOver: Boolean(view?.may_take_over), handBack: Boolean(view?.may_hand_back),
    askBack: Boolean(view?.may_ask_back) && !view?.control?.back_asked_at, askedBack: Boolean(view?.may_ask_back) && Boolean(view?.control?.back_asked_at),
  };
}

/** One subject with a lead as a Mail conversation. `lead` is the record held here; the server sent it with the list. */
export function emailThread(item: EmailConversation, view: { emails: LeadEmail[]; sending: MayWrite } | undefined, lead: Lead | undefined, names: Names, draft?: unknown) {
  const name = lead?.name || "This lead";
  const from = (email: { direction: string; user_id: string | null }) => (email.direction === "incoming" ? name : names.nameOf(email.user_id) || AUTOMATIC);
  const messages = view
    ? view.emails.filter(email => email.conversation === item.id).map(email => ({
        id: email.id, from: from(email), incoming: email.direction === "incoming", text: email.body, at: exactTime(email.created_at, names.now),
        // What a lead answers to is an address made for that email, not one to read.
        email: { from: email.from, to: email.direction === "incoming" ? [] : [email.to], cc: [] }, delivery: deliveryOf({ direction: email.direction, status: email.status }, names.now),
        problem: undelivered.has(email.status) ? deliveryOf({ direction: email.direction, status: email.status }, names.now) : "",
      }))
    : [{ id: "latest", from: from(item), incoming: item.direction === "incoming", text: item.body, at: exactTime(item.at, names.now) }];
  return {
    id: emailId(item.id), talk: true, loaded: Boolean(view), channel: "Email", leadId: item.lead_id, title: name, subject: item.subject || "No subject",
    shared: false, unread: item.unread, archived: item.archived, sent: item.sent, latestAt: item.at, when: messageTime(item.at, names.now),
    preview: item.body, messages, writing: view?.sending || null, ...(draft ? { emailDraft: draft } : {}),
  };
}

/** What the page offers beside the reason (codes: services/telnyx/sms.go and services/crm-core/email_inbox.go). `managed`: this person
 * opens the agency's settings. */
export function helpFor(may: MayWrite | null, thread: { takeOver?: boolean; askBack?: boolean; askedBack?: boolean; mayAdd?: boolean; mayLink?: boolean }, managed: boolean) {
  switch (may?.code) {
    case "not_a_lead": return [...(thread.mayAdd ? [{ label: "Add as a lead", become: "new" }] : []), ...(thread.mayLink ? [{ label: "It is one of my leads", become: "known" }] : [])];
    case "carrier_check":
    case "texting_suspended":
    case "texting_limited": return managed ? [{ label: "Carrier registration", path: "settings/carrier" }] : [];
    case "no_postal_address":
    case "no_domain": return managed ? [{ label: "Email settings", path: "settings/integrations" }] : [];
    case "no_consent": return [{ label: "They agreed on a call", act: "consent", source: "call" }, { label: "They agreed on a form", act: "consent", source: "form" }];
    case "consent_stale": return [{ label: "They agreed again on a call", act: "consent", source: "call" }];
    case "opt_out_waiting": return [{ label: "Yes, stop texting them", act: "stop" }, { label: "No, keep texting", act: "keep" }];
    case "no_phone":
    case "no_email": return [{ label: "Open the lead", lead: true }];
    case "not_holder":
      if (thread.takeOver) return [{ label: "Take over", act: "takeover" }];
      return thread.askBack ? [{ label: "Ask for it back", act: "ask-back" }] : [];
    default: return [];
  }
}

/** The reason in the page's words where the server's own would not help the person reading it. */
export function reasonFor(may: MayWrite | null, thread: { answeredBy?: string; askedBack?: boolean; mayAdd?: boolean }, managed: boolean) {
  switch (may?.code) {
    case "not_a_lead": return thread.mayAdd ? "This number is not one of your leads. Add it as a lead to text back." : "This number is not a lead. Someone who may add leads has to add it before anyone can text back.";
    case "carrier_check":
      return managed ? "Texting opens once the phone carriers approve your agency's registration." : "Texting opens once the phone carriers approve your agency. The owner registers it in Settings.";
    case "email_off": return "Caller Whale has not opened email to leads yet. You can still call them.";
    case "no_postal_address": return managed ? "Every email must carry your agency's postal address. Add it first." : "Your agency's postal address is missing. The owner adds it in Settings.";
    case "no_domain": return managed ? "Emails go out from your agency's own web address. Add it first." : "Your agency has no web address to send email from yet. The owner adds it in Settings.";
    case "no_consent": return "You can text this lead once they agree to it, or once they text first. Did they agree?";
    case "outside_hours":
      return "It is outside the hours this lead may be texted." + (may.opens_at ? " What you write now goes out" + (exactTime(may.opens_at).includes(",") ? " " : " at ") + exactTime(may.opens_at) + "." : "");
    case "opt_out_waiting": return "Their last text may mean they want no more texts. Is that what they meant?";
    case "opted_out": return "They asked for no more texts. You can text them again only after they text START.";
    case "consent_stale": return "Nobody has been in contact with this number for 6 months. Call them and ask whether they still want texts.";
    case "not_holder":
      if (thread.askedBack) return "You asked for this conversation back. " + (thread.answeredBy || "Someone else") + " answers it for now.";
      return (thread.answeredBy || "Someone else") + " answers this lead.";
    default: return may?.message || "";
  }
}

type Phone = Pick<typeof dialer, "textThreads" | "textThread" | "textAction" | "strangerLead" | "sendText" | "textConsent" | "answerOptOut">;
type Post = Pick<typeof api, "emails" | "leadEmails" | "sendLeadEmail" | "markEmails">;
type Options = {
  me: string; people: Person[]; onChange: (threads: any[], status: TalkStatus) => void; leadOf?: (id: string) => Lead | undefined; onRecords?: (records: any) => void;
  phone?: Phone | null; post?: Post; interval?: number;
};

const EVERYTHING = 60; // ticks (5 minutes): a lead given to this person, or read on another device, shows without a new text
const EMAILS = 12; // ticks (a minute); a change in the records asks sooner
const REOPENED = 6; // ticks (half a minute): who answers the open conversation, and the lead's hours

export class LeadTalk {
  private options: Options;
  private phone: Phone | null;
  private post: Post;
  private names = new Map<string, string>();
  private texts = new Map<string, TextConversation>(); // by lead, or by the id of a number that is no lead yet
  private became = new Map<string, string>(); // such an id, and the lead it is now
  private emails = new Map<string, EmailConversation>(); // by conversation
  private textViews = new Map<string, TextThread>(); // by lead, opened here
  private emailViews = new Map<string, { emails: LeadEmail[]; sending: MayWrite }>(); // by lead
  private drafts = new Map<string, unknown>(); // email replies being written, by thread id
  private unsent = new Map<string, any[]>();
  private unanswered = new Map<string, { id: string; text: string }>(); // by conversation: the text the server may or may not have
  private flagged = new Set<string>(); // marked unread again, on this device
  /** Texts being written, by conversation: what is typed beside a call is there in the Inbox too. */
  written = new Map<string, string>();
  private since = "";
  private current = "";
  private status: TalkStatus;
  private timer: ReturnType<typeof setInterval> | null = null;
  private ticks = 0;
  private busy = false;
  private emailsAt = 0;
  private stopped = false;

  constructor(options: Options) {
    this.options = options;
    this.phone = options.phone === undefined ? (dialerBase() ? dialer : null) : options.phone;
    this.post = options.post || api;
    this.status = { texts: this.phone ? "loading" : "off", emails: "loading", sending: null };
    for (const person of options.people) this.names.set(lower(person.id), person.name);
  }

  async start() {
    this.timer = setInterval(() => void this.tick(), this.options.interval || 5000);
    await Promise.all([this.askTexts(true), this.askEmails()]);
  }

  stop() {
    this.stopped = true;
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
  }

  has(id: string) {
    return typeof id === "string" && (id.startsWith("sms:") || id.startsWith("email:"));
  }

  private async tick() {
    this.ticks++;
    if (this.busy || (typeof document !== "undefined" && document.hidden && this.ticks % REOPENED)) return;
    this.busy = true;
    try {
      this.dropEmpty();
      await this.askTexts(this.ticks % EVERYTHING === 0 || this.status.texts === "error");
      if (this.ticks % EMAILS === 0) await this.askEmails();
      if (this.current && this.ticks % REOPENED === 0) await this.load(this.current);
    } catch {
      // Out of reach: what is held stays on the screen, and the next tick asks again.
    } finally {
      this.busy = false;
    }
  }

  /** The records changed (a lead's reply comes with one): the emails are asked again, at most every ten seconds. */
  recordsChanged() {
    if (Date.now() - this.emailsAt > 10000) void this.askEmails().catch(() => {});
  }

  private async askTexts(all = false) {
    if (!this.phone) return this.emit();
    let answer;
    try {
      answer = await this.phone.textThreads(all ? "" : this.since);
    } catch {
      // Only a list that never came is worth saying: later it is out of date by seconds.
      if (this.status.texts !== "loading") return;
      this.status = { ...this.status, texts: "error" };
      return this.emit();
    }
    if (this.stopped) return;
    const first = this.status.texts !== "ready";
    this.since = answer.at;
    this.status = { ...this.status, texts: "ready" };
    // Everything: a conversation the server no longer lists is out of this person's reach, except one just started here.
    if (all && !answer.more) for (const [lead, held] of this.texts) if (held.at) this.texts.delete(lead);
    let changed = first || all;
    for (const [id, lead] of Object.entries<string>(answer.linked || {})) changed = this.isNow(id, lead) || changed;
    for (const item of answer.conversations) {
      const key = keyOf(item);
      changed ||= JSON.stringify(this.texts.get(key)) !== JSON.stringify(item);
      this.texts.set(key, item);
      if (this.current === textId(key) && !all) await this.load(this.current).catch(() => {});
    }
    if (changed) this.emit();
  }

  /** An unknown number is a lead now: its conversation is the lead's, also for whoever has it open. Answers whether it was listed here. */
  private isNow(id: string, lead: string) {
    this.became.set(id, lead);
    if (this.current === textId(id)) this.current = textId(lead);
    this.textViews.delete(id);
    return this.texts.delete(id);
  }

  private async askEmails() {
    this.emailsAt = Date.now();
    let answer;
    try {
      answer = await this.post.emails();
    } catch {
      if (this.status.emails !== "loading") return;
      this.status = { ...this.status, emails: "error" };
      return this.emit();
    }
    if (this.stopped) return;
    this.status = { ...this.status, emails: "ready", sending: answer.sending };
    if (answer.records?.leads?.length) this.options.onRecords?.(answer.records);
    const open = this.current.startsWith("email:") ? this.emails.get(this.current.slice(6)) : undefined;
    this.emails = new Map(answer.conversations.map((item: EmailConversation) => [item.id, item]));
    if (open && this.emails.get(open.id)?.at !== open.at) await this.load(this.current).catch(() => {});
    this.emit();
  }

  private emit() {
    if (this.stopped) return;
    const names: Names = { nameOf: id => (id ? this.names.get(lower(id)) || "Former member" : ""), now: new Date(), me: lower(this.options.me) };
    const threads: any[] = [
      ...[...this.texts].map(([key, item]) => textThread(item, this.textViews.get(key), names, [...this.became].filter(([, lead]) => lead === key).map(([id]) => textId(id)))),
      ...[...this.emails.values()].map(item => emailThread(item, this.emailViews.get(item.lead_id), this.options.leadOf?.(item.lead_id), names, this.drafts.get(emailId(item.id)))),
    ].map(thread => {
      const made = this.flagged.has(thread.id) ? { ...thread, unread: true } : thread;
      const waiting = (this.unsent.get(thread.id) || []).filter(mine => !made.messages.some(message => message.id === mine.id));
      return waiting.length ? { ...made, preview: waiting.at(-1).text, latestAt: new Date().toISOString(), messages: [...made.messages, ...waiting] } : made;
    });
    this.options.onChange(threads, this.status);
  }

  private async load(id: string) {
    if (id.startsWith("sms:")) {
      const lead = id.slice(4);
      if (this.phone) this.textViews.set(lead, await this.phone.textThread(lead));
    } else {
      const lead = this.emails.get(id.slice(6))?.lead_id;
      if (lead) this.emailViews.set(lead, await this.post.leadEmails(lead));
    }
    this.emit();
  }

  private async attempt(work: () => Promise<string | void>): Promise<Answer> {
    if (this.stopped) return { ok: false, code: "stopped", error: "This workspace is closed." };
    try {
      return { ok: true, id: (await work()) || undefined };
    } catch (error) {
      return { ok: false, code: error?.code || "error", error: error?.message || "That did not work. Try again in a moment." };
    }
  }

  /** Opens a conversation and keeps it fresh while it is the one on the screen. */
  open(id: string): Promise<Answer> {
    this.current = id;
    this.dropEmpty();
    return this.attempt(() => this.load(id).then(() => id));
  }

  /** One that was opened to write in and left empty does not stay in the list. */
  private dropEmpty() {
    let dropped = false;
    for (const [lead, held] of this.texts) if (!held.at && textId(lead) !== this.current && !this.unsent.get(textId(lead))?.length) dropped = this.texts.delete(lead) || dropped;
    if (dropped) this.emit();
  }

  /** Shows the conversation by text with a lead: the one there is, or an empty one to write the first text in. The page then opens it. */
  showLead(lead: Lead) {
    this.current = textId(lead.id);
    if (!this.texts.has(lead.id)) {
      this.texts.set(lead.id, {
        lead_id: lead.id, name: lead.name || "", address: lead.address || "", phone: lead.phone || "", direction: "", body: "", status: "", user_id: null, at: "", sender_id: "", waiting_since: null, unread: false, archived: false,
      });
      if (!this.phone) this.textViews.set(lead.id, { messages: [], texting: NO_PHONE, sender_id: "", may_send: false, may_take_over: false, may_hand_back: false, may_ask_back: false, control: { holder_id: null, back_asked_at: null } });
      this.emit();
    }
  }

  /** Leaves a conversation, unless another was opened meanwhile. */
  close(id: string) {
    if (this.current === id) this.current = "";
  }

  /** Whether an email may go to this lead now, asked before one is written. */
  async mayEmail(leadId: string): Promise<MayWrite> {
    try {
      const view = await this.post.leadEmails(leadId);
      this.emailViews.set(leadId, view);
      return view.sending;
    } catch (error) {
      return { allowed: false, code: error?.code || "error", message: error?.message || "The server cannot be reached" };
    }
  }

  /** Sends a text; `later` sends it when the lead's hours open. It shows at once, and goes again when it was refused. One the server never
   * answered may have gone: when the conversation has it, it did, and until then the same words go under the same id, so never twice. */
  async sendText(id: string, words: string, later = false): Promise<Answer> {
    const text = words.trim(), lead = id.slice(4);
    if (!text || !this.phone) return { ok: false, code: "empty", error: NO_PHONE.message };
    const open = this.unanswered.get(id);
    const mine = { id: open?.text === text ? open.id : crypto.randomUUID(), from: this.names.get(lower(this.options.me)) || "You", incoming: false, text, at: "Now", delivery: "Sending…" };
    this.unsent.set(id, [...(this.unsent.get(id) || []), mine]);
    this.emit();
    let answer = await this.attempt(() => this.phone.sendText(lead, text, later ? new Date().toISOString() : "", mine.id).then(() => undefined));
    // What the server kept is the truth, whichever way it went.
    const looked = await this.load(id).then(() => true, () => false);
    const lost = answer.ok === false && answer.code === "offline";
    const kept = looked && this.textViews.get(lead)?.messages.find(message => message.id === mine.id);
    if (lost && kept && !undelivered.has(kept.status)) answer = { ok: true };
    if (lost && !kept) this.unanswered.set(id, { id: mine.id, text });
    else this.unanswered.delete(id);
    this.unsent.set(id, (this.unsent.get(id) || []).filter(item => item.id !== mine.id));
    this.emit(); // now, or it shows twice until the list below answers
    await this.askTexts().catch(() => {});
    this.emit();
    if (answer.ok) void this.markRead(id); // answered, so read
    return unsure(answer);
  }

  /** Emails a lead. Answers the conversation it is in, so the page can open it. */
  async sendEmail(leadId: string, subject: string, body: string): Promise<Answer> {
    const answer = await this.attempt(async () => {
      const sent = await this.post.sendLeadEmail(leadId, { subject: subject.trim(), body: body.trim() });
      const view = await this.post.leadEmails(leadId);
      this.emailViews.set(leadId, view);
      const conversation = view.emails.find(email => email.id === sent.id)?.conversation;
      if (!conversation) return undefined;
      this.drafts.delete(emailId(conversation));
      return emailId(conversation);
    });
    await this.askEmails();
    if (answer.ok && answer.id) void this.markRead(answer.id);
    return unsure(answer);
  }

  /** The email being written stays with its conversation while the app is open; one with no words yet is not a draft. */
  draft(id: string, draft: { text?: string } | null) {
    if (draft?.text?.trim()) this.drafts.set(id, draft);
    else this.drafts.delete(id);
    this.emit();
  }

  /** The lead agreed to texts. */
  consent(id: string, source: "form" | "call") {
    return this.attempt(async () => {
      await this.phone.textConsent(id.slice(4), source);
      await this.load(id);
    });
  }

  /** An unknown number becomes a lead: a new one by name, or one there is. Answers the lead's conversation. */
  async becomeLead(id: string, made: { name?: string; leadId?: string }): Promise<Answer> {
    const answer = await this.attempt(async () => {
      const { lead_id } = await this.phone.strangerLead(id.slice(4), { ...made, name: made.name?.trim() });
      this.isNow(id.slice(4), lead_id);
      return textId(lead_id);
    });
    if (answer.ok) {
      await this.askTexts().catch(() => {});
      this.emit();
    }
    return unsure(answer);
  }

  /** Whether the lead's last text means "stop". */
  answerStop(id: string, stop: boolean) {
    return this.attempt(async () => {
      const asked = (this.textViews.get(id.slice(4))?.messages || []).filter(text => text.opt_out_question === "waiting");
      for (const text of asked) await this.phone.answerOptOut(text.id, stop);
      await this.load(id);
    });
  }

  /** takeover, handback or ask-back: who answers the lead. */
  answers(id: string, action: "takeover" | "handback" | "ask-back") {
    return this.attempt(async () => {
      this.textViews.set(id.slice(4), await this.phone.textAction(id.slice(4), action));
      this.emit();
    });
  }

  private async mark(id: string, action: "read" | "archive" | "unarchive", change: { unread?: boolean; archived?: boolean }) {
    this.flagged.delete(id);
    const texts = id.startsWith("sms:"), key = id.slice(texts ? 4 : 6);
    const held: Map<string, any> = texts ? this.texts : this.emails;
    const before = held.get(key);
    if (!before) return;
    held.set(key, { ...before, ...change });
    this.emit();
    if (!before.at) return; // nothing was written yet
    try {
      if (texts) await this.phone.textAction(key, action);
      else await this.post.markEmails(before.lead_id, key, action);
    } catch {
      if (held.get(key)) held.set(key, { ...held.get(key), unread: before.unread, archived: before.archived });
      this.emit();
    }
  }

  markRead(id: string) {
    const held = id.startsWith("sms:") ? this.texts.get(id.slice(4)) : this.emails.get(id.slice(6));
    if (!held?.unread && !this.flagged.has(id)) return Promise.resolve();
    return this.mark(id, "read", { unread: false });
  }

  markUnread(id: string) {
    this.flagged.add(id);
    this.emit();
  }

  archive(id: string, archived: boolean) {
    return this.mark(id, archived ? "archive" : "unarchive", archived ? { archived, unread: false } : { archived });
  }
}
