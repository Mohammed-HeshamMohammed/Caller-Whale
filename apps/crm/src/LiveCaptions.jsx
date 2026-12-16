import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { ArrowSquareIn, ArrowSquareOut, ClosedCaptioning, DotsSixVertical, Microphone, PhoneCall, Stop, TextAa, X } from "@phosphor-icons/react";
import { addTranscriptLine, getCallSession, setCallSession, useCallSession } from "./callSession.ts";
import { runPractice } from "./practice.ts";
import { emptyShown, takeLine } from "./tryCaptions.ts";
import { barLines, captionsState, effectiveSource, lastId, micLines, newLines, shownLine, withTranslations } from "./callCaptions.ts";
import { dialer, dialerClient, dialerBase } from "./remote/dialer.ts";
import { phoneBase } from "./remote/phone.ts";
import { CAPTIONS_CHANNEL, closeCaptionsWindow, inDesktopApp, openCaptionsWindow } from "./popout.ts";
import { usePresence } from "./ui.jsx";

const POSITION_KEY = "callerwhale.full-crm.captions-position";
const MARGIN = 8;
const CALL_POLL_MS = 1000;

/** Where a real call's captions come from: the service that placed it. */
const captionsClient = mode => dialerClient(undefined, mode === "real" ? phoneBase : dialerBase);

function readPosition() {
  try {
    const saved = JSON.parse(window.localStorage.getItem(POSITION_KEY));
    return Number.isFinite(saved?.x) && Number.isFinite(saved?.y) ? saved : null;
  } catch {
    return null;
  }
}

/**
 * Produces the caption lines while captions are on: both sides of the call, or, without one, the microphone once someone turns it on.
 * Both are heard by Caller Whale's own speech engine. Settled lines of a call also go to the shared transcript, which is what the
 * call assistant listens to.
 */
export function useCaptionEngine() {
  const session = useCallSession();
  const { captions, serverCallId, mode, lead } = session;
  const source = effectiveSource(session);
  const [shown, setShown] = useState([]);

  useEffect(() => {
    setShown([]);
    // The microphone never comes back by itself: not after a call, nor when captions are turned on again.
    if (!captions || source === "call") setCallSession({ source: "", micState: "idle", micError: "" });
    if (!captions) return undefined;

    if (source === "call") {
      if (!serverCallId || !lead) return undefined; // still being placed
      // The real call: both sides, as heard by the carrier, asked for about once a second.
      const client = captionsClient(mode);
      let alive = true;
      let after = 0;
      let finished = [];
      let timer;
      setCallSession({ captionsState: "" });
      const poll = async () => {
        try {
          const answer = await client.captions(serverCallId, after);
          if (!alive) return;
          const fresh = newLines(answer, after);
          after = lastId(fresh, after);
          for (const line of fresh) {
            const shownAs = shownLine(line, lead.name);
            finished = [...finished, shownAs].slice(-2);
            addTranscriptLine({ who: shownAs.who, side: shownAs.side, text: line.text });
          }
          finished = withTranslations(finished, answer);
          setShown(barLines(finished, answer, lead.name));
          const state = captionsState(answer);
          if (getCallSession().captionsState !== state) setCallSession({ captionsState: state });
        } catch {
          // A missed answer is asked again next time; the lines already shown stay.
        }
        if (alive) timer = setTimeout(poll, CALL_POLL_MS);
      };
      poll();
      return () => {
        alive = false;
        clearTimeout(timer);
      };
    }

    if (source !== "mic") return undefined;
    let alive = true;
    let stop;
    let limit;
    let heard = emptyShown();
    let into = "";
    const off = micError => alive && setCallSession({ source: "", micState: micError ? "idle" : "ended", micError });
    if (!dialerBase()) {
      off("Captions need a signed-in workspace.");
      return undefined;
    }
    setCallSession({ micState: "starting", micError: "" });
    // Browsers ask for permission without saying when they have been ignored, so say so ourselves after a few seconds.
    const nudge = setTimeout(() => alive && getCallSession().micState === "starting" && setCallSession({ micState: "waiting" }), 5000);
    (async () => {
      try {
        const address = await dialer.tryCaptions();
        if (!alive) return;
        into = address.translate_to;
        const end = await runPractice({
          address,
          source: "mic",
          language: address.language,
          onMessage: raw => {
            if (!alive) return;
            const next = takeLine(heard, raw);
            // In a practice call the assistant listens too.
            if (getCallSession().active) for (const line of next.lines) if (line.id >= heard.next) addTranscriptLine({ who: "You", side: "mic", text: line.text });
            heard = next;
            setShown(micLines(heard, into));
          },
          onState: state => {
            if (!alive) return;
            if (state === "listening") setCallSession({ micState: "listening" });
            if (state === "done") off("");
          },
          onError: off,
        });
        // Turned off while it was still starting: it must not stay open.
        if (!alive) return end();
        stop = end;
        limit = setTimeout(end, address.seconds * 1000);
      } catch (error) {
        off(error?.message || "Captions could not start.");
      }
    })();
    return () => {
      alive = false;
      clearTimeout(nudge);
      clearTimeout(limit);
      stop?.();
    };
  }, [captions, source, lead?.id, serverCallId, mode]); // eslint-disable-line react-hooks/exhaustive-deps

  return shown;
}

