import { useEffect, useRef, useState } from "react";
import { Headphones, Microphone, SpeakerHigh } from "@phosphor-icons/react";
import { chooseMic, chooseSpeaker, chosenMic, chosenSpeaker, micProblem, openMicrophone, startRinging, watchLevel } from "./callSound.ts";
import { Button, Select } from "./ui.jsx";

/** Plays the ring while `on`: the caller hears the call they placed ring. */
export function useRing(on) {
  useEffect(() => (on ? startRinging() : undefined), [on]);
}

/** Whether the browser lets Caller Whale use the microphone: "granted", "prompt", "denied", "none" (there is none) or "" (it does not say). */
export function useMicAccess(on) {
  const [access, setAccess] = useState("");
  useEffect(() => {
    const devices = navigator.mediaDevices;
    if (!on || !devices) return undefined;
    let live = true;
    let status = null;
    const look = async () => {
      const found = await devices.enumerateDevices().catch(() => null);
      if (live) setAccess(found && !found.some(item => item.kind === "audioinput") ? "none" : status?.state || "");
    };
    void Promise.resolve(navigator.permissions?.query({ name: "microphone" })).catch(() => null).then(value => {
      if (!live) return;
      status = value || null;
      status?.addEventListener("change", look);
      void look();
    });
    devices.addEventListener?.("devicechange", look);
    return () => {
      live = false;
      status?.removeEventListener("change", look);
      devices.removeEventListener?.("devicechange", look);
    };
  }, [on]);
  return access;
}

const ACCESS_WORDS = { granted: "Microphone allowed", prompt: "Microphone not allowed yet", denied: "Microphone blocked", none: "No microphone found" };

/** On the dial pad: whether the microphone may be used, and the way to the sound check. */
export function SoundRow({ access, onCheck }) {
  return (
    <button type="button" className={"phone-sound-row" + (access === "denied" || access === "none" ? " bad" : "")} onClick={onCheck}>
      <Microphone size={17} />
      <span>{ACCESS_WORDS[access] || "Microphone and headphones"}</span>
      <span className="phone-sound-check">Check sound</span>
    </button>
  );
}

/** A bar that moves while the microphone hears something. */
export function MicMeter({ stream, label = "What your microphone hears" }) {
  const [level, setLevel] = useState(0);
  useEffect(() => {
    setLevel(0);
    return stream ? watchLevel(stream, setLevel) : undefined;
  }, [stream]);
  return (
    <span className="mic-meter" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(level * 100)}>
      <span style={{ transform: `scaleX(${level})` }} />
    </span>
  );
}

const usual = item => item.deviceId === "default" || item.deviceId === "communications" || !item.deviceId;

/** The sound check: hear yourself move the bar, play a ring in your headphones, and choose which ones calls use. */
export function SoundCheck({ onDone }) {
  const [mic, setMic] = useState(chosenMic);
  const [speaker, setSpeaker] = useState(chosenSpeaker);
  const [attempt, setAttempt] = useState(0);
  const [stream, setStream] = useState(null);
  const [problem, setProblem] = useState("");
  const [devices, setDevices] = useState([]);
  const stopRing = useRef(null);

  useEffect(() => {
    let live = true;
    let opened = null;
    const list = () => navigator.mediaDevices.enumerateDevices().then(found => live && setDevices(found)).catch(() => undefined);
    openMicrophone().then(value => {
      if (!live) return value.getTracks().forEach(track => track.stop());
      opened = value;
      setStream(value);
      setProblem("");
      setMic(chosenMic()); // one that was unplugged is no longer the choice
      return list();
    }).catch(error => live && setProblem(micProblem(error)));
    navigator.mediaDevices?.addEventListener?.("devicechange", list);
    return () => {
      live = false;
      opened?.getTracks().forEach(track => track.stop());
      setStream(null);
      navigator.mediaDevices?.removeEventListener?.("devicechange", list);
    };
  }, [mic, attempt]);
  useEffect(() => () => stopRing.current?.(), []);

  const inputs = devices.filter(item => item.kind === "audioinput" && !usual(item));
  const outputs = devices.filter(item => item.kind === "audiooutput" && !usual(item));
  function playRing() {
    stopRing.current?.();
    const stop = startRinging(1);
    const timer = setTimeout(stop, 2300);
    stopRing.current = () => {
      clearTimeout(timer);
      stop();
    };
  }
  return (
    <div className="sound-check">
      <section>
        <h3><Microphone size={17} /> Microphone</h3>
        {problem ? <>
          <p className="notice bad" role="alert">{problem}</p>
          <Button onClick={() => { setProblem(""); setAttempt(value => value + 1); }}>Try again</Button>
        </> : <>
          <p className="muted" role="status">{stream ? "Say something: the bar should move." : "If your browser asks, choose Allow."}</p>
          <MicMeter stream={stream} />
          {inputs.length > 0 && <Select aria-label="Microphone" value={mic} onChange={event => { chooseMic(event.target.value); setMic(event.target.value); }}>
            <option value="">Your computer's usual microphone</option>
            {inputs.map(item => <option key={item.deviceId} value={item.deviceId}>{item.label || "Microphone"}</option>)}
          </Select>}
        </>}
      </section>
      <section>
        <h3><Headphones size={17} /> Headphones</h3>
        {outputs.length > 0 && <Select aria-label="Headphones" value={speaker} onChange={event => { chooseSpeaker(event.target.value); setSpeaker(event.target.value); }}>
          <option value="">Your computer's usual sound</option>
          {outputs.map(item => <option key={item.deviceId} value={item.deviceId}>{item.label || "Headphones"}</option>)}
        </Select>}
        <Button icon={SpeakerHigh} onClick={playRing}>Play a ring</Button>
      </section>
      <Button variant="primary" onClick={onDone}>Done</Button>
    </div>
  );
}
