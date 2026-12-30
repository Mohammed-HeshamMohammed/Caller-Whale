import assert from "node:assert/strict";
import { test } from "node:test";
import { clientOf, clientPeople, dealTotals, inWords, linkChanges, noLeadsYet, partnersApart, shareChoices, workingClients } from "../src/clients.ts";
import { dealFromServer, taskFromServer } from "../src/remote/translate.ts";

const people = [
  { id: "o", name: "Olivia Owner", roles: ["owner"] },
  { id: "c", name: "Cleo Client", roles: ["client"] },
  { id: "d", name: "Dan Client", roles: ["client"] },
  { id: "e", name: "Eve Partner", roles: ["client"] },
  { id: "x", name: "No role yet", roles: [] },
];
const clients = [
  { id: "own", name: "Own business", own_business: true, members: [], team_ids: [] },
  { id: "acme", name: "Acme", members: [{ user_id: "c", main: true }, { user_id: "d", main: false }], team_ids: ["t1"] },
  { id: "old", name: "Old one", ended_at: "2026-01-01T00:00:00Z", members: [] },
];
const nobody = { client_id: null, shared_with_client: false, user_ids: [] };

test("the clients to choose from are the ones the agency works for now", () => {
  assert.deepEqual(workingClients(clients).map(item => item.id), ["acme"]);
  assert.deepEqual(clientPeople(people).map(person => person.id), ["c", "d", "e"], "only who joined as a client");
  assert.equal(clientOf(clients, "d")?.name, "Acme");
  assert.equal(clientOf(clients, "e"), undefined);
});

test("saving a client links and unlinks only what changed, what was taken away first", () => {
  assert.deepEqual(linkChanges(["a", "b"], ["b", "c"]), [{ id: "a", linked: false }, { id: "c", linked: true }]);
  assert.deepEqual(linkChanges(["a"], ["a"]), []);
});

test("the agency's own lead is shared one person at a time, a client's lead with everyone of that client", () => {
  assert.deepEqual(
    shareChoices({ ...nobody, user_ids: ["e"] }, clients, people).map(item => [item.userId, item.label, item.help, item.shared]),
    [["c", "Cleo Client", "Acme. Reads notes shared with the client.", false], ["d", "Dan Client", "Acme. Reads notes shared with the client.", false], ["e", "Eve Partner", "Partner, linked to no client. Reads notes shared with partners.", true]],
  );
  const theirs = { client_id: "acme", shared_with_client: true, user_ids: [] };
  assert.deepEqual(shareChoices(theirs, clients, people), [{ userId: "", label: "Acme", help: "Cleo Client and Dan Client", shared: true }]);
  // Someone else who already sees it keeps a switch, so it can be stopped.
  assert.deepEqual(shareChoices({ ...theirs, user_ids: ["e"] }, clients, people).map(item => item.label), ["Acme", "Eve Partner"]);
  assert.match(shareChoices({ ...nobody, client_id: "old" }, clients, people)[0].help, /Nobody has joined/);
  assert.deepEqual(shareChoices(nobody, clients, people.slice(0, 1)), [], "an agency without clients is asked nothing");
});

test("a lead is shared without setting up a client first, and nobody is called a partner until somebody is linked to one", () => {
  const none = clients.filter(item => item.own_business);
  assert.deepEqual(shareChoices(nobody, none, people).map(item => [item.label, item.help]), [["Cleo Client", ""], ["Dan Client", ""], ["Eve Partner", ""]]);
  assert.deepEqual([[], none, clients].map(partnersApart), [false, false, true]);
});

test("a deal's figures reach a client by themselves, and the totals count the open and the won", () => {
  const deal = dealFromServer({ id: "d", lead_id: "l", stage: "Offer sent", amount: "210000.00", close_date: "2027-02-01", shared_with_client: true });
  assert.deepEqual(deal, { id: "d", leadId: "l", stage: "Offer sent", amount: 210000, fee: 0, closeDate: "2027-02-01", shared: true });
  assert.deepEqual(dealTotals([deal, { stage: "Closed won", amount: 50000 }, { stage: "Closed lost", amount: 9 }]), { open: 1, open_value: 210000, won: 1, won_value: 50000 });
  assert.deepEqual(dealTotals([]), { open: 0, open_value: 0, won: 0, won_value: 0 });
  assert.deepEqual(shareChoices(nobody, clients, people).map(item => Boolean(item.partner)), [false, false, true], "a partner is not shown a deal");
});

test("an empty list says only what the person can do about it", () => {
  assert.doesNotMatch(noLeadsYet({ client: true, imports: false, edits: false }), /New lead|upload/i);
  assert.match(noLeadsYet({ imports: true, edits: true }), /upload a list/);
  assert.doesNotMatch(noLeadsYet({ edits: true }), /upload/);
  assert.equal(inWords(["Ann", "Bob", "Cara"]), "Ann, Bob and Cara");
  assert.equal(inWords(["Ann"]), "Ann");
});

test("a client is told no names at the agency, and nobody there is called a former member", () => {
  const task = { id: "t", title: "Walk through", lead_id: "l", assignee_id: "o", due_at: null, priority: "Normal", type: "Appointment", shared_external: true };
  assert.equal(taskFromServer(task, []).assignee, "Your project team");
  assert.equal(taskFromServer(task, [people[1]]).assignee, "Your project team");
  assert.equal(taskFromServer(task, people).assignee, "Olivia Owner");
  assert.equal(taskFromServer({ ...task, assignee_id: "gone" }, people).assignee, "Former member");
});
