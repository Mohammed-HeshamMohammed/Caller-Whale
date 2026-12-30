// Team chats from the messaging service, shaped for the Inbox: who said what, replies, reactions, polls, and what the person sends.
import assert from "node:assert/strict";
import { test } from "node:test";
import { capability, navCounts, noteSeenBy, visibleThreads } from "../src/model.ts";
import { ROLES, seedState } from "../src/data.ts";
import { isTeam, Messaging, mentionedIds, toThread } from "../src/remote/messaging.ts";
import { remoteReducer } from "../src/remote/session.ts";

const ME = "11111111-1111-4111-8111-111111111111";
const MAYA = "22222222-2222-4222-8222-222222222222";
const ALEX = "33333333-3333-4333-8333-333333333333";
const people = [{ id: ME, name: "Lena Ortiz" }, { id: MAYA, name: "Maya Chen" }, { id: ALEX, name: "Alex Rivera" }];
const NOW = new Date("2026-11-14T15:00:00");

const message = (seq, sender, body, more = {}) => ({
  id: "m" + seq, conversation_id: "c1", seq, sender_id: sender, kind: "text", body, reply_to: null, mentions: [],
  created_at: "2026-11-14T10:0" + seq + ":00", edited_at: null, deleted: false, reactions: [], poll: null, ...more,
});
const conversation = (more = {}) => ({
  id: "c1", kind: "direct", title: "", last_seq: 0, last_read_seq: 0, unread: 0, archived: false, muted: false,
  members: [{ user_id: ME, role: "member" }, { user_id: MAYA, role: "member" }], last_message: null, last_message_at: null, ...more,
});

test("a direct chat is titled with the other person and says who wrote each message", () => {
  const thread = toThread(conversation({ unread: 1 }), [message(1, ME, "Offer sent"), message(2, MAYA, "Great", { reply_to: "m1" })], people, ME, NOW);
  assert.equal(thread.title, "Maya Chen");
  assert.equal(thread.channel, "Team");
  assert.equal(thread.chat, true);
  assert.equal(thread.unread, true);
  assert.equal(thread.preview, "Great");
  assert.deepEqual(thread.messages.map(item => [item.from, item.incoming, item.text]), [["Lena Ortiz", false, "Offer sent"], ["Maya Chen", true, "Great"]]);
  assert.equal(thread.messages[1].replyTo, 0, "a reply points at the message it answers");
  assert.equal(thread.messages[0].at, "10:01");
});

test("a group keeps its name and members; reactions and votes are shown by name", () => {
  const group = conversation({ kind: "group", title: "Closers", members: [{ user_id: ME, role: "owner" }, { user_id: MAYA, role: "member" }, { user_id: ALEX, role: "member" }] });
  const poll = message(2, MAYA, "When?", { kind: "poll", poll: { question: "When?", options: ["Morning", "Afternoon"], votes: [{ user_id: ME, option: 1 }, { user_id: ALEX, option: 1 }] } });
  const reacted = message(1, ALEX, "Signed", { reactions: [{ emoji: "🎉", user_id: ME }, { emoji: "🎉", user_id: MAYA }] });
  const thread = toThread(group, [reacted, poll, message(3, ME, "added", { kind: "system", mentions: [ALEX] }), message(4, ALEX, "", { deleted: true })], people, ME, NOW);
  assert.equal(thread.channel, "Group");
  assert.equal(thread.title, "Closers");
  assert.deepEqual(thread.members, ["Lena Ortiz", "Maya Chen", "Alex Rivera"]);
  assert.deepEqual(thread.messages[0].reactions, { "🎉": ["Lena Ortiz", "Maya Chen"] });
  assert.deepEqual(thread.messages[1].poll.options, [{ text: "Morning", votes: [] }, { text: "Afternoon", votes: ["Lena Ortiz", "Alex Rivera"] }]);
  assert.equal(thread.messages[2].text, "Lena Ortiz added Alex Rivera");
  assert.equal(thread.messages[3].text, "Message deleted");
});

test("someone who has left the workspace still has their messages, without a name", () => {
  const thread = toThread(conversation(), [message(1, "99999999-9999-4999-8999-999999999999", "old")], people, ME, NOW);
  assert.equal(thread.messages[0].from, "Former member");
});

