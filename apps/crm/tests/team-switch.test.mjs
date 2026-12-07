import test from "node:test";
import assert from "node:assert/strict";
import { seedState } from "../src/data.ts";
import { visibleLeads } from "../src/model.ts";
import { remoteReducer, LOCAL_ONLY } from "../src/remote/session.ts";
import { activeTeam, hasTeamSwitch, myTeams, rememberTeam, rememberedTeam } from "../src/team-switch.ts";

// WEB-03 (D44, D78, D114, D180): the CRM's team switch for people in, or leading, several teams.
const start = (teamIds, team = "") =>
  remoteReducer(seedState(), {
    type: "REMOTE_START",
    role: "caller",
    team,
    remote: { user: { id: "u1", name: "Pat" }, capabilities: [], organization: "Agency", organizationId: "o1", teamIds, teams: [{ id: "t2", name: "Tampa" }, { id: "t1", name: "Orlando" }, { id: "t3", name: "Miami" }] },
  });
const withLeads = state => ({
  ...state,
  leads: [
    { id: "a", name: "Tampa lead", teamId: "t2", team: "Tampa" },
    { id: "b", name: "Orlando lead", teamId: "t1", team: "Orlando" },
    { id: "c", name: "No team", teamId: "", team: "" },
  ],
});

test("someone in one team sees no switch and every lead the server sent", () => {
  const state = withLeads(start(["t2"], "t2"));
  assert.equal(hasTeamSwitch(state), false);
  assert.equal(activeTeam(state), "");
  assert.equal(visibleLeads(state).length, 3);
});

test("in several teams: the switch lists them by name, and picking one narrows the leads to that team", () => {
  let state = withLeads(start(["t2", "t1"]));
  assert.deepEqual(myTeams(state).map(team => team.name), ["Orlando", "Tampa"]);
  assert.equal(hasTeamSwitch(state), true);
  assert.equal(visibleLeads(state).length, 3, "All my teams");
  state = remoteReducer(state, { type: "SET_TEAM", team: "t2" });
  assert.deepEqual(visibleLeads(state).map(lead => lead.id), ["a"]);
  state = remoteReducer(state, { type: "SET_TEAM", team: "" });
  assert.equal(visibleLeads(state).length, 3);
  assert.ok(LOCAL_ONLY.has("SET_TEAM"), "a choice of view is never sent to the server");
});

test("it opens on the last team used, and a remembered team the person left is ignored", () => {
  assert.equal(activeTeam(withLeads(start(["t2", "t1"], "t1"))), "t1");
  assert.equal(activeTeam(withLeads(start(["t2", "t1"], "t3"))), "");
  const box = new Map();
  const storage = { getItem: k => box.get(k) ?? null, setItem: (k, v) => box.set(k, v), removeItem: k => box.delete(k) };
  rememberTeam("u1", "o1", "t2", storage);
  assert.equal(rememberedTeam("u1", "o1", storage), "t2");
  assert.equal(rememberedTeam("u1", "o2", storage), "", "each agency has its own");
  rememberTeam("u1", "o1", "", storage);
  assert.equal(rememberedTeam("u1", "o1", storage), "");
});
