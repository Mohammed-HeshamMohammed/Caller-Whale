import assert from "node:assert/strict";
import { test } from "node:test";
import { answersInWords, formProblem, missingAnswers, newQuestion, shownAnswers, shownQuestions } from "../src/handoff-form.ts";

const form = [
  { id: "why", kind: "text", label: "Why sell?", required: true, long: true },
  { id: "when", kind: "choice", label: "How soon?", required: true, options: ["Now", "3 months", "Later"] },
  { id: "mortgage", kind: "yesno", label: "Is there a mortgage?", required: false },
  { id: "left", kind: "text", label: "How much is left?", required: true, show_if: { question: "mortgage", answer: "yes" } },
];

test("a question shows only after its answer, and a hidden one is never required", () => {
  assert.deepEqual(shownQuestions(form, { mortgage: "no" }).map(q => q.id), ["why", "when", "mortgage"]);
  assert.deepEqual(missingAnswers(form, { mortgage: "no" }), ["Why sell?", "How soon?"]);
  assert.deepEqual(missingAnswers(form, { why: "Moving", when: ["Now"], mortgage: "yes" }), ["How much is left?"]);
  assert.deepEqual(missingAnswers(form, { why: "Moving", when: ["Now"], mortgage: "yes", left: "90,000" }), []);
});

test("the answers read as lines, and hidden answers are dropped", () => {
  const answers = { why: "Moving", when: ["Now"], mortgage: "no", left: "90,000" };
  assert.equal(answersInWords(form, answers), "Why sell?: Moving\nHow soon?: Now\nIs there a mortgage?: No");
  assert.deepEqual(Object.keys(shownAnswers(form, answers)), ["why", "when", "mortgage"]);
});

test("a form is checked like the server does", () => {
  assert.equal(formProblem(form), "");
  assert.match(formProblem([{ ...newQuestion("text"), label: "" }]), /needs its words/);
  assert.match(formProblem([{ ...newQuestion("choice"), label: "Pick", options: ["A", ""] }]), /2 to 20 choices/);
  assert.match(formProblem([{ id: "a", kind: "text", label: "One", required: false }, { id: "b", kind: "text", label: "Two", required: false, show_if: { question: "a", answer: "x" } }]), /can only depend/);
  assert.notEqual(newQuestion("yesno", ["q1"]).id, "q1");
});