/** What the box says while it has no lines to show. */
function waitingText({ source, callState, answered, practiceCall, micState, micError }) {
  if (source === "call") {
    if (!answered) return "Ringing… what either side says appears here once the call is answered.";
    if (callState === "paused") return "Captions are paused with the recording. They carry on when it resumes.";
    if (callState === "off") return "Captions aren't on for this call. The agency's owner turns them on in Settings, Workspace.";
    return "Listening to the call… what either side says appears here.";
  }
  if (source === "mic") {
    if (micState === "waiting") return "Still waiting for the microphone. Allow access when the browser asks.";
    return micState === "listening" ? "Listening… speak and your words appear here." : "Starting the microphone…";
  }
  if (micError) return micError;
  if (micState === "ended") return "The microphone is off. Nothing was saved.";
  return practiceCall
    ? "Nobody is on the line in a practice call. Use your microphone to see your own words here."
    : "Captions start by themselves when a call is answered. To see them now, use your microphone.";
}

/** The caption bar itself: the title row with its controls, then the lines. Used in the app and in a pop-out window. */
export function CaptionsPanel({ shown, large, source, micState, micError = "", callState = "", answered = false, practiceCall = false, onSource, onLarge, onClose, onPopOut, onDock, grip, barProps }) {
  return (
    <div className={"captions" + (large ? " is-large" : "")} role="log" aria-live="off" aria-label="Live captions">
      <div className="captions-bar" {...barProps}>
        {grip}
        <span className="captions-tag">
          <ClosedCaptioning size={16} weight="fill" /> Live captions
          <i className="captions-dot" aria-hidden="true" />
        </span>
        {source === "call" ? (
          <span className="captions-source" title="Both sides of this call, as the phone line hears them">
            <PhoneCall size={15} /> This call
          </span>
        ) : (
          <span className="captions-source">
            <button type="button" aria-pressed={source === "mic"} onClick={() => onSource(source === "mic" ? "" : "mic")} title="Caption what your microphone hears. Nothing is saved.">
              {source === "mic" ? <Stop size={14} weight="fill" /> : <Microphone size={15} />} {source === "mic" ? "Stop microphone" : "Use my microphone"}
            </button>
          </span>
        )}
        <button type="button" onClick={onLarge} aria-label={large ? "Smaller captions" : "Larger captions"} aria-pressed={large}>
          <TextAa size={17} />
        </button>
        {onPopOut && (
          <button type="button" onClick={onPopOut} aria-label="Pop out to a floating window" title="Pop out: float over the whole screen">
            <ArrowSquareOut size={17} />
          </button>
        )}
        {onDock && (
          <button type="button" onClick={onDock} aria-label="Dock back into the app" title="Dock back into the app">
            <ArrowSquareIn size={17} />
          </button>
        )}
        <button type="button" onClick={onClose} aria-label="Turn captions off">
          <X size={16} />
        </button>
      </div>
      <div className="captions-lines">
        {(shown.length === 0 || (source === "call" && callState)) && (
          <p className="captions-wait" role="status">
            {waitingText({ source, callState, answered, practiceCall, micState, micError })}
          </p>
        )}
        {shown.map((line, index) => (
          <p
            key={line.turn}
            className={"caption-line " + line.side + (index === shown.length - 1 ? " is-current" : "") + (line.unsure ? " is-unsure" : "")}
            title={line.unsure ? "The phone line wasn't sure of these words" : undefined}
          >
            <b>{line.who}</b>
            <span>
              {line.text}
              {line.live && <em className="caret" aria-hidden="true" />}
              {line.translation && (
                <small className="caption-translation" lang={line.translatedInto} title="Translated on our own server">
                  {line.translation}
                </small>
              )}
            </span>
          </p>
        ))}
      </div>
    </div>
  );
}

