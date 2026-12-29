import { useState } from "react";
import { Play } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { dialer } from "./remote/dialer.ts";
import { Button } from "./ui.jsx";

/** Plays a call's recording. A link to one works for minutes only, so it is asked for when the person presses Play. `id` is the dialer's. */
export function Recording({ id, label = "Play" }) {
  const { state, notify } = useCrm();
  const [url, setUrl] = useState("");
  const [busy, setBusy] = useState(false);
  if (url) return <audio className="call-recording" controls autoPlay src={url} onError={() => { setUrl(""); notify("The recording could not be played. Press " + label + " to try again."); }} />;
  const play = async () => {
    setBusy(true);
    try { setUrl(await dialer.recording(id)); }
    catch (error) { notify(error.message || "The recording could not be played."); }
    setBusy(false);
  };
  return <Button icon={Play} disabled={busy || !state.online} title={state.online ? undefined : "Playing a recording needs a connection"} onClick={() => void play()}>{label}</Button>;
}