test("@names in a message become the people mentioned", () => {
  assert.deepEqual(mentionedIds("Thanks @Maya Chen, see @Alex Rivera", people), [MAYA, ALEX]);
  assert.deepEqual(mentionedIds("no one here", people), []);
});

/** A stand-in for the service: one direct chat, holding whatever is sent to it. */
function service({ refuseSend = false } = {}) {
  const held = [message(1, MAYA, "Hello")];
  const calls = [];
  const ask = async (method, path, body) => {
    calls.push(method + " " + path.replace("/api/v1/messaging", ""));
    if (path.endsWith("/conversations") && method === "GET") return { conversations: [conversation({ last_seq: held.at(-1).seq, unread: 1, last_message: held.at(-1) })] };
    if (path.includes("/messages") && method === "GET") {
      const after = Number(new URL("http://x" + path).searchParams.get("after") || 0);
      return { messages: held.filter(item => item.seq > after) };
    }
    if (path.endsWith("/messages") && method === "POST") {
      if (refuseSend) throw new Error("The server cannot be reached");
      const saved = message(held.length + 1, ME, body.body, { id: body.id, reply_to: body.reply_to || null, mentions: body.mentions || [] });
      held.push(saved);
      return { message: saved };
    }
    if (path.includes("/reactions/")) {
      const target = held.find(item => path.includes(item.id));
      target.reactions = method === "PUT" ? [...target.reactions, { emoji: "👍", user_id: ME }] : target.reactions.filter(item => item.user_id !== ME);
      return { message: target };
    }
    return {};
  };
  return { ask, calls, held };
}

const client = (fake, seen, errors = []) => new Messaging({ base: "http://messaging", me: ME, people, ask: fake.ask, live: false, interval: 3_600_000, onThreads: threads => seen.push(threads), onError: error => errors.push(error) });

test("a sent message shows at once, is saved once, and then is the server's own", async () => {
  const fake = service();
  const seen = [];
  const chat = client(fake, seen);
  await chat.start();
  assert.equal(seen.at(-1)[0].messages.length, 1);

  const sending = chat.send("c1", "  On my way @Maya Chen ", { replyTo: 0 });
  const optimistic = seen.at(-1)[0];
  assert.deepEqual([optimistic.messages.length, optimistic.messages[1].text, optimistic.messages[1].at, optimistic.preview], [2, "On my way @Maya Chen", "Sending…", "On my way @Maya Chen"]);
  await sending;
  chat.stop();

  const settled = seen.at(-1)[0];
  assert.equal(settled.messages.length, 2, "the message is there once, not twice");
  assert.equal(settled.messages[1].replyTo, 0);
  assert.equal(fake.held[1].reply_to, "m1");
  assert.deepEqual(fake.held[1].mentions, [MAYA]);
  // Catching up asks only for what came after the last message held.
  assert.ok(fake.calls.includes("GET /conversations/c1/messages?after=1"), fake.calls.join("\n"));
});

test("a message the server refuses stays on screen marked not sent, and the person is told", async () => {
  const fake = service({ refuseSend: true });
  const seen = [];
  const errors = [];
  const chat = client(fake, seen, errors);
  await chat.start();
  await chat.send("c1", "Are you there?");
  chat.stop();
  const last = seen.at(-1)[0].messages.at(-1);
  assert.deepEqual([last.text, last.draft, last.at, last.problem], ["Are you there?", true, "", "The server cannot be reached"]);
  assert.deepEqual(errors, ["The server cannot be reached"]);
});

test("a reaction is given, and taken back when given again", async () => {
  const fake = service();
  const seen = [];
  const chat = client(fake, seen);
  await chat.start();
  await chat.react("c1", 0, "👍");
  assert.deepEqual(seen.at(-1)[0].messages[0].reactions, { "👍": ["Lena Ortiz"] });
  await chat.react("c1", 0, "👍");
  chat.stop();
  assert.equal(seen.at(-1)[0].messages[0].reactions, undefined);
  assert.ok(fake.calls.some(call => call.startsWith("DELETE /messages/m1/reactions/")));
});

test("marking unread is this device's reminder until the conversation is opened again", async () => {
  const fake = service();
  const seen = [];
  const chat = client(fake, seen);
  await chat.start();
  fake.ask = null;
  chat.markUnread("c1");
  assert.equal(seen.at(-1)[0].unread, true);
  assert.equal(chat.has("c1"), true);
  assert.equal(chat.has("other"), false);
  chat.stop();
});

