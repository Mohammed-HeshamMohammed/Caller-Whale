import { useEffect, useRef, useState } from "react";
import { Microphone, PlayCircle, Stop } from "@phosphor-icons/react";
import { dialer } from "./remote/dialer.ts";
import { Button, Select } from "./ui.jsx";
import { runPractice } from "./practice.ts";
import { emptyShown, sideName, takeLine } from "./tryCaptions.ts";

const NAMES = { en: "English", es: "Spanish" };
const STATES = {
  connecting: "Connecting to the speech engine…",
  listening: "Listening…",
  finishing: "Finishing the last line…",
  done: "Done. Nothing was saved.",
};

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
