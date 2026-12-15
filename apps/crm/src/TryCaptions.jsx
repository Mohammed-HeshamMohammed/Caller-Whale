import { useEffect, useRef, useState } from "react";
import { Microphone, PlayCircle, Stop } from "@phosphor-icons/react";
import { dialer } from "./remote/dialer.ts";
import { Button, Select } from "./ui.jsx";
import tapUrl from "./tryCaptionsTap.js?url";
import { TRY_RATE, downsample, emptyShown, mediaMessage, sampleCall, sideName, startMessage, stopMessage, takeLine } from "./tryCaptions.ts";

const NAMES = { en: "English", es: "Spanish" };
const STATES = {
  connecting: "Connecting to the speech engine…",
  listening: "Listening…",
  finishing: "Finishing the last line…",
  done: "Done. Nothing was saved.",
};

/**
 * Starts one practice: opens the signed socket, then streams the sample call (agent left, lead right, played out loud) or the
 * microphone (as the lead's side, so it is translated) in the carrier's format. Gives back a stop function.
 */
async function runPractice({ address, source, language, onMessage, onState, onError }) {
  const audio = new AudioContext();
  let ws;
  let feed;
  let mic;
  let processor;
  let ended = false;
  const stopAudio = () => {
    if (processor) {
      processor.port.onmessage = null;
      processor.disconnect();
    }
    feed?.disconnect?.();
    mic?.getTracks().forEach(track => track.stop());
    audio.close().catch(() => {});
  };
  const finish = () => {
    if (ended) return;
    ended = true;
    stopAudio();
    if (ws?.readyState === WebSocket.OPEN) {
      ws.send(stopMessage());
      onState("finishing");
    }
  };
  try {
    if (source === "mic") {
      mic = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true } });
      feed = audio.createMediaStreamSource(mic);
    } else {
      const response = await fetch(sampleCall(language));
      if (!response.ok) throw new Error("The sample call could not be loaded.");
      const buffer = await audio.decodeAudioData(await response.arrayBuffer());
      feed = audio.createBufferSource();
      feed.buffer = buffer;
      feed.onended = () => setTimeout(finish, 300);
    }
    ws = new WebSocket(address.url);
    await new Promise((resolve, reject) => {
      ws.onopen = resolve;
      ws.onerror = () => reject(new Error("The speech engine could not be reached."));
    });
    ws.onmessage = event => onMessage(String(event.data));
    ws.onclose = () => {
      stopAudio();
      onState("done");
    };
    ws.send(startMessage());
    // The tap runs on the audio thread and hands over blocks; the sample call is played through it, the microphone is not.
    const channels = source === "mic" ? 1 : 2;
    await audio.audioWorklet.addModule(tapUrl);
    processor = new AudioWorkletNode(audio, "try-captions-tap", {
      numberOfInputs: 1,
      numberOfOutputs: 1,
      outputChannelCount: [channels],
      processorOptions: { play: source !== "mic", channels },
    });
    processor.port.onmessage = ({ data }) => {
      if (ended || ws.readyState !== WebSocket.OPEN) return;
      if (source === "mic") {
        ws.send(mediaMessage("inbound", downsample(data.channels[0], data.rate, TRY_RATE)));
        return;
      }
      ws.send(mediaMessage("outbound", downsample(data.channels[0], data.rate, TRY_RATE)));
      ws.send(mediaMessage("inbound", downsample(data.channels[1], data.rate, TRY_RATE)));
    };
    feed.connect(processor);
    processor.connect(audio.destination);
    if (source !== "mic") feed.start();
    await audio.resume();
    onState("listening");
  } catch (error) {
    ended = true;
    stopAudio();
    ws?.close();
    onError(error?.name === "NotAllowedError" ? "Microphone access was blocked. Allow it for this app and try again." : error?.message || "Captions could not start.");
  }
  return finish;
}