test("a team's chat and the announcements carry their own name, never a teammate's", () => {
  for (const [kind, title] of [["team", "Tampa"], ["announcements", "Announcements"]]) {
    const thread = toThread(conversation({ kind, title }), [], people, ME, NOW);
    assert.deepEqual([thread.channel, thread.title, thread.preview], ["Group", title, "No messages yet"]);
  }
});

const TAYLOR = "44444444-4444-4444-8444-444444444444", ACME = "55555555-5555-4555-8555-555555555555";
const withClient = (more = {}) => conversation({
  id: "k1", kind: "client", title: "Client", client_id: ACME, last_seq: 2, unread: 1, names: { [MAYA]: "Maya Chen", [TAYLOR]: "Taylor Reed", [ALEX]: "Alex Rivera" },
  members: [{ user_id: MAYA, role: "member" }, { user_id: TAYLOR, role: "member" }], ...more,
});
const said = [message(1, ALEX, "Your calls start Monday", { conversation_id: "k1" }), message(2, TAYLOR, "Thank you", { conversation_id: "k1" })];

test("a client's conversation has the client's name for the agency and the agency's for the client", () => {
  const forAgency = toThread(withClient(), said, [...people, { id: TAYLOR, name: "Taylor Reed", roles: ["client"] }], MAYA, NOW, { clientName: "Acme Homes" });
  assert.deepEqual([forAgency.channel, forAgency.title, forAgency.members], ["Partner", "Acme Homes", ["Maya Chen", "Taylor Reed"]]);
  assert.equal(toThread(withClient(), said, [], MAYA, NOW).title, "Client", "until the clients' names are known");
  const forClient = toThread(withClient(), said, [{ id: TAYLOR, name: "Taylor Reed" }], TAYLOR, NOW, { agency: "Harbor Homes" });
  assert.deepEqual([forClient.title, forClient.members], ["Harbor Homes", ["Maya Chen", "Taylor Reed"]]);
  assert.deepEqual(forClient.messages.map(item => [item.from, item.incoming]), [["Alex Rivera", true], ["Taylor Reed", false]], "someone taken out keeps their name beside what they wrote");
  const unnamed = toThread(withClient({ names: {} }), said, [{ id: TAYLOR, name: "Taylor Reed" }], TAYLOR, NOW, { agency: "Harbor Homes" });
  assert.equal(unnamed.messages[0].from, "Someone at Harbor Homes");
  const added = toThread(withClient({ names: { [MAYA]: "Maya Chen" } }), [message(1, MAYA, "", { conversation_id: "k1", kind: "system", body: "added", mentions: [ALEX] })], [], TAYLOR, NOW, { agency: "Harbor Homes" });
  assert.match(JSON.stringify(added.messages[0]), /Maya Chen added someone at Harbor Homes/);
});

/** The service as one side of a client's conversation sees it: `answer` is what GET /conversations does. */
function partner(answer, options = {}) {
  const calls = [], seen = [];
  const ask = async (method, path, body) => {
    calls.push([method, path.replace("/api/v1/messaging", ""), body]);
    if (path.endsWith("/conversations")) return answer();
    if (path.endsWith("/members") && options.refuse) throw new Error(options.refuse);
    if (path.includes("/messages") && method === "GET") return { messages: said };
    return {};
  };
  const chat = new Messaging({ base: "http://messaging", me: TAYLOR, people: [{ id: TAYLOR, name: "Taylor Reed" }], ask, live: false, interval: 3_600_000, onThreads: (threads, status) => seen.push({ threads, status }), ...options });
  return { chat, calls, seen, last: () => seen.at(-1) };
}

