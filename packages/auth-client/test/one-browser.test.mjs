// One sign-in for callerwhale.com and app.callerwhale.com: what each site does with the service's answer.
import { test } from "node:test";
import assert from "node:assert/strict";
import { createAuth } from "../auth-client.js";

const FRESH = "callerwhale.auth.fresh", LEFT = "callerwhale.auth.left", REFRESH = "callerwhale.auth.refresh";
const tokens = (access, refresh, more = {}) => ({ access_token: access, refresh_token: refresh, expires_in: 900, ...more });

function site(answers, { stored = {}, ...options } = {}) {
  const map = new Map(Object.entries(stored));
  const storage = { getItem: key => map.get(key) ?? null, setItem: (key, value) => map.set(key, value), removeItem: key => map.delete(key) };
  const calls = [];
  const fetchImpl = async (url, init) => {
    const path = new URL(url).pathname;
    const entry = { path, body: init.body ? JSON.parse(init.body) : undefined, token: init.headers.Authorization, credentials: init.credentials };
    calls.push(entry);
    let answer = answers[path];
    if (typeof answer === "function") answer = await answer(entry);
    if (answer instanceof Error) throw answer;
    const { status = 200, body = answer } = answer?.status ? answer : {};
    return { ok: status < 400, status, text: async () => JSON.stringify(body) };
  };
  let changes = 0;
  const auth = createAuth({ base: "http://auth.example", storage, tabStorage: null, fetchImpl, oneBrowser: true, wait: () => new Promise(() => {}), onChange: () => changes++, ...options });
  return { auth, map, calls, changes: () => changes };
}

test("nobody signed in here: signed in as the person of the other site", async () => {
  const { auth, map, calls, changes } = site({ "/v1/sessions/browser": { state: "joined", ...tokens("A", "R") } });
  assert.equal(await auth.shareSignIn(), "joined");
  assert.equal(await auth.accessToken(), "A");
  assert.equal(map.get(REFRESH), "R");
  assert.equal(changes(), 1);
  assert.deepEqual(calls, [{ path: "/v1/sessions/browser", body: { fresh: false }, token: undefined, credentials: "include" }]);
});

test("only that one request carries the cookie", async () => {
  const { auth, calls } = site({ "/v1/sessions/browser": { state: "kept" }, "/v1/sessions": tokens("A", "R"), "/v1/me": { id: "u" } });
  await auth.signIn("s@example.com", "pw");
  await auth.me();
  assert.deepEqual(calls.filter(call => call.credentials).map(call => call.path), ["/v1/sessions/browser"]);
});

test("a new sign-in tells the service it is the newest; a page opened later does not", async () => {
  const { auth, map, calls } = site({ "/v1/sessions/browser": { state: "kept" }, "/v1/sessions": tokens("A", "R") });
  await auth.signIn("s@example.com", "pw");
  await auth.shareSignIn({ again: true });
  const asked = calls.filter(call => call.path === "/v1/sessions/browser");
  assert.deepEqual(asked.map(call => call.body.fresh), [true, false]);
  assert.equal(asked[0].token, "Bearer A");
  assert.equal(map.has(FRESH), false);
});

test("a new sign-in the service has not heard of is told by the next page", async () => {
  const first = site({ "/v1/sessions/browser": new TypeError("down"), "/v1/sessions": tokens("A", "R") });
  await first.auth.signIn("s@example.com", "pw");
  await first.auth.shareSignIn({ again: true }).catch(() => {});
  assert.equal(first.map.get(FRESH), "1");
  const next = site({ "/v1/sessions/refresh": tokens("A2", "R2"), "/v1/sessions/browser": { state: "kept" } }, { stored: Object.fromEntries(first.map) });
  await next.auth.shareSignIn();
  assert.equal(next.calls.at(-1).body.fresh, true);
});

