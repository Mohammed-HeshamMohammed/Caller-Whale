import test from "node:test";
import assert from "node:assert/strict";

const stored = new Map();
globalThis.window = { localStorage: { getItem: key => stored.get(key) ?? null, setItem: (key, value) => stored.set(key, value), removeItem: key => stored.delete(key) } };
globalThis.localStorage = globalThis.window.localStorage;
let answer;
const { api } = await import("../src/remote/api.ts");
api.goals = async () => answer;
const { canSetGoals, checkGoals, closeGoals, getGoals, loadGoals, needsGoal, openGoals, startGoals } = await import("../src/remote/goals.ts");

const owner = goals => ({ goals, people: [], can_set_agency: true, managed_team_ids: [] });
const caller = { goals: [], people: [], can_set_agency: false, managed_team_ids: [] };
const goal = { id: 1, metric: "dials", period: "day", target: 50 };

test("only someone who can set the agency's goal is asked, and only while there is none", () => {
  assert.equal(needsGoal(null), false);
  assert.equal(needsGoal(caller), false);
  assert.equal(needsGoal(owner([goal])), false);
  assert.equal(needsGoal(owner([])), true);
});

test("the pop-up opens once; after Later only the reminder stays, until a goal is saved", async () => {
  answer = owner([]);
  await startGoals("o1.u1");
  assert.equal(getGoals().editing, "first");
  closeGoals();
  assert.equal(getGoals().editing, "");
  assert.equal(needsGoal(getGoals().data), true);

  await startGoals("");
  assert.equal(getGoals().data, null);
  await startGoals("o1.u1");
  assert.equal(getGoals().editing, "", "it does not open by itself again");
  openGoals();
  assert.equal(getGoals().editing, "first", "the reminder opens it");

  answer = owner([goal]);
  await loadGoals();
  closeGoals();
  assert.equal(needsGoal(getGoals().data), false);
});

test("another workspace asks for itself, a caller is never asked, and a late answer is dropped", async () => {
  answer = owner([]);
  await startGoals("o2.u1");
  assert.equal(getGoals().editing, "first");
  answer = caller;
  await startGoals("o3.u1");
  assert.equal(getGoals().editing, "");

  let release;
  api.goals = () => new Promise(resolve => { release = resolve; });
  const left = startGoals("o4.u1");
  api.goals = async () => owner([goal]);
  await startGoals("o5.u1");
  release(owner([]));
  await left;
  assert.equal(getGoals().data.goals.length, 1);
  assert.equal(getGoals().editing, "");
});

test("checking goals shows progress once there is some; a team lead can set, a caller only looks", async () => {
  const person = goals => [{ user_id: "u1", team_id: "t1", goals }];
  assert.equal(canSetGoals({ ...caller, people: person([]) }), false);
  assert.equal(canSetGoals({ ...caller, people: person([]), managed_team_ids: ["t1"] }), true);
  api.goals = async () => ({ ...caller, goals: [goal], people: person([{ ...goal, value: 12 }]) });
  await startGoals("o6.u1");
  checkGoals();
  assert.equal(getGoals().editing, "view");
  closeGoals();
  assert.equal(getGoals().editing, "");
  api.goals = async () => owner([]);
  await startGoals("o7.u1");
  closeGoals();
  checkGoals();
  assert.equal(getGoals().editing, "first", "nothing to show yet: it asks for the first goal");
});