/** "Try captions" in the Live captions card: a sample call or the microphone, heard and translated by our own speech engine. */
export function TryCaptions({ language: agencyLanguage, translateTo }) {
  const [language, setLanguage] = useState(agencyLanguage);
  const [source, setSource] = useState("sample");
  const [state, setState] = useState("");
  const [error, setError] = useState("");
  const [shown, setShown] = useState(emptyShown);
  const [translatedInto, setTranslatedInto] = useState("");
  const stopRef = useRef(null);
  const timerRef = useRef(null);
  const running = state === "connecting" || state === "listening" || state === "finishing";

  useEffect(() => setLanguage(agencyLanguage), [agencyLanguage]);
  useEffect(
    () => () => {
      stopRef.current?.();
      clearTimeout(timerRef.current);
    },
    [],
  );

  const start = async chosen => {
    setSource(chosen);
    setError("");
    setShown(emptyShown());
    setState("connecting");
    try {
      const address = await dialer.tryCaptions(language);
      setTranslatedInto(address.translate_to);
      stopRef.current = await runPractice({
        address,
        source: chosen,
        language: address.language,
        onMessage: raw => setShown(previous => takeLine(previous, raw)),
        onState: setState,
        onError: message => {
          setError(message);
          setState("");
        },
      });
      timerRef.current = setTimeout(() => stopRef.current?.(), address.seconds * 1000);
    } catch (problem) {
      setError(problem?.message || "Captions could not start.");
      setState("");
    }
  };
  const stop = () => {
    clearTimeout(timerRef.current);
    stopRef.current?.();
  };

  const tracks = Object.entries(shown.live).filter(([, text]) => text);
  return (
    <div className="try-captions">
      <div className="try-captions-head">
        <div>
          <strong>Try captions</strong>
          <p>
            Hear a sample call, or talk into your microphone, without making a call.
            {translateTo ? ` The lead's words are also shown in ${NAMES[translateTo] || translateTo}.` : ""} Nothing is saved.
          </p>
        </div>
        <div className="try-captions-actions">
          <Select aria-label="Language to try" value={language} disabled={running} onChange={event => setLanguage(event.target.value)}>
            {Object.entries(NAMES).map(([code, name]) => (
              <option key={code} value={code}>
                {name}
              </option>
            ))}
          </Select>
          {running ? (
            <Button icon={Stop} onClick={stop} disabled={state === "finishing"}>
              Stop
            </Button>
          ) : (
            <>
              <Button variant="primary" icon={PlayCircle} onClick={() => start("sample")}>
                Play a sample call
              </Button>
              <Button icon={Microphone} onClick={() => start("mic")}>
                Use my microphone
              </Button>
            </>
          )}
        </div>
      </div>
      {(running || state === "done" || error || shown.lines.length > 0) && (
        <div className="captions try-captions-lines" role="log" aria-live="polite" aria-label="Captions you are trying">
          <div className="captions-lines">
            {error && <p className="captions-wait">{error}</p>}
            {!error && shown.lines.length === 0 && tracks.length === 0 && (
              <p className="captions-wait">{source === "mic" && state === "listening" ? "Listening… speak and your words appear here." : STATES[state] || ""}</p>
            )}
            {shown.lines.map(line => (
              <p key={line.id} className={"caption-line " + (line.track === "inbound" ? "owner" : "agent")}>
                <b>{sideName(line.track, source)}</b>
                <span>
                  {line.text}
                  {line.translation && (
                    <small className="caption-translation" lang={translatedInto} title="Translated on our own server">
                      {line.translation}
                    </small>
                  )}
                </span>
              </p>
            ))}
            {tracks.map(([track, text]) => (
              <p key={"live-" + track} className={"caption-line is-current " + (track === "inbound" ? "owner" : "agent")}>
                <b>{sideName(track, source)}</b>
                <span>
                  {text}
                  <em className="caret" aria-hidden="true" />
                </span>
              </p>
            ))}
          </div>
          {state && STATES[state] && (shown.lines.length > 0 || tracks.length > 0) && <p className="try-captions-state">{STATES[state]}</p>}
        </div>
      )}
    </div>
  );
}