test("a client's person has their one conversation, and writes in it", async t => {
  const { chat, calls, last } = partner(async () => ({ conversations: [withClient()] }), { agency: "Harbor Homes" });
  t.after(() => chat.stop());
  await chat.start();
  assert.deepEqual([last().status, last().threads.map(thread => [thread.title, thread.unread])], ["ready", [["Harbor Homes", true]]]);
  await chat.send("k1", "When do we talk?");
  assert.deepEqual(calls.find(([method, path]) => method === "POST" && path === "/conversations/k1/messages")[2].body, "When do we talk?");

  // In the app: it is in their Inbox and counted, they may write, and nothing of the sample's is beside it.
  let state = remoteReducer(seedState(), { type: "REMOTE_START", role: "client", remote: { user: { id: TAYLOR, name: "Taylor Reed" }, people: [], organization: "Harbor Homes", organizationId: "o1", capabilities: ["publicComment"] } });
  assert.deepEqual([visibleThreads(state), state.chatStatus], [[], ""]);
  state = remoteReducer(state, { type: "CHAT_THREADS", ...last() });
  assert.deepEqual([visibleThreads(state).map(thread => thread.id), state.chatStatus, navCounts(state, ROLES.client).inbox], [["k1"], "ready", 1]);
  assert.deepEqual([capability(state, "publicComment"), capability(state, "message")], [true, false]);
});

test("without a conversation the page knows why: not opened yet, not for this person, or no answer", async t => {
  const none = partner(async () => ({ conversations: [] }));
  await none.chat.start();
  none.chat.stop();
  assert.deepEqual(none.seen.map(item => item.status), ["loading", "ready"]);

  let asked = 0;
  const refused = partner(async () => { asked++; throw Object.assign(new Error("Your role cannot use conversations in this workspace."), { status: 403 }); }, { interval: 2 });
  t.after(() => refused.chat.stop());
  await refused.chat.start();
  await new Promise(resolve => setTimeout(resolve, 20));
  assert.deepEqual([refused.last().status, asked], ["refused", 1], "a partner is not asked for again and again");

  let up = false;
  const late = partner(async () => { if (!up) throw Object.assign(new Error("down"), { status: 0 }); return { conversations: [withClient()] }; }, { interval: 2 });
  t.after(() => late.chat.stop());
  await late.chat.start();
  assert.equal(late.last().status, "error");
  let state = remoteReducer(seedState(), { type: "REMOTE_START", role: "caller", remote: { user: { id: TAYLOR, name: "Taylor Reed" }, people: [], organizationId: "o1" } });
  state = remoteReducer(state, { type: "CHAT_THREADS", ...late.last() });
  assert.equal(Boolean(state.chatOn), false, "no direct chats or groups are offered while the service does not answer");
  up = true;
  for (let i = 0; i < 100 && late.last().status !== "ready"; i++) await new Promise(resolve => setTimeout(resolve, 2));
  assert.deepEqual([late.last().status, late.last().threads.length], ["ready", 1], "it comes by itself once the service answers");
});

test("the agency reads which client it is, and the owner chooses who takes part", async t => {
  let asked = 0;
  const { chat, calls, last } = partner(async () => ({ conversations: [withClient()] }), { me: MAYA, people, clients: async () => (asked++, [{ id: ACME, name: "Acme Homes" }]) });
  t.after(() => chat.stop());
  await chat.start();
  await chat.refresh();
  assert.deepEqual([last().threads[0].title, last().threads[0].memberIds, asked], ["Acme Homes", [MAYA, TAYLOR], 1]);
  assert.equal(await chat.setMembers("k1", [ALEX], []), "");
  assert.deepEqual(calls.find(([, path]) => path.endsWith("/members"))[2], { add: [ALEX], remove: [] });
  const no = partner(async () => ({ conversations: [withClient()] }), { refuse: "Only the owner and admins choose who is in a client's conversation." });
  t.after(() => no.chat.stop());
  await no.chat.start();
  assert.match(await no.chat.setMembers("k1", [ALEX], []), /Only the owner and admins/);

  assert.deepEqual([{ roles: ["client"] }, { roles: ["caller"] }, { roles: ["client", "caller"] }, {}].map(isTeam), [false, true, true, true], "a client's people are not offered for direct chats and groups");
});

test("a note says who outside the agency reads it: the client and the partners have a thread each (D255)", () => {
  const agency = { remote: {}, role: "owner" };
  assert.deepEqual(["shared", "partner", "internal", undefined].map(seen => noteSeenBy(agency, seen)), ["Shared with the client", "Shared with partners", "Internal", "Internal"]);
  assert.deepEqual([noteSeenBy({ ...agency, role: "client" }, "partner"), noteSeenBy({ role: "caller" }, "shared")], ["Shared", "Shared with partner"]);
});