/**
 * The live-caption bar: a dark pill that floats over the whole app while captions are on, and can be dragged anywhere in the window.
 */
export function LiveCaptions() {
  const session = useCallSession();
  const { captions, micState, micError, popout, captionsState: callState } = session;
  const source = effectiveSource(session);
  const answered = Boolean(session.answeredAt);
  const practiceCall = session.active && source !== "call";
  const shown = useCaptionEngine();
  const presence = usePresence(captions && !popout);
  const [large, setLarge] = useState(false);
  const [position, setPosition] = useState(readPosition);
  const [dragging, setDragging] = useState(false);
  const anchor = useRef(null);
  const drag = useRef(null);
  const latest = useRef(null);

  // Keep it fully on screen: clamp to the window, and sit bottom-centre until it has been moved.
  const place = useCallback(wanted => {
    const box = anchor.current?.getBoundingClientRect();
    const width = box?.width || 0;
    const height = box?.height || 0;
    const maxX = Math.max(MARGIN, window.innerWidth - width - MARGIN);
    const maxY = Math.max(MARGIN, window.innerHeight - height - MARGIN);
    const base = wanted || { x: (window.innerWidth - width) / 2, y: window.innerHeight - height - 56 };
    return { x: Math.min(Math.max(MARGIN, base.x), maxX), y: Math.min(Math.max(MARGIN, base.y), maxY) };
  }, []);
  const [placed, setPlaced] = useState(null);
  useLayoutEffect(() => {
    if (!presence.mounted) return;
    setPlaced(place(position));
  }, [presence.mounted, position, large, shown.length, place]);
  useEffect(() => {
    const onResize = () => setPlaced(place(position));
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, [position, place]);

  // ---- Floating window (desktop app only): this window runs the captions and streams each frame to it.
  const link = useRef(null);
  const dock = useCallback(() => {
    setCallSession({ popout: false });
    closeCaptionsWindow().catch(() => {});
  }, []);
  const popOut = useCallback(async () => {
    setCallSession({ popout: true });
    try {
      await openCaptionsWindow(() => setCallSession({ popout: false }));
    } catch {
      setCallSession({ popout: false });
    }
  }, []);
  const frame = useRef(null);
  frame.current = { type: "frame", shown, large, source, micState, micError, callState, answered, practiceCall };
  useEffect(() => {
    if (!inDesktopApp()) return undefined;
    const channel = new BroadcastChannel(CAPTIONS_CHANNEL);
    link.current = channel;
    channel.onmessage = event => {
      const message = event.data;
      if (message?.type === "hello") channel.postMessage(frame.current);
      if (message?.type === "closed") setCallSession({ popout: false });
      if (message?.type === "action") {
        if (message.name === "source") setCallSession({ source: message.value });
        if (message.name === "large") setLarge(value => !value);
        if (message.name === "dock") dock();
        if (message.name === "close") {
          setCallSession({ captions: false, popout: false });
          closeCaptionsWindow().catch(() => {});
        }
      }
    };
    return () => channel.close();
  }, [dock]);
  useEffect(() => {
    if (popout) link.current?.postMessage({ type: "frame", shown, large, source, micState, micError, callState, answered, practiceCall });
  }, [popout, shown, large, source, micState, micError, callState, answered, practiceCall]);
  useEffect(() => {
    // Switching captions off from anywhere also closes the floating window.
    if (popout && !captions) dock();
  }, [popout, captions, dock]);

  function remember(next) {
    setPosition(next);
    try {
      window.localStorage.setItem(POSITION_KEY, JSON.stringify(next));
    } catch {
      /* Still moves for this session. */
    }
  }
  function startDrag(event) {
    if (event.button !== 0 || event.target.closest("button")) return;
    const current = latest.current || placed || place(position);
    latest.current = current;
    drag.current = { dx: event.clientX - current.x, dy: event.clientY - current.y };
    try {
      event.currentTarget.setPointerCapture(event.pointerId);
    } catch {
      /* Dragging still works without capture. */
    }
    setDragging(true);
  }
  function moveDrag(event) {
    if (!drag.current) return;
    latest.current = place({ x: event.clientX - drag.current.dx, y: event.clientY - drag.current.dy });
    setPlaced(latest.current);
  }
  function endDrag(event) {
    if (!drag.current) return;
    drag.current = null;
    setDragging(false);
    if (latest.current) remember(latest.current);
    try {
      event.currentTarget.releasePointerCapture?.(event.pointerId);
    } catch {
      /* Already released. */
    }
  }
  function keyMove(event) {
    const step = event.shiftKey ? 64 : 16;
    const delta = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] }[event.key];
    if (!delta) return;
    event.preventDefault();
    const current = placed || place(position);
    const next = place({ x: current.x + delta[0], y: current.y + delta[1] });
    latest.current = next;
    remember(next);
  }
  function resetPosition() {
    latest.current = null;
    setPosition(null);
    try {
      window.localStorage.removeItem(POSITION_KEY);
    } catch {
      /* Nothing saved to clear. */
    }
  }

  if (!presence.mounted) return null;
  const spot = placed || { x: 0, y: 0 };
  return (
    <div
      ref={anchor}
      className={"captions-anchor" + (dragging ? " is-dragging" : "") + (placed ? "" : " is-measuring") + (presence.leaving ? " leaving" : "")}
      style={{ transform: `translate3d(${Math.round(spot.x)}px, ${Math.round(spot.y)}px, 0)` }}
    >
      <CaptionsPanel
        shown={shown}
        large={large}
        source={source}
        micState={micState}
        micError={micError}
        callState={callState}
        answered={answered}
        practiceCall={practiceCall}
        onSource={value => setCallSession({ source: value })}
        onLarge={() => setLarge(!large)}
        onClose={() => setCallSession({ captions: false })}
        onPopOut={inDesktopApp() ? popOut : undefined}
        grip={
          <span
            className="captions-grip"
            role="button"
            tabIndex={0}
            aria-label="Move captions. Drag, or use the arrow keys. Hold Shift to move further."
            title="Drag to move · double-click to reset"
            onKeyDown={keyMove}
          >
            <DotsSixVertical size={18} weight="bold" />
          </span>
        }
        barProps={{
          onPointerDown: startDrag,
          onPointerMove: moveDrag,
          onPointerUp: endDrag,
          onPointerCancel: endDrag,
          onDoubleClick: event => !event.target.closest("button") && resetPosition(),
        }}
      />
    </div>
  );
}
