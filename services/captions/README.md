# Captions

Live captions made on our own servers (AI-11). The carrier only carries the call's sound here; no outside transcription service hears
a call. Speech is heard with [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) and an open streaming model, on CPU.

```
lead and agent ──► Telnyx ──(call audio, both sides, websocket)──► captions ──(lines, as said and when finished)──► dialer
```

1. When a captioned call is answered, the dialer asks Telnyx to stream the call's audio, both tracks, to this server
   (`streaming_start`). The address names the call and the agency's language, expires after 10 minutes, and is signed with
   `CAPTIONS_TOKEN`, which only the dialer and this server know (services/telnyx/captions_stream.go).
2. This server refuses any other address before it becomes a websocket: `403` for a wrong or expired signature, `404` for a language
   it has no model for, `503` past `CAPTIONS_MAX_CALLS`.
3. Telnyx's `start`, `media` and `stop` messages carry 20 ms of G.711 audio (PCMU or PCMA, 8 kHz) per track. Each track has its own
   listener: inbound is the lead, outbound is the agent. Audio is heard in 100 ms pieces.
4. The words of the line still being said go to the dialer at most four times a second per side; a line is finished when the speaker
   pauses (0.8 s of quiet after speech), and goes at once, with how sure the model was (the mean of its token probabilities).
5. Lines go to the dialer's `POST /internal/v1/captions` with the same token, one at a time and in the order heard. When the call
   stops, whatever was still being said is finished.

Nothing is kept: audio is heard and dropped, and the lines live in the dialer, which removes them after the agency's keeping time.

## Speed

One CPU core hears a call's audio about 14 times faster than it is spoken with the English model (tested on a 4.8 s phone recording:
0.34 s). A call is two tracks, so a core takes about seven calls at once; `CAPTIONS_THREADS` is about one per core, and
`CAPTIONS_MAX_CALLS` keeps a container from taking more than it can hear.

## Models

The image fetches the models from sherpa-onnx's GitHub releases when it is built, and keeps only the files it hears with:

| Language | Model | In the image |
| --- | --- | --- |
| English | `sherpa-onnx-streaming-zipformer-en-2023-06-26` (Apache 2.0) | always, at `/models/en` (70 MB) |
| Spanish | `sherpa-onnx-streaming-zipformer-es-kroko-2025-08-06` | only with `--build-arg ES_MODEL=…`, at `/models/es`; then set `CAPTIONS_MODEL_ES=/models/es` |

The Spanish model's licence is on its maker's page (Banafo, Kroko-ASR), which could not be read when this was built: check it before
building it in. Without it, a Spanish-captioned call gets no captions (the stream is refused with `404`) and nothing else changes.

## Settings

See `env/captions.production.example`. Telnyx must reach this server from the internet, through the gateway: its
`ROUTES` has `captions.callerwhale.com=http://captions:8130` and `CAPTIONS_HOST=captions.callerwhale.com`, so only the
audio socket (`GET /media`, a websocket) is answered there and the health address stays private. Then set the dialer's
`CAPTIONS_STREAM_URL=wss://captions.callerwhale.com/media`. Running it in production, accuracy and translated captions are
tasks AI-17, AI-18 and AI-19.

## Tests

`python -m unittest discover -s tests -v`. Most tests use a stand-in recogniser; `RealSpeechTest` hears a real phone recording with a
model: set `CAPTIONS_TEST_MODEL_EN` to an unpacked sherpa-onnx streaming English model folder (CI fetches the small
`sherpa-onnx-streaming-zipformer-en-20M-2023-02-17`).
