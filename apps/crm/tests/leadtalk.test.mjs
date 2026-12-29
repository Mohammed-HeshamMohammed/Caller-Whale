// Texts and emails with leads in a signed-in workspace: what the servers answer becomes the conversations of the Inbox and Mail, a text
// or an email goes out through them, and a refusal says why and what helps.
import assert from "node:assert/strict";
import { test } from "node:test";
import { conversationPath, navCounts, visibleThreads } from "../src/model.ts";
import { ROLES, seedState } from "../src/data.ts";
import { dialerClient } from "../src/remote/dialer.ts";
import { deliveryOf, emailId, helpFor, LeadTalk, reasonFor, textId } from "../src/remote/leadtalk.ts";
import { remoteReducer } from "../src/remote/session.ts";

const ME = "11111111-1111-4111-8111-111111111111", MAYA = "22222222-2222-4222-8222-222222222222";
const ROSA = "33333333-3333-4333-8333-333333333333", OMAR = "44444444-4444-4444-8444-444444444444", BAYWOOD = "55555555-5555-5555-8555-555555555555";
const people = [{ id: ME, name: "Lena Ortiz" }, { id: MAYA, name: "Maya Chen" }];
const YES = { allowed: true, code: "", message: "" };
const refusal = (code, message, status = 409) => Object.assign(new Error(message), { status, code });
const settle = () => new Promise(resolve => setImmediate(resolve));

/** A stand-in for the phone service: Rosa wrote, nobody texted Omar. `may` is what it says about texting; `refuse` refuses the next text. */
function phoneService() {
  const texts = [{ id: "t1", user_id: null, direction: "incoming", body: "Is the offer still open?", status: "received", error: "", created_at: "2026-12-20T15:00:00Z", send_at: null, opt_out_question: "" }];
  const leads = { [ROSA]: texts, [OMAR]: [] };
  const row = (lead, more = {}) => {
    const last = leads[lead].at(-1);
    return { lead_id: lead, name: lead === ROSA ? "Rosa Vega" : "Omar Diaz", address: "12 Elm St", phone: "••• 0199", direction: last.direction, body: last.body, status: last.status, user_id: last.user_id, at: last.created_at, sender_id: ME, waiting_since: null, unread: last.direction === "incoming", archived: false, ...more };
  };
  const service = { ids: [], asked: [], did: [], may: YES, refuse: null, changed: [], marks: {}, view: {} };
  const thread = lead => ({ messages: leads[lead], texting: service.may, sender_id: ME, may_send: true, may_take_over: false, may_hand_back: false, may_ask_back: false, control: { holder_id: null, back_asked_at: null }, ...service.view });
  Object.assign(service, {
    leads,
    row,
    textThreads: async since => {
      service.asked.push(since);
      const listed = since ? service.changed.splice(0) : Object.keys(leads).filter(lead => leads[lead].length);
      return { at: "2026-12-29T10:00:0" + service.asked.length + "Z", more: false, conversations: listed.map(lead => row(lead, service.marks[lead])) };
    },
    textThread: async lead => thread(lead),
    textAction: async (lead, action) => {
      service.did.push([lead, action]);
      if (action === "read") service.marks[lead] = { ...service.marks[lead], unread: false };
      if (action === "takeover") service.view = { may_hand_back: true };
      return thread(lead);
    },
    sendText: async (lead, body, sendAt, id) => {
      service.ids.push(id);
      if (service.refuse) throw service.refuse;
      const text = { id, user_id: ME, direction: "outgoing", body, status: sendAt ? "scheduled" : "queued", error: "", created_at: "2026-12-29T10:00:00Z", send_at: sendAt ? "2026-12-29T14:00:00Z" : null, opt_out_question: "" };
      leads[lead].push(text);
      service.changed.push(lead);
      return text;
    },
    textConsent: async (lead, source) => {
      service.did.push([lead, "consent", source]);
      service.may = YES;
    },
    answerOptOut: async (id, stop) => void service.did.push([id, stop ? "stop" : "keep"]),
  });
  return service;
}

