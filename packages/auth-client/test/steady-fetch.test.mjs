import test from "node:test";
import assert from "node:assert/strict";
import { steadyFetch } from "../steady-fetch.js";

/** A server whose answers are given by hand: `sent` holds each request that reached it. */
function server() {
  const sent = [];
  const fetchImpl = (url, init) => new Promise((resolve, reject) => {
    init.signal.addEventListener("abort", () => reject(init.signal.reason));
    sent.push({ url, method: init.method || "GET", answer: (body, status = 200) => resolve(new Response(body, { status })), drop: () => reject(new TypeError("Failed to fetch")) });
  });
  return { sent, ask: (method, url, body, more) => steadyFetch(url, { method, headers: { Authorization: "Bearer me" }, body, ...more }, { fetchImpl, quiet: 10000, pause: 1 }),
    /** Waits until this many requests have reached the server. */
    async until(count) { while (sent.length < count) await new Promise(resolve => setTimeout(resolve, 2)); } };
}
const soon = () => new Promise(resolve => setTimeout(resolve, 15));

test("the same request on its way twice is sent once, and both get the answer", async () => {
  const { sent, ask } = server();
  const both = [ask("POST", "/calls", '{"lead_id":1}'), ask("POST", "/calls", '{"lead_id":1}'), ask("POST", "/calls", '{"lead_id":2}')];
  assert.equal(sent.length, 2, "another lead is another request");
  sent.forEach((request, n) => request.answer(`{"id":${n}}`, 201));
  assert.deepEqual(await Promise.all(both.map(async one => [(await one).status, await (await one).json()])), [[201, { id: 0 }], [201, { id: 0 }], [201, { id: 1 }]]);
  const again = ask("POST", "/calls", '{"lead_id":1}');
  assert.equal(sent.length, 3, "once it is answered, the same request is a new one");
  sent[2].answer(null, 204);
  assert.equal((await again).status, 204);
});

test("what is read after a change is never the answer from before it", async () => {
  const { sent, ask } = server();
  const before = ask("GET", "/teams");
  const change = ask("PUT", "/teams/1", "{}");
  const during = ask("GET", "/teams");
  sent[1].answer("{}");
  await change;
  const after = ask("GET", "/teams");
  const together = ask("GET", "/teams");
  assert.deepEqual(sent.map(request => request.method), ["GET", "PUT", "GET", "GET"], "each read around the change is its own; the last two share one");
  sent[0].answer("old"), sent[2].answer("half"), sent[3].answer("new");
  assert.deepEqual(await Promise.all([before, during, after, together].map(async one => (await one).text())), ["old", "half", "new", "new"]);
});

test("a read is tried once more when the connection drops; a change is not", async () => {
  const { sent, ask, until } = server();
  const page = ask("GET", "/leads");
  sent[0].drop();
  await until(2);
  sent[1].answer("leads");
  assert.equal(await (await page).text(), "leads");
  const save = ask("POST", "/notes", "{}");
  sent[2].drop();
  await assert.rejects(save, { name: "TypeError", message: /internet connection/ });
  await soon();
  assert.equal(sent.length, 3);
  const lost = ask("GET", "/leads");
  sent[3].drop();
  await until(5);
  sent[4].drop();
  await assert.rejects(lost, /internet connection/);
});

test("a slow answer is waited for as long as it keeps coming, and a silent one is given up", async () => {
  const slowly = steps => async (_, { signal }) => new Response(new ReadableStream({
    async start(out) {
      signal.addEventListener("abort", () => out.error(signal.reason));
      for (const step of steps) {
        await new Promise(resolve => setTimeout(resolve, step));
        if (signal.aborted) return;
        out.enqueue(new TextEncoder().encode("x"));
      }
      out.close();
    },
  }));
  assert.equal(await (await steadyFetch("/slow", {}, { fetchImpl: slowly([150, 150, 150, 150]), quiet: 500 })).text(), "xxxx", "longer than the wait, but never silent");
  await assert.rejects(steadyFetch("/stuck", {}, { fetchImpl: slowly([5, 1000]), quiet: 60, pause: 1 }), /cannot be reached/);
});

test("whoever stops waiting stops only for themselves", async () => {
  const { sent, ask } = server();
  const leaving = new AbortController();
  const left = ask("GET", "/access", undefined, { signal: leaving.signal });
  const stayed = ask("GET", "/access");
  leaving.abort();
  await assert.rejects(left, { name: "AbortError" });
  sent[0].answer("roles");
  assert.equal(await (await stayed).text(), "roles");
  assert.equal(sent.length, 1);
});
