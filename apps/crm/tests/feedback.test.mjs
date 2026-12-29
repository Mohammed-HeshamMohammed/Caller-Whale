import assert from "node:assert/strict";
import test from "node:test";
import { pageOf } from "../src/remote/feedback.ts";

test("feedback names the page, never the lead or what was searched for", () => {
  assert.equal(pageOf("#/work/leads/5f0c1c1e-1111-4222-8333-444455556666"), "/crm/work/leads");
  assert.equal(pageOf("#/work/leads?q=Sarah%20Johnson"), "/crm/work/leads");
  assert.equal(pageOf("#work/messages/chat-9/8132746610"), "/crm/work/messages");
  assert.equal(pageOf(""), "/crm/");
});