/** A stand-in for the CRM's email with leads. */
function mailService({ sending = YES } = {}) {
  const email = (id, direction, body) => ({ id, conversation: BAYWOOD, direction, user_id: direction === "outgoing" ? ME : null, from: direction === "outgoing" ? "Lena <hello@mail.example>" : "rosa@example.test", to: direction === "outgoing" ? "rosa@example.test" : "hello@mail.example", subject: "Your property on Baywood Drive", body, status: direction === "outgoing" ? "sent" : "received", created_at: "2026-12-2" + id.slice(1) + "T10:00:00Z" });
  const emails = [email("e1", "outgoing", "Hello Rosa"), email("e2", "incoming", "Tell me more")];
  const service = { did: [], refuse: null, sending };
  Object.assign(service, {
    emails: async () => {
      const last = emails.at(-1);
      return { sending: service.sending, records: { leads: [{ id: ROSA, name: "Rosa Vega" }] }, conversations: [{ id: BAYWOOD, lead_id: ROSA, subject: last.subject, direction: last.direction, user_id: last.user_id, body: last.body, status: last.status, at: last.created_at, emails: emails.length, waiting: false, sent: true, unread: last.direction === "incoming", archived: false }] };
    },
    leadEmails: async () => ({ emails: [...emails], sending: service.sending }),
    sendLeadEmail: async (lead, body) => {
      if (service.refuse) throw service.refuse;
      service.did.push([lead, body]);
      emails.push(email("e" + (emails.length + 1), "outgoing", body.body));
      return { id: emails.at(-1).id };
    },
    markEmails: async (...mark) => void service.did.push(mark),
  });
  return service;
}

async function started(t, more = {}) {
  const phone = phoneService(), post = mailService();
  const seen = { threads: [], status: null, records: null, many: 0 };
  const talk = new LeadTalk({
    me: ME, people, phone, post, interval: 1_000_000, leadOf: id => seen.records?.leads.find(lead => lead.id === id), onRecords: records => (seen.records = records),
    onChange: (threads, status) => Object.assign(seen, { threads, status, many: seen.many + 1 }), ...more,
  });
  t.after(() => talk.stop());
  await talk.start();
  const of = id => seen.threads.find(thread => thread.id === id);
  return { talk, phone, post, seen, text: () => of(textId(ROSA)), email: () => of(emailId(BAYWOOD)), of };
}

test("the texts and emails with leads are listed as conversations, and read in full when opened", async t => {
  const { talk, seen, text, email } = await started(t);
  assert.deepEqual([seen.status.texts, seen.status.emails, seen.status.sending.allowed], ["ready", "ready", true]);
  assert.deepEqual([text().channel, text().title, text().phone, text().unread, text().loaded, text().preview], ["SMS", "Rosa Vega", "••• 0199", true, false, "Is the offer still open?"]);
  assert.deepEqual([email().channel, email().title, email().subject, email().unread, email().sent], ["Email", "Rosa Vega", "Your property on Baywood Drive", true, true]);
  assert.equal(text().writing, null, "whether one may text is known once it is opened");
  assert.equal((await talk.open(textId(ROSA))).ok, true);
  assert.deepEqual([text().loaded, text().writing.allowed, text().messages[0].from, text().messages[0].incoming], [true, true, "Rosa Vega", true]);
  await talk.open(emailId(BAYWOOD)); // Rosa answered to an address made for the email: nothing to read, so it is left out
  assert.deepEqual(email().messages.map(message => [message.from, message.incoming, message.text, message.email.to[0]]), [["Lena Ortiz", false, "Hello Rosa", "rosa@example.test"], ["Rosa Vega", true, "Tell me more", undefined]]);
});

test("a text shows at once, is what the server kept a moment later, and counts as reading the conversation", async t => {
  const { talk, phone, text } = await started(t);
  await talk.open(textId(ROSA));
  const list = phone.textThreads;
  let meanwhile = null;
  phone.textThreads = since => {
    meanwhile = text().messages.map(message => message.text); // on the screen for as long as the list takes to answer
    return list(since);
  };
  const sending = talk.sendText(textId(ROSA), "  Yes, until Friday.  ");
  assert.deepEqual([text().messages.at(-1).text, text().messages.at(-1).delivery], ["Yes, until Friday.", "Sending…"]);
  assert.equal((await sending).ok, true);
  await settle();
  assert.deepEqual(text().messages.map(message => message.text), ["Is the offer still open?", "Yes, until Friday."], "once, not twice");
  assert.deepEqual(meanwhile, ["Is the offer still open?", "Yes, until Friday."], "nor twice while the list is asked again");
  assert.equal(text().messages.at(-1).byOther, false);
  assert.equal(text().preview, "Yes, until Friday.");
  assert.equal(phone.leads[ROSA].at(-1).body, "Yes, until Friday.");
});

