import { useEffect, useLayoutEffect, useRef, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { Link } from "./nav.tsx";
import { A2ui, type Went } from "./a2ui/A2ui.tsx";
import { ChatContext } from "./a2ui/parts.tsx";
import { roomFor, type Action, type Room } from "./a2ui/a2ui.ts";
import { audienceOf, useWorkspace, type Viewer } from "./dashboard-link.ts";
import { ask, greetingFor, loadSize, loadTurns, markSeen, MAX_CHARS, nextSize, nudgeFor, saveSize, saveTurns, seen, type Size, type Turn } from "./assistant-client.ts";

// The helper chat: a round button at the bottom right that opens a small chat. Visitors who are not signed in get a short hello above
// the button; on the pages where people choose a plan, a suggestion opens by itself, once. The conversation stays in this tab.
// It has three sizes: the small panel, a tall one at the side (beside the dashboard, not over it), and the whole window. Answers are
// laid out for the room they really have, so a bigger chat shows more of the same answer.

function Hint({ children, onClose, onOpen }: { children: React.ReactNode; onClose: () => void; onOpen: () => void }) {
  return (
    <div className="assistant-hint" role="status">
      <button type="button" className="assistant-hint-text" onClick={onOpen}>{children}</button>
      <button type="button" className="assistant-hint-close" aria-label="Dismiss" onClick={onClose}>×</button>
    </div>
  );
}

const NARROW = 700; // a window too narrow for anything beside the chat
const DOCKS = 1200; // wide enough for the dashboard and the tall chat side by side (assistant.css)

export function Assistant({ me, access, auth, authBase, path }: Viewer & { auth: Auth; authBase: string; path: string }) {
  const signedIn = me === undefined ? undefined : Boolean(me);
  const audience = audienceOf({ me, access }, useWorkspace());
  const [size, setSize] = useState<Size>("panel");
  const [narrow, setNarrow] = useState(false);
  const [room, setRoom] = useState<Room>("small");
  const [open, setOpen] = useState(false);
  const [turns, setTurns] = useState<Turn[]>([]);
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [writing, setWriting] = useState(""); // the AI's words so far
  const [error, setError] = useState("");
  const [hint, setHint] = useState<"hello" | { text: string; ask: string } | null>(null);
  const log = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLInputElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const wasOpen = useRef(false);

  useEffect(() => {
    setTurns(loadTurns());
    setSize(loadSize());
    const measure = () => setNarrow(innerWidth < NARROW);
    measure();
    addEventListener("resize", measure);
    return () => removeEventListener("resize", measure);
  }, []);
  useEffect(() => {
    if (turns.length) saveTurns(turns);
  }, [turns]);

  // The hello above the button (signed-out visitors, once per visit), and the plan suggestion that opens by itself (once per page kind).
  useEffect(() => {
    if (open || signedIn === undefined) return;
    const started = Date.now();
    const timers: ReturnType<typeof setTimeout>[] = [];
    if (!signedIn && !seen("hello")) timers.push(setTimeout(() => (setHint(h => h ?? "hello"), markSeen("hello")), 4000));
    for (const seconds of [12, 25, 30]) {
      timers.push(setTimeout(() => {
        const nudge = nudgeFor(path, (Date.now() - started) / 1000);
        if (nudge && !seen("nudge-" + path)) (setHint(nudge), markSeen("nudge-" + path));
      }, seconds * 1000 + 50));
    }
    return () => timers.forEach(clearTimeout);
  }, [path, signedIn, open]);

  useEffect(() => {
    const box = log.current;
    // An answer with a form or cards can be taller than the chat: show it from its first line, not its last.
    const tall = turns.at(-1)?.a2ui && !busy ? box?.querySelector<HTMLElement>(".bubble:last-of-type") : null;
    box?.scrollTo({ top: tall ? tall.offsetTop - box.offsetTop - 14 : box.scrollHeight });
  }, [turns, busy, open, room, writing]);
  useEffect(() => {
    if (open) field.current?.focus();
    else if (wasOpen.current) button.current?.focus();
    wasOpen.current = open;
  }, [open]);
  useEffect(() => {
    if (!open) return;
    const close = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    addEventListener("keydown", close);
    return () => removeEventListener("keydown", close);
  }, [open]);

  // The room an answer has, from the conversation's own width: the window, the size chosen and zoom all change it.
  useLayoutEffect(() => {
    const box = log.current;
    if (!open || !box) return;
    const watch = new ResizeObserver(([entry]) => setRoom(roomFor(entry.contentRect.width)));
    watch.observe(box);
    return () => watch.disconnect();
  }, [open]);
  const resize = (to: Size) => { setSize(to); saveSize(to); };
  const bigger = nextSize(size, 1, narrow), smaller = nextSize(size, -1, narrow);
  // A page that needs the room closes the chat. The dashboard stays in view beside it, or the chat closes where there is no beside.
  const went = (where: Went) => {
    if (where === "page" || narrow) setOpen(false);
    else if (size !== "panel" && innerWidth < DOCKS) resize("panel");
    else if (size === "full") resize("wide");
  };

  const shown = [greetingFor(audience), ...turns];

  const send = async (content: string, action?: Action) => {
    const message = content.trim();
    if (!message || busy) return;
    const next: Turn[] = [...turns, { role: "user", content: message.slice(0, MAX_CHARS) }];
    setTurns(next);
    setText("");
    setError("");
    setBusy(true);
    try {
      const reply = await ask(next, path, undefined, undefined, undefined, action, audience, setWriting);
      setTurns(current => [...current, reply]);
    } catch (reason) {
      setError((reason as Error).message || "The assistant is not available right now.");
    } finally {
      setBusy(false);
      setWriting("");
    }
  };

  const openWith = (question?: string) => {
    setHint(null);
    setOpen(true);
    if (question) void send(question);
  };

  const last = shown[shown.length - 1];
  return (
    <div className={`assistant${open ? ` is-open is-${narrow && size === "wide" ? "full" : size}` : ""}`}>
      {open && (
        <section className="assistant-panel" role="dialog" aria-label="Caller Whale assistant">
          <header>
            <div>
              <strong>Caller Whale assistant</strong>
              <small>Automated · it can be wrong</small>
            </div>
            <div className="assistant-tools">
              {smaller && <button type="button" aria-label="Make the chat smaller" title="Smaller" onClick={() => resize(smaller)}><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M20 10h-6V4M4 14h6v6M14 10l7-7M10 14l-7 7" /></svg></button>}
              {bigger && <button type="button" aria-label="Make the chat bigger" title="Bigger" onClick={() => resize(bigger)}><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M14 4h6v6M10 20H4v-6M20 4l-7 7M4 20l7-7" /></svg></button>}
              <button type="button" aria-label="Close the assistant" title="Close" onClick={() => setOpen(false)}><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg></button>
            </div>
          </header>
          <ChatContext value={{ me, access, auth, authBase, room, canGrow: !narrow && bigger !== null, grow: resize }}>
          <div className="assistant-log" ref={log} role="log" aria-live="polite" aria-busy={busy}>
            {shown.map((turn, i) => (
              <div key={i} className={`bubble ${turn.role === "user" ? "me" : "bot"}${turn.a2ui ? " has-a2ui" : ""}`}>
                {turn.content}
                {turn.link && <Link className="button primary assistant-link" to={turn.link.to} onClick={() => setOpen(false)}>{turn.link.label}</Link>}
                {turn.a2ui && <A2ui messages={turn.a2ui} busy={busy} onAction={action => void send(action.userMessage || "Go on", action)} onWent={went} />}
              </div>
            ))}
            {busy && writing && <div className="bubble bot">{writing}</div>}
            {busy && !writing && <div className="bubble bot typing" role="status" aria-label="The assistant is typing"><span /><span /><span /></div>}
            {error && <p className="notice bad" role="alert">{error} <Link to="/contact" onClick={() => setOpen(false)}>Contact the team</Link></p>}
          </div>
          </ChatContext>
          {!busy && last.role === "assistant" && last.suggestions && last.suggestions.length > 0 && (
            <div className="assistant-chips" role="group" aria-label="Suggestions">
              {last.suggestions.map(s => <button key={s} type="button" className="button raised" onClick={() => void send(s)}>{s}</button>)}
            </div>
          )}
          <form className="assistant-form" onSubmit={(e: FormEvent) => (e.preventDefault(), void send(text))}>
            <input ref={field} value={text} maxLength={MAX_CHARS} placeholder="Ask about plans, importing, calls…" aria-label="Your message" onChange={e => setText(e.target.value)} />
            <button className="button primary" type="submit" disabled={busy || !text.trim()}>Send</button>
          </form>
          <p className="assistant-note">Please do not type passwords or card numbers.</p>
        </section>
      )}
      {!open && hint && (
        <Hint onClose={() => setHint(null)} onOpen={() => openWith(hint === "hello" ? undefined : hint.ask)}>
          {hint === "hello" ? "Need help? I'm the Caller Whale assistant. Ask me anything." : hint.text}
        </Hint>
      )}
      <button ref={button} type="button" className="assistant-button" aria-label={open ? "Close the assistant" : "Open the assistant chat"} aria-expanded={open} onClick={() => (open ? setOpen(false) : openWith())}>
        <svg viewBox="0 0 24 24" width="26" height="26" aria-hidden="true"><path fill="currentColor" d="M4 4h16a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H9l-5 4v-4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z" /></svg>
      </button>
    </div>
  );
}
