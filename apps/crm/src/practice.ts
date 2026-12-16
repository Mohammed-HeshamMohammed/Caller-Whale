// Runs captions without a call, on Caller Whale's own speech engine (tryCaptions.ts has the format): used by "Try captions" in
// Settings and by the captions box when someone turns on their microphone.

import tapUrl from "./tryCaptionsTap.js?url&no-inline";
import { TRY_RATE, downsample, mediaMessage, sampleCall, startMessage, stopMessage } from "./tryCaptions.ts";

type Practice = {
  address: { url: string };
  source: "sample" | "mic";
  language: string;
  onMessage: (raw: string) => void;
  onState: (state: "listening" | "finishing" | "done") => void;
  onError: (message: string) => void;
};

/**
 * Starts one practice: opens the signed socket, then streams the sample call (agent left, lead right, played out loud) or the
 * microphone (as the lead's side, so it is translated) in the carrier's format. Gives back a stop function.
 */
export async function runPractice({ address, source, language, onMessage, onState, onError }: Practice): Promise<() => void> {
  const audio = new AudioContext();
  let ws: WebSocket | undefined;
  let feed: any;
  let mic: MediaStream | undefined;
  let processor: AudioWorkletNode | undefined;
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
      ws!.onopen = resolve;
      ws!.onerror = () => reject(new Error("The speech engine could not be reached."));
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
  } catch (error: any) {
    ended = true;
    stopAudio();
    ws?.close();
    onError(error?.name === "NotAllowedError" ? "Microphone access was blocked. Allow it for this app and try again." : error?.message || "Captions could not start.");
  }
  return finish;
}
