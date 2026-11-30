import assert from "node:assert/strict";
import test from "node:test";
import { areaCodes, parseViews, toClock, toMinutes, withView } from "../src/staff-tools.ts";
import { helpArticles, withWritten } from "../src/content/help.ts";

test("times of day go to minutes and back", () => {
  for (const clock of ["00:00", "08:05", "20:00", "23:59"]) assert.equal(toClock(toMinutes(clock)), clock);
});

test("area codes are read however they are written, each once", () => {
  assert.deepEqual(areaCodes("305, 786\n954;305"), ["305", "786", "954"]);
  assert.deepEqual(areaCodes("none"), []);
});

test("saved views: a broken value counts as none, the same name is replaced", () => {
  for (const raw of [null, "", "{", "{}", '[1, {"name": 2}]']) assert.deepEqual(parseViews(raw), []);
  const one = withView([], { name: "Late", value: { query: "a" } });
  assert.deepEqual(withView(one, { name: "Late", value: { query: "b" } }), [{ name: "Late", value: { query: "b" } }]);
});

test("written help articles replace, hide or join the built-in ones", () => {
  const written = (slug, hidden = false) => ({ slug, topic: "Calls", title: "Written", body: "One.\n\nTwo.", hidden });
  const all = withWritten([written("call"), written("text", true), written("brand-new"), written("draft", true)]);
  assert.deepEqual(all.find(article => article.slug === "call").body, ["One.", "Two."]);
  assert.ok(!all.some(article => article.slug === "text" || article.slug === "draft"));
  assert.equal(all.filter(article => article.title === "Written").length, 2);
  assert.equal(all.length, helpArticles.length);
  assert.deepEqual(withWritten([]), helpArticles);
});
