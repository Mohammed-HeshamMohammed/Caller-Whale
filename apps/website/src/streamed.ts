/** Whether a service answers piece by piece rather than whole. */
export const isStreamed = (response: Response) => Boolean(response.headers?.get("Content-Type")?.startsWith("text/event-stream"));

/** An answer that is written while the person waits (the AI): server-sent events, {"more": "..."} for each new piece, and last the whole
 *  answer, which replaces them. A service that answers whole, or refuses, sends plain JSON as always. `onText` hears all the words so far. */
export async function readAnswer<T>(response: Response, onText: (soFar: string) => void): Promise<T> {
  if (!response.body || !isStreamed(response)) return response.json();
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let waiting = "", words = "", last: T | null = null;
  for (let part = await reader.read(); !part.done; part = await reader.read()) {
    waiting += part.value;
    const events = waiting.split("\n\n");
    waiting = events.pop() ?? "";
    for (const event of events) {
      if (!event.startsWith("data: ")) continue;
      const said = JSON.parse(event.slice(6));
      if (typeof said.more === "string") onText(words += said.more);
      else last = said;
    }
  }
  if (!last) throw new Error("The answer broke off. Try again in a moment.");
  return last;
}