test("a refused text is not shown as sent, and says why", async t => {
  const { talk, phone, text } = await started(t);
  await talk.open(textId(ROSA));
  phone.refuse = refusal("opted_out", "This number opted out of texts.");
  assert.deepEqual(await talk.sendText(textId(ROSA), "Hello"), { ok: false, code: "opted_out", error: "This number opted out of texts." });
  assert.equal(text().messages.length, 1);
  phone.refuse = refusal("offline", "The server cannot be reached", 0);
  assert.match((await talk.sendText(textId(ROSA), "Hello")).error, /Look at the conversation before you send it again/, "it may have gone");
});

test("on slow internet a text that went is not sent again, and one that may have gone keeps its id", async t => {
  const { talk, phone, text } = await started(t);
  await talk.open(textId(ROSA));
  // It went, only the answer was lost: the conversation has it, so it counts as sent.
  const send = phone.sendText;
  phone.sendText = async (...ask) => { await send(...ask); throw refusal("offline", "The server cannot be reached", 0); };
  assert.deepEqual(await talk.sendText(textId(ROSA), "Hello"), { ok: true });
  assert.deepEqual(text().messages.map(message => message.text), ["Is the offer still open?", "Hello"]);
  // Nothing is known: the same words go under the same id, which the phone service sends once.
  phone.sendText = send;
  phone.refuse = refusal("offline", "The server cannot be reached", 0);
  for (const words of ["Are you home?", "Are you home?", "Or tomorrow?"]) assert.equal((await talk.sendText(textId(ROSA), words)).ok, false);
  phone.refuse = null;
  assert.equal((await talk.sendText(textId(ROSA), "Or tomorrow?")).ok, true);
  assert.equal((await talk.sendText(textId(ROSA), "Or tomorrow?")).ok, true, "said again on purpose");
  const [hello, first, again, tomorrow, resent, repeated] = phone.ids;
  assert.equal(first, again);
  assert.equal(tomorrow, resent);
  assert.equal(new Set([hello, first, tomorrow, repeated]).size, 4);
});

test("outside the lead's hours a text waits for them", async t => {
  const { talk, text } = await started(t);
  await talk.open(textId(ROSA));
  assert.equal((await talk.sendText(textId(ROSA), "Good morning", true)).ok, true);
  assert.match(text().messages.at(-1).delivery, /^Goes out /);
});

test("a lead nobody texted gets an empty conversation, which goes again when nothing was written", async t => {
  const { talk, seen, of } = await started(t);
  talk.showLead({ id: OMAR, name: "Omar Diaz", phone: "••• 0142", address: "9 Oak Ave" });
  assert.deepEqual([of(textId(OMAR)).title, of(textId(OMAR)).messages.length, of(textId(OMAR)).unread], ["Omar Diaz", 0, false]);
  await talk.open(textId(OMAR));
  talk.close(textId(OMAR));
  await talk.open(textId(OMAR)); // React opens twice while developing
  assert.equal(of(textId(OMAR)).loaded, true);
  await talk.open(textId(ROSA));
  assert.equal(of(textId(OMAR)), undefined);
  talk.showLead({ id: ROSA, name: "Rosa Vega" });
  assert.equal(seen.threads.filter(thread => thread.leadId === ROSA && thread.channel === "SMS").length, 1, "the one there is");
});

test("only what changed is asked for, and the open conversation is read again", async t => {
  const { talk, phone, text } = await started(t, { interval: 5 });
  await talk.open(textId(ROSA));
  phone.leads[ROSA].push({ ...phone.leads[ROSA][0], id: "t2", body: "Hello?", created_at: "2026-12-29T10:00:00Z" });
  phone.changed.push(ROSA);
  for (let i = 0; i < 100 && text().messages.length < 2; i++) await new Promise(resolve => setTimeout(resolve, 5));
  talk.stop();
  assert.deepEqual([text().messages.at(-1).text, text().preview, text().unread], ["Hello?", "Hello?", true]);
  assert.equal(phone.asked[0], "", "everything once");
  assert.equal(phone.asked[1], "2026-12-29T10:00:01Z", "then from the time the server gave");
});

