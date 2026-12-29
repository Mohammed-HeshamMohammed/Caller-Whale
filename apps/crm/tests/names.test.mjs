// Two people of the same name in one agency: every screen goes by the name, so each has one of their own (D187).
import test from "node:test";
import assert from "node:assert/strict";
import { distinctPeople, knownAs, withKnownNames } from "../src/remote/names.ts";
import { idOf, leadFromServer, taskFromServer } from "../src/remote/translate.ts";

const people = [
  { id: "00000000-0000-4000-8000-00000000aaaa", name: "Sam Reed", tag: "K7QP" },
  { id: "00000000-0000-4000-8000-00000000bbbb", name: "sam reed ", tag: "" },
  { id: "00000000-0000-4000-8000-00000000cccc", name: "Maya Chen", tag: "M2XY" },
];

test("only people who share a name carry a tag", () => {
  const directory = distinctPeople(people);
  assert.deepEqual(directory.map(person => person.name), ["Sam Reed #K7QP", "sam reed #BBBB", "Maya Chen"]);
  assert.equal(knownAs(people[0].id, "Sam Reed"), "Sam Reed #K7QP");
  assert.equal(knownAs(people[2].id, "Maya Chen"), "Maya Chen");
  assert.equal(knownAs(null, "Someone"), "Someone");
  assert.deepEqual(withKnownNames([{ user_id: people[1].id, name: "sam reed" }, { user_id: people[2].id, name: "Maya Chen" }]).map(person => person.name), ["sam reed #BBBB", "Maya Chen"]);
});

test("their leads, tasks, calls and notes stay with the right one, and a change goes to the right one", () => {
  const directory = distinctPeople(people);
  const lead = { id: "l1", name: "Lead", version: 1, stage: "New", assignee_id: people[1].id, created_at: "2026-12-29T10:00:00Z", updated_at: "2026-12-29T10:00:00Z" };
  const calls = [{ id: "c1", lead_id: "l1", agent_id: people[1].id, agent_label: "sam reed", outcome: "Reached", occurred_at: "2026-12-29T10:00:00Z" }];
  const notes = [{ id: "n1", lead_id: "l1", author_id: people[0].id, author_label: "Sam Reed", body: "Hi", occurred_at: "2026-12-29T10:00:00Z" }];
  const shown = leadFromServer(lead, { directory, calls, notes });
  assert.equal(shown.assignee, "sam reed #BBBB");
  assert.equal(shown.calls[0].agent, shown.assignee);
  assert.equal(shown.notes[0].actor, "Sam Reed #K7QP");
  assert.equal(taskFromServer({ id: "t1", title: "Call", assignee_id: people[0].id }, directory).assignee, "Sam Reed #K7QP");
  for (const person of directory) assert.equal(idOf(directory, person.name), person.id);
});

test("names alone, and nobody is tagged once the names differ", () => {
  assert.deepEqual(distinctPeople([people[0], people[2]]).map(person => person.name), ["Sam Reed", "Maya Chen"]);
  assert.equal(knownAs(people[0].id, "Sam Reed"), "Sam Reed");
});
