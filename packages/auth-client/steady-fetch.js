// fetch, for people on a slow connection or one that drops. The website and the CRM send everything through it.
// - The same request asked for again while it is still on its way is not sent again: both get the one answer. So a button pressed twice acts
//   once, and two parts of a page that want the same thing ask once. A change being sent ends that for reads: a page read again after
//   saving always asks anew.
// - The answer is given when all of it has come. A connection that says nothing for `quiet` milliseconds counts as lost; one that is slow
//   but still coming does not.
// - A read whose connection failed is tried once more. A change is not: nobody knows whether it arrived.

const going = new Map();

/** An answer with every byte of it: each part of the page that asked gets a Response of its own made from it. */
async function whole(url, init, quiet, fetchImpl) {
  const stop = new AbortController();
  let timer;
  const wait = () => {
    clearTimeout(timer);
    timer = setTimeout(() => stop.abort(new DOMException("The server did not answer in time", "TimeoutError")), quiet);
  };
  try {
    wait();
    const response = await fetchImpl(url, { ...init, signal: stop.signal });
    const parts = [];
    if (response.body) {
      for (const reader = response.body.getReader(); ; ) {
        wait();
        const { done, value } = await reader.read();
        if (done) break;
        parts.push(value);
      }
    }
    return { body: parts.length ? new Blob(parts) : null, init: { status: response.status, statusText: response.statusText, headers: response.headers } };
  } finally {
    clearTimeout(timer);
  }
}

async function read(url, init, quiet, fetchImpl, pause) {
  try {
    return await whole(url, init, quiet, fetchImpl);
  } catch (failure) {
    if (failure?.name === "TimeoutError") throw failure;
    await new Promise(resolve => setTimeout(resolve, pause));
    return whole(url, init, quiet, fetchImpl);
  }
}

/** Like fetch, for answers that come whole (not for one that is written as it goes: see streamed.ts on the website). */
export async function steadyFetch(url, { signal, ...init } = {}, { quiet = 60000, fetchImpl = globalThis.fetch, pause = 500 } = {}) {
  signal?.throwIfAborted();
  const reading = !init.method || init.method === "GET";
  const key = JSON.stringify([init.method || "GET", String(url), [...new Headers(init.headers)], init.body ?? null]);
  const sameBody = init.body === undefined || typeof init.body === "string";
  let answer = sameBody ? going.get(key) : undefined;
  if (!answer) {
    const forgetReads = () => going.forEach((_, other) => other.startsWith('["GET"') && going.delete(other));
    if (!reading) forgetReads();
    answer = (reading ? read(url, init, quiet, fetchImpl, pause) : whole(url, init, quiet, fetchImpl)).finally(() => {
      if (!reading) forgetReads();
      if (going.get(key) === answer) going.delete(key);
    });
    if (sameBody) going.set(key, answer);
  }
  // Whoever stops waiting only stops for themselves: another part of the page may want the same answer.
  const left = signal && new Promise((_, reject) => signal.addEventListener("abort", () => reject(signal.reason), { once: true }));
  let came;
  try {
    came = await (left ? Promise.race([answer, left]) : answer);
  } catch (failure) {
    if (signal?.aborted) throw failure;
    throw Object.assign(new TypeError("The server cannot be reached. Check your internet connection and try again."), { cause: failure });
  }
  return new Response(came.body, came.init);
}
