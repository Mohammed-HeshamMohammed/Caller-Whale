// The bell shows what the notification service and the phone service told this person, and takes off what was read.
import test from "node:test";
import assert from "node:assert/strict";
import { getNotices, loadNotices, noticeApi, readAllNotices, readNotice, startNotices } from "../src/remote/notices.ts";
import { phoneApi } from "../src/remote/phone.ts";

globalThis.document ??= Object.assign(new EventTarget(), { visibilityState: "hidden" });

const served = {
  notifications: [
    { id: 7, text: "3 new leads came in from the form Website.", link: "work/leads?assignee=Unassigned", updated_at: "2026-12-29T10:00:00Z" },
    { id: 5, text: "The plan payment did not go through.", link: "settings/billing", updated_at: "2026-12-29T08:00:00Z" },
  ],
  unread: { total: 60 },
};
const alerts = { alerts: [{ id: "a1", lead_id: "lead-1", kind: "unanswered", created_at: "2026-12-29T09:00:00Z" }, { id: "a2", lead_id: "lead-2", kind: "something-new", created_at: "2026-12-29T09:30:00Z" }] };

test("both lists are shown newest first, and one is read at a time or all at once", async () => {
  const asked = [];
  noticeApi.list = async () => served;
  noticeApi.read = async which => void asked.push(which);
  phoneApi.alerts = async () => alerts;
  phoneApi.alertSeen = async id => void asked.push(id);
  const stop = startNotices("org.person");
  await loadNotices();
  assert.deepEqual(getNotices().list.map(item => [item.id, item.link, item.leadID]), [
    ["notice-7", "work/leads?assignee=Unassigned", ""],
    ["alert-a1", "work/leads/lead-1", "lead-1"],
    ["notice-5", "", ""], // a page the CRM does not have: read here only
  ]);
  assert.equal(getNotices().unread, 61);
  await readNotice(getNotices().list[0]);
  await readNotice(getNotices().list[0]);
  assert.deepEqual(asked, [{ ids: [7] }, "a1"]);
  assert.deepEqual([getNotices().list.length, getNotices().unread], [1, 59]);
  await readAllNotices();
  assert.deepEqual(asked.at(-1), { all: true });
  assert.deepEqual(getNotices(), { list: [], unread: 0 });
  stop();
});

test("one service that does not answer leaves the other's list, and another workspace starts empty", async () => {
  noticeApi.list = async () => { throw new Error("away"); };
  phoneApi.alerts = async () => alerts;
  startNotices("org.person")();
  await loadNotices();
  assert.deepEqual(getNotices().list.map(item => item.id), ["alert-a1"]);
  let answer;
  noticeApi.list = () => new Promise(resolve => { answer = resolve; });
  const late = loadNotices();
  startNotices("other.person")();
  answer(served);
  await late;
  assert.deepEqual(getNotices(), { list: [], unread: 0 });
  startNotices("");
});