test("read, unread and archive are this person's, and come back when the server refuses", async t => {
  const { talk, phone, post, text, email } = await started(t);
  await talk.markRead(textId(ROSA));
  assert.deepEqual([text().unread, phone.did], [false, [[ROSA, "read"]]]);
  await talk.markRead(textId(ROSA));
  assert.equal(phone.did.length, 1, "read once");
  talk.markUnread(textId(ROSA));
  assert.equal(text().unread, true);
  await talk.archive(emailId(BAYWOOD), true);
  assert.deepEqual([email().archived, email().unread, post.did], [true, false, [[ROSA, BAYWOOD, "archive"]]]);
  phone.textAction = async () => {
    throw refusal("offline", "The server cannot be reached", 0);
  };
  await talk.archive(textId(ROSA), true);
  assert.equal(text().archived, false);
});

test("consent, an unclear opt-out and who answers are settled in the conversation", async t => {
  const { talk, phone, text } = await started(t);
  phone.may = { allowed: false, code: "no_consent", message: "Texting needs consent" };
  await talk.open(textId(ROSA));
  assert.equal(text().writing.code, "no_consent");
  assert.equal((await talk.consent(textId(ROSA), "call")).ok, true);
  assert.deepEqual([phone.did.at(-1), text().writing.allowed], [[ROSA, "consent", "call"], true]);
  phone.leads[ROSA][0].opt_out_question = "waiting";
  await talk.open(textId(ROSA));
  assert.equal(text().messages[0].question, true);
  await talk.answerStop(textId(ROSA), true);
  assert.deepEqual(phone.did.at(-1), ["t1", "stop"]);
  await talk.answers(textId(ROSA), "takeover");
  assert.equal(text().handBack, true);
});

test("a number that is no lead is listed as one, and becomes the lead's conversation where it is open", async t => {
  const { talk, phone, seen, of } = await started(t);
  const UNKNOWN = "66666666-6666-4666-8666-666666666666", LATER = "77777777-7777-4777-8777-777777777777";
  const stranger = (id, number) => ({ stranger_id: id, lead_id: "", name: "", address: "", phone: number, direction: "incoming", body: "Is this about my house?", status: "received", user_id: null, at: "2026-12-29T09:00:00Z", sender_id: "", waiting_since: null, unread: true, archived: false });
  const list = phone.textThreads, read = phone.textThread;
  let found = [stranger(UNKNOWN, "+18135550199"), stranger(LATER, "••• 7777")], linked = {};
  phone.textThreads = async since => {
    const answer = await list(since);
    return { ...answer, linked, conversations: [...answer.conversations, ...(since ? [] : found)] };
  };
  phone.textThread = async id => (id === UNKNOWN ? { ...(await read(ROSA)), texting: { allowed: false, code: "not_a_lead", message: "From the server." }, may_send: false, may_add: true, may_link: false } : read(id));
  const made = [];
  phone.strangerLead = async (id, as) => {
    made.push([id, as]);
    if (phone.refuse) throw phone.refuse;
    phone.changed.push(OMAR);
    phone.leads[OMAR].push({ ...phone.leads[ROSA][0], id: "t9", body: "Is this about my house?" });
    linked = { [UNKNOWN]: OMAR };
    return { lead_id: OMAR };
  };
  talk.stop();
  const again = await (async () => {
    const next = new LeadTalk({ me: ME, people, phone, post: mailService(), interval: 1_000_000, onChange: (threads, status) => Object.assign(seen, { threads, status }) });
    t.after(() => next.stop());
    await next.start();
    return next;
  })();
  const unknown = of(textId(UNKNOWN));
  assert.deepEqual([unknown.title, unknown.stranger, unknown.leadId, unknown.unread, unknown.messages[0].from], ["(813) 555-0199", true, "", true, "(813) 555-0199"]);
  assert.equal(of(textId(LATER)).title, "••• 7777", "as the server shows it to them");
  assert.equal(of(textId(ROSA)).stranger, false);
  await again.open(textId(UNKNOWN));
  const { writing, ...open } = of(textId(UNKNOWN));
  assert.deepEqual(helpFor(writing, open, false), [{ label: "Add as a lead", become: "new" }], "a caller may not change a lead's number");
  assert.match(reasonFor(writing, open, false), /Add it as a lead to text back/);
  assert.deepEqual(helpFor(writing, { ...open, mayLink: true }, false).map(help => help.become), ["new", "known"]);
  assert.match(reasonFor(writing, {}, false), /Someone who may add leads/);

  phone.refuse = refusal("conflict", "Your role does not allow this (edit)");
  assert.deepEqual(await again.becomeLead(textId(UNKNOWN), { name: "Omar Diaz" }), { ok: false, code: "conflict", error: "Your role does not allow this (edit)" });
  assert.equal(of(textId(UNKNOWN)).stranger, true, "a refusal changes nothing");
  phone.refuse = null;
  assert.deepEqual(await again.becomeLead(textId(UNKNOWN), { name: " Omar Diaz " }), { ok: true, id: textId(OMAR) });
  assert.deepEqual(made.at(-1), [UNKNOWN, { name: "Omar Diaz" }]);
  assert.equal(of(textId(UNKNOWN)), undefined);
  assert.deepEqual([of(textId(OMAR)).was, of(textId(OMAR)).loaded, of(textId(OMAR)).stranger], [[textId(UNKNOWN)], true, false], "the page finds it by what was open");

  // Somebody else did it: the next answer says what became of it.
  linked = { [LATER]: ROSA };
  await again.sendText(textId(ROSA), "Hello");
  assert.equal(of(textId(LATER)), undefined);
  assert.deepEqual(of(textId(ROSA)).was, [textId(LATER)]);
});

