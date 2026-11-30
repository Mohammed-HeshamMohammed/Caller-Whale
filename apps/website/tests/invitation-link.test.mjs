import assert from "node:assert/strict";
import test from "node:test";

// The tab's session storage, as the browser keeps it.
const kept = new Map();
globalThis.window = { sessionStorage: { getItem: key => kept.get(key) ?? null, setItem: (key, value) => kept.set(key, String(value)), removeItem: key => kept.delete(key) } };
const { linkSlug, noteAccepted, openedInvitationLink, rememberInvitationLink, takeAccepted, waitingInvitationLink } = await import("../src/invitation-link.ts");

test("an opened invitation link is remembered until it is accepted, and what it gave is said once", () => {
  assert.equal(waitingInvitationLink(), false);
  assert.equal(openedInvitationLink("a"), false);
  rememberInvitationLink("a");
  assert.equal(waitingInvitationLink(), true);
  assert.equal(openedInvitationLink("a"), true);
  assert.equal(openedInvitationLink("b"), false, "only the invitation whose link was opened");
  assert.equal(openedInvitationLink(""), false);
  noteAccepted("You're in Blue Door Homes as Caller.");
  assert.equal(waitingInvitationLink(), false, "accepted, so no longer waiting");
  assert.equal(takeAccepted(), "You're in Blue Door Homes as Caller.");
  assert.equal(takeAccepted(), "", "said once");
});

test("without session storage nothing is remembered and nothing breaks", () => {
  const before = globalThis.window.sessionStorage;
  globalThis.window.sessionStorage = { getItem() { throw new Error("blocked"); }, setItem() { throw new Error("blocked"); }, removeItem() { throw new Error("blocked"); } };
  rememberInvitationLink("a");
  assert.equal(openedInvitationLink("a"), false);
  assert.equal(takeAccepted(), "");
  globalThis.window.sessionStorage = before;
});

test("a link name is made as the server makes it", () => {
  assert.equal(linkSlug("Rana the smartest"), "rana-the-smartest");
  assert.equal(linkSlug("  Rana  the--Smartest! "), "rana-the-smartest");
  assert.equal(linkSlug("team #2"), "team-2");
  assert.equal(linkSlug("Ünïcode ok"), "n-code-ok");
  assert.equal(linkSlug("!!"), "");
  assert.ok(linkSlug("a".repeat(60)).length <= 40);
});