test("signed out on the other site: signed out here", async () => {
  const { auth, map } = site({ "/v1/sessions": tokens("A", "R"), "/v1/sessions/browser": call => ({ state: call.body.fresh ? "kept" : "none" }) });
  await auth.signIn("s@example.com", "pw");
  assert.equal(await auth.shareSignIn({ again: true }), "none");
  assert.equal(auth.signedIn(), false);
  assert.equal(map.has(REFRESH), false);
});

test("somebody else signed in on the other site: this site follows, also when its own sign-in is refused", async () => {
  const { auth } = site({ "/v1/sessions/refresh": { status: 401, body: { code: "unauthenticated" } }, "/v1/sessions/browser": { state: "joined", ...tokens("B", "RB") } }, { stored: { [REFRESH]: "old" } });
  assert.equal(await auth.shareSignIn(), "joined");
  assert.equal(await auth.accessToken(), "B");
});

test("the service cannot be reached: the sign-in here stays as it is", async () => {
  const { auth } = site({ "/v1/sessions": tokens("A", "R"), "/v1/sessions/browser": new TypeError("down") });
  await auth.signIn("s@example.com", "pw");
  await assert.rejects(auth.shareSignIn({ again: true }));
  assert.equal(await auth.accessToken(), "A");
});

test("after a failure, coming back to the page does not ask again for ten minutes", async () => {
  let clock = 0;
  const { auth, calls } = site({ "/v1/sessions/browser": new TypeError("down") }, { now: () => clock });
  await assert.rejects(auth.shareSignIn());
  clock = 5 * 60_000;
  assert.equal(await auth.shareSignIn(), "skipped");
  clock = 11 * 60_000;
  await assert.rejects(auth.shareSignIn());
  assert.equal(calls.length, 2);
});

test("an answer that comes after the person signed in here is not used", async () => {
  let answer;
  const { auth } = site({ "/v1/sessions": tokens("mine", "R"), "/v1/sessions/browser": call => (call.body.fresh ? { state: "kept" } : new Promise(resolve => { answer = resolve; })) });
  const asked = auth.shareSignIn();
  await new Promise(resolve => setTimeout(resolve, 5));
  await auth.signIn("s@example.com", "pw");
  answer({ state: "joined", ...tokens("other", "RO") });
  assert.equal(await asked, "skipped");
  assert.equal(await auth.accessToken(), "mine");
});

test("a sign-out that did not reach the service is sent again before this site asks who is signed in", async () => {
  const first = site({ "/v1/sessions": tokens("A", "R"), "/v1/sessions/browser": { state: "kept" }, "/v1/sessions/sign-out": new TypeError("down") });
  await first.auth.signIn("s@example.com", "pw");
  await first.auth.signOut();
  assert.equal(first.map.get(LEFT), "R");
  const next = site({ "/v1/sessions/sign-out": { ok: true }, "/v1/sessions/browser": { state: "none" } }, { stored: Object.fromEntries(first.map) });
  assert.equal(await next.auth.shareSignIn(), "none");
  assert.deepEqual(next.calls.map(call => call.path), ["/v1/sessions/sign-out", "/v1/sessions/browser"]);
  assert.deepEqual(next.calls[0].body, { refresh_token: "R" });
  assert.equal(next.map.has(LEFT), false);
});

test("asked at most every 15 seconds, never during a call, and never by the desktop app", async () => {
  let clock = 0, talking = false;
  const { auth, calls } = site({ "/v1/sessions/browser": { state: "none" } }, { now: () => clock, onCall: () => talking });
  await auth.shareSignIn();
  assert.equal(await auth.shareSignIn(), "skipped");
  clock = 16_000;
  talking = true;
  assert.equal(await auth.shareSignIn(), "skipped");
  talking = false;
  await auth.shareSignIn();
  assert.equal(calls.length, 2);
  const desktop = site({}, { oneBrowser: false });
  assert.equal(await desktop.auth.shareSignIn({ again: true }), "skipped");
  assert.equal(desktop.calls.length, 0);
});