test("an email goes to the lead and opens the conversation it is in; a refusal keeps nothing", async t => {
  const { talk, post, email } = await started(t);
  talk.draft(emailId(BAYWOOD), { mode: "reply", text: " " });
  assert.equal(email().emailDraft, undefined); // opened to reply, nothing written
  talk.draft(emailId(BAYWOOD), { mode: "reply", text: "Half written" });
  assert.equal(email().emailDraft.text, "Half written");
  assert.deepEqual(await talk.sendEmail(ROSA, " Re: Your property on Baywood Drive ", "It has three bedrooms. "), { ok: true, id: emailId(BAYWOOD) });
  assert.deepEqual(post.did[0], [ROSA, { subject: "Re: Your property on Baywood Drive", body: "It has three bedrooms." }]);
  assert.equal(email().messages.at(-1).text, "It has three bedrooms.");
  assert.equal(email().emailDraft, undefined);
  post.refuse = refusal("unsubscribed", "This address unsubscribed.");
  assert.deepEqual(await talk.sendEmail(ROSA, "Again", "Hello"), { ok: false, code: "unsubscribed", error: "This address unsubscribed." });
  assert.equal(email().messages.length, 3);
  post.sending = { allowed: false, code: "email_off", message: "Email to leads is not set up." };
  assert.equal((await talk.mayEmail(ROSA)).code, "email_off");
});

test("without a phone service, or when it does not answer, the emails still come", async t => {
  const none = await started(t, { phone: null });
  assert.deepEqual([none.seen.status.texts, none.seen.threads.length], ["off", 1]);
  none.talk.showLead({ id: OMAR, name: "Omar Diaz" });
  assert.equal(none.of(textId(OMAR)).writing.code, "no_phone_service");
  assert.equal((await none.talk.sendText(textId(OMAR), "Hello")).ok, false);
  const down = await started(t, { phone: { textThreads: async () => { throw refusal("offline", "", 0); } } });
  assert.deepEqual([down.seen.status.texts, down.seen.status.emails], ["error", "ready"]);
  down.talk.stop();
  assert.equal((await down.talk.sendEmail(ROSA, "Hello", "Hello")).code, "stopped", "a workspace that was left sends nothing");
});

