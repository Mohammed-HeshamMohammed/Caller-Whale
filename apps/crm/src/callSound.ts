// The sound of a call in the browser: the ring the caller hears while their call rings, and the microphone and headphones they use.
// The phone service puts the call through only once it is answered, so until then the ring is played here.

const MIC_KEY = "callerwhale.full-crm.microphone";
const SPEAKER_KEY = "callerwhale.full-crm.headphones";

function read(key: string): string {
  try {
    return window.localStorage.getItem(key) || "";
  } catch {
    return "";
  }
}
function keep(key: string, value: string): void {
  try {
    if (value) window.localStorage.setItem(key, value);
    else window.localStorage.removeItem(key);
  } catch {
    /* The computer's usual device is used. */
  }
}

/** The devices chosen on this computer; "" is the one the computer uses. */
export const chosenMic = () => read(MIC_KEY);
export const chosenSpeaker = () => read(SPEAKER_KEY);
export const chooseMic = (id: string) => keep(MIC_KEY, id);
export const chooseSpeaker = (id: string) => keep(SPEAKER_KEY, id);

/** Why the microphone did not open, and what to do about it. */
export function micProblem(error: any): string {
  switch (error?.name) {
    case "NotAllowedError":
    case "SecurityError":
      return "Your microphone is blocked, so nobody would hear you. Allow it for Caller Whale (in a browser, the icon beside the web address), then try again.";
    case "NotFoundError":
    case "OverconstrainedError":
      return "No microphone was found. Plug one in, then try again.";
    case "NotReadableError":
    case "AbortError":
      return "Your microphone did not start. Close other apps that use it, then try again.";
    default:
      return "Your microphone could not be checked. Try again.";
  }
}

type Media = Pick<MediaDevices, "getUserMedia">;
const media = (): Media | undefined => (typeof navigator === "undefined" ? undefined : navigator.mediaDevices);

/** Opens the chosen microphone, or the computer's usual one when the chosen one is unplugged. The browser asks the person the first time. */
export async function openMicrophone(devices: Media | undefined = media()): Promise<MediaStream> {
  if (!devices) throw Object.assign(new Error("No microphone here"), { name: "NotFoundError" });
  const id = chosenMic();
  if (!id) return devices.getUserMedia({ audio: true });
  try {
    return await devices.getUserMedia({ audio: { deviceId: { exact: id } } });
  } catch (error: any) {
    if (error?.name !== "OverconstrainedError" && error?.name !== "NotFoundError") throw error;
    chooseMic("");
    return devices.getUserMedia({ audio: true });
  }
}

/** Checked before anything is dialed (D394): "" when the microphone works, otherwise what is wrong. It is closed again at once. */
export async function checkMicrophone(devices: Media | undefined = media()): Promise<string> {
  try {
    (await openMicrophone(devices)).getTracks().forEach(track => track.stop());
    return "";
  } catch (error) {
    return micProblem(error);
  }
}

// The North American ring: 440 and 480 Hz together, two seconds on and four off.
const RING = { tones: [440, 480], on: 2, every: 6, volume: 0.08, rings: 20 };

function soundOut(): AudioContext | null {
  const Context = typeof window === "undefined" ? undefined : window.AudioContext;
  if (!Context) return null;
  const context: any = new Context();
  // Through the headphones they chose; a browser that cannot choose uses the computer's.
  if (chosenSpeaker() && context.setSinkId) context.setSinkId(chosenSpeaker()).catch(() => undefined);
  void context.resume?.()?.catch(() => undefined); // closed before the browser let it play
  return context;
}

/** Plays the ring (or `rings` of them) until the function it gives back is called. */
export function startRinging(rings = RING.rings, context: AudioContext | null = soundOut()): () => void {
  if (!context) return () => {};
  const volume = context.createGain();
  volume.gain.value = 0;
  volume.connect(context.destination);
  for (const tone of RING.tones) {
    const source = context.createOscillator();
    source.frequency.value = tone;
    source.connect(volume);
    source.start();
  }
  const from = context.currentTime + 0.05;
  for (let n = 0; n < rings; n += 1) {
    const at = from + n * RING.every;
    // Eased in and out, so it does not click.
    volume.gain.setValueAtTime(0, at);
    volume.gain.linearRampToValueAtTime(RING.volume, at + 0.03);
    volume.gain.setValueAtTime(RING.volume, at + RING.on - 0.03);
    volume.gain.linearRampToValueAtTime(0, at + RING.on);
  }
  let playing = true;
  return () => {
    if (!playing) return;
    playing = false;
    void context.close().catch(() => undefined);
  };
}

/** Calls `onLevel` with how loud a microphone is, 0 to 1, about ten times a second, until the function it gives back is called. */
export function watchLevel(stream: MediaStream, onLevel: (level: number) => void): () => void {
  const context = new AudioContext();
  void context.resume().catch(() => undefined);
  const meter = context.createAnalyser();
  meter.fftSize = 1024;
  context.createMediaStreamSource(stream).connect(meter);
  const wave = new Float32Array(meter.fftSize);
  const timer = setInterval(() => {
    meter.getFloatTimeDomainData(wave);
    onLevel(loudness(wave));
  }, 100);
  return () => {
    clearInterval(timer);
    void context.close().catch(() => undefined);
  };
}

/** How loud a piece of sound is on the bar: from -60 dB (0, a quiet room) to -10 dB (1, talking close to the microphone). */
export function loudness(wave: ArrayLike<number>): number {
  let sum = 0;
  for (let i = 0; i < wave.length; i += 1) sum += wave[i] * wave[i];
  const decibels = 10 * Math.log10(sum / (wave.length || 1) || 1e-12);
  return Math.min(1, Math.max(0, (decibels + 60) / 50));
}

// Telnyx says "busy" (486) for a busy phone and also when its own network could not deliver the call: its call records then say Q.850
// 34 or 41 instead of 17. On 29 December 2026 those took 2 to 6 seconds, and calls people really declined took 11 or more.
const TOO_SOON_TO_DECLINE = 8;

/** What a call that was never answered came to, from the carrier's reason (hangup_cause in services/telnyx/calls.go) and how many seconds it took. */
export function unansweredReason(cause: string, sipCode = "", seconds = Infinity): string {
  // The phone company's own refusal, like too many calls at once: the lead's phone never rang (services/telnyx/account_limit.go).
  if (sipCode === "403") return "The phone company did not put the call through, so their phone did not ring. Try again in a moment.";
  switch (cause) {
    case "user_busy":
    case "busy":
      return seconds < TOO_SOON_TO_DECLINE
        ? "The call ended at once. They may be on another call, or the phone company could not reach their phone. If it happens every time, the phone company has a problem with this number."
        : "Their line was busy, or they declined the call.";
    case "call_rejected":
    case "rejected":
      return "The call was declined, by them or by their phone or network.";
    case "timeout":
    case "no_answer":
    case "originator_cancel":
    case "normal_clearing":
      return "Nobody answered.";
    case "not_found":
    case "unallocated_number":
    case "invalid_number_format":
    case "number_changed":
    case "no_route_destination":
      return "This number is not in service.";
    default:
      return "The call did not get through.";
  }
}