test("every reason has words for the person reading it, and a way on where there is one", () => {
  const may = code => ({ allowed: false, code, message: "From the server." });
  assert.deepEqual(helpFor(may("carrier_check"), {}, true), [{ label: "Carrier registration", path: "settings/carrier" }]);
  assert.deepEqual(helpFor(may("carrier_check"), {}, false), [], "only who opens the settings gets the link");
  assert.match(reasonFor(may("carrier_check"), {}, false), /The owner registers it in Settings/);
  assert.deepEqual(helpFor(may("no_domain"), {}, true)[0].path, "settings/integrations");
  assert.deepEqual(helpFor(may("no_consent"), {}, false).map(help => help.source), ["call", "form"]);
  assert.deepEqual(helpFor(may("not_holder"), { takeOver: true }, false)[0].act, "takeover");
  assert.deepEqual(helpFor(may("not_holder"), { askBack: true }, false)[0].act, "ask-back");
  assert.equal(reasonFor(may("not_holder"), { answeredBy: "Maya Chen" }, false), "Maya Chen answers this lead.");
  assert.match(reasonFor(may("email_off"), {}, true), /has not opened email to leads yet/);
  assert.match(reasonFor({ ...may("outside_hours"), opens_at: "2026-11-30T14:00:00Z" }, {}, false), /What you write now goes out Nov 30, \d\d:\d\d\./);
  assert.match(reasonFor({ ...may("outside_hours"), opens_at: new Date().toISOString() }, {}, false), /What you write now goes out at \d\d:\d\d\./);
  assert.equal(reasonFor(may("blocked"), {}, false), "From the server.", "what the server says, when it says it best");
  assert.deepEqual(["queued", "sent", "delivered", "failed", "bounced"].map(status => deliveryOf({ direction: "outgoing", status })), ["Sending…", "Sent", "Delivered", "Not delivered", "Not delivered: the address does not take mail"]);
  assert.equal(deliveryOf({ direction: "incoming", status: "received" }), "");
});

test("lead conversations join the Inbox, Mail and their counts, newest first, and end with the workspace", async t => {
  const { talk, seen } = await started(t);
  const user = { id: ME, name: "Lena Ortiz" };
  let state = remoteReducer(seedState(), { type: "REMOTE_START", role: "caller", remote: { user, people, organizationId: "o1" } });
  assert.deepEqual(visibleThreads(state), [], "none of the sample's");
  state = remoteReducer(state, { type: "CHAT_THREADS", threads: [{ id: "c1", chat: true, channel: "Team", latestAt: "2026-12-21T10:00:00Z", messages: [], unread: false }, { id: "c2", chat: true, channel: "Group", latestAt: "", messages: [], unread: false }] });
  state = remoteReducer(state, { type: "LEAD_THREADS", threads: seen.threads, status: seen.status, client: talk });
  assert.deepEqual(visibleThreads(state).map(thread => thread.id), [emailId(BAYWOOD), "c1", textId(ROSA), "c2"]);
  const counts = navCounts(state, ROLES.caller);
  assert.deepEqual([counts.inbox, counts.mail], [1, 1]);
  assert.equal(conversationPath(seen.threads.find(thread => thread.id === textId(ROSA))), "work/inbox?thread=" + textId(ROSA));
  const other = remoteReducer(state, { type: "REMOTE_START", role: "caller", remote: { user, people, organizationId: "o2" } });
  assert.deepEqual(visibleThreads(other), [], "the next agency shows nothing of the last one");
});

test("the phone service is asked at the addresses it answers", async () => {
  const sent = [];
  const phone = dialerClient(async (...ask) => (sent.push(ask), {}), () => "https://phone.example");
  await phone.textThreads("2026-12-29T10:00:00Z");
  await phone.textThread(ROSA);
  await phone.textAction(ROSA, "takeover");
  await phone.sendText(ROSA, "Hello", "2026-12-29T14:00:00Z");
  await phone.textConsent(ROSA, "form");
  await phone.answerOptOut("t1", false);
  await phone.strangerLead("s1", { name: "Rosa Vega" });
  await phone.strangerLead("s1", { leadId: ROSA });
  assert.deepEqual(sent.map(([method, path, body]) => [method, path, body]), [
    ["GET", "/api/v1/sms/threads?since=2026-12-29T10%3A00%3A00Z", undefined],
    ["GET", "/api/v1/sms/threads/" + ROSA, undefined],
    ["POST", "/api/v1/sms/threads/" + ROSA + "/takeover", {}],
    ["POST", "/api/v1/sms", { lead_id: ROSA, text: "Hello", send_at: "2026-12-29T14:00:00Z" }],
    ["POST", "/api/v1/sms/consent", { lead_id: ROSA, source: "form" }],
    ["POST", "/api/v1/sms/t1/opt-out", { opt_out: false }],
    ["POST", "/api/v1/sms/threads/s1/add-lead", { name: "Rosa Vega" }],
    ["POST", "/api/v1/sms/threads/s1/link-lead", { lead_id: ROSA }],
  ]);
});
