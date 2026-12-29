# Speech engine

Caller Whale's own live captions and translation (AI-11, AI-18, AI-19). Telnyx streams each answered call's audio here, and the
engine sends the dialer each side's words as they are said, then each finished line with punctuation and, when the agency picked a
second language, its translation. No call audio or text goes to an outside speech or translation company, and the engine keeps none.

## How it is built

One program, one container. Each part is written in the language that is best at it:

| Part | Language | What it does |
| --- | --- | --- |
| The core (`server`, `hear`, `cmd/speech-engine`) | Go | Takes the call's audio socket, decodes phone audio, keeps each side's line, decides when to hear a line again, and sends lines to the dialer. |
| Hearing (`hear`) | C++ through Go ([sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx), ONNX Runtime) | A small streaming model for the words as they are said; NVIDIA Parakeet TDT 0.6B for the finished line and to refresh the live words; a punctuation model when there is no Parakeet. |
| Translation (`translate`) | C++ through a small C bridge ([CTranslate2](https://github.com/OpenNMT/CTranslate2), [SentencePiece](https://github.com/google/sentencepiece)) | Mozilla's English↔Spanish models, int8 on the CPU. |
| Model building and the accuracy test (`tools`) | Python, at build time only | Converts Mozilla's models for CTranslate2 (`build_translate_models.py`) and makes and scores the test set (`tools/eval`). Nothing in Python runs on a call. |

Everything a call needs runs in one process, so a finished line and its translation leave together, with no hop between services.

## How a line is heard

1. The streaming model shows words as they are said, every 250 ms.
2. About once a second (`CAPTIONS_REFRESH_SECONDS`, 1.0) while a line is under 12 seconds, a second recogniser hears the line so far
   again, if a slot is free, and its words replace the streaming ones. New words after that point are added as they come. A refresh
   that took longer than the interval puts the next one off by as long as it took, so a side on a busy server keeps up with its own
   audio. Without that, a long Spanish line on a 4-core machine fell 8 seconds behind: the agent's opening line showed at 15.9 s
   instead of 8.8 s, after the lead's reply.
3. When the speaker stops, the whole line is heard once more: that is the finished line, punctuated and capitalised,
   with its confidence. Which recogniser does 2 and 3 depends on how busy the server is (Levels). Then it is translated if the agency asked for it.

On 25 call-like lines in synthetic voices as noisy 8 kHz phone audio (`tools/eval`, scored by `cmd/speech-eval`):

| Way | Words wrong while speaking | Words wrong, finished line | Finished lines punctuated | Work per second of call |
| --- | --- | --- | --- | --- |
| Streaming model only (before) | 26.3% | 26.3% | 0 of 25 | 0.07 s |
| + accurate finished line | 26.3% | 7.4% | 25 of 25 | 0.23 s |
| + refresh once a second (as at level best) | 7.4% | 7.4% | 25 of 25 | 0.56 s |
| Punctuation model only | 26.3% | 26.3% | 20 of 25 | 0.07 s |

Tried and left out: cleaning each line's audio with sherpa-onnx's GTCRN speech denoiser before the accurate pass made it worse on
phone audio (14.8% words wrong against 7.4%, and more work), so the engine has no noise removal.

Each side of a call is heard by its own worker, so the accurate pass over one side's line never holds up the other side's words.
With both sides talking over each other on a real-time test call, the longest wait between the agent's live updates fell from 1.9 s
to 1.2 s and the agent's finished line came 0.8 s sooner. When the dialer falls behind, live words that newer words of the same
side have already replaced are skipped; finished lines are always sent.

The work is per second of someone talking, and the two sides of a call seldom talk at once, so a 4-core server keeps up with about
seven calls; past what it can do, the refresh waits and the live words stay the streaming model's until a slot is free. Translation takes 55 to 78 ms a line. The voices are synthetic: a
set of recorded calls should replace them before these numbers are relied on.

## Levels: fastest first, better when the server has room

Hearing lines again is the costly part, and how much of it a server can do changes with everything else on it. So each language has
two recognisers for it, a quick one and an accurate one, and the engine picks the level itself (`pace`), for all its calls together:

| Level | Live words heard again, every `CAPTIONS_REFRESH_SECONDS` | Finished lines |
| --- | --- | --- |
| Light (where captions start) | quick | quick |
| Fast | quick | accurate |
| Best | accurate | accurate |

In English, when the last refresh already heard the whole line with the same recogniser, its words are the finished line.

Measured on one CPU core on 100 general English lines, 80 real-estate ones and 100 Spanish ones (the sets of `tools/eval`, four
voices or noises each; finished words wrong, and work per second of call):

| Level | English | English, real estate | Spanish |
| --- | --- | --- | --- |
| Light | 11.2%, 0.15 s | 14.1%, 0.15 s | 5.4%, 0.12 s |
| Fast | 6.6%, 0.31 s | 15.4%, 0.31 s | 5.0%, 0.22 s |
| Best | 7.2%, 0.40 s | 15.2%, 0.41 s | 5.0%, 0.42 s |

At light and fast the live words are the quick recogniser's: 11.2%, 14.1% and 6.4% wrong.

- **Up one level** after 10 s in which the whole server's processor was under 65% used (50% for best), at least 15% of its memory was available and
  no side of a call was half a second late. A level that did not hold for a minute is tried again later each time (10 minutes at most).
- **Down one level** when the processor is over 85% used, less than 8% of memory is available, or a side is 1.5 s late; at most every
  3 s. The time a finished line takes is not counted as late unless the side stays late for 3 s after it.
- **Caller Whale's owner may pick a level** for every call instead (management dashboard, Calling and data, Captions and voicemail; `level` in the
  signed stream address). Calls that start after that stay there whatever the server's load, even when it makes them late.
- At every level a side that is late skips refreshes until it caught up. After 5 s without calls the next call starts at light.

The processor and memory are the whole server's, read once a second during calls from `/proc`, which Docker shows as the host's. The
monitoring's node-exporter reads the same numbers, but only every 15 s and on its own network; captions do not depend on it. Time the
host gives to other customers counts as used. If the numbers cannot be read, captions stay at light.
`GET /healthz` says the level, and each change is in the log with the numbers behind it.

This was made after the first test on the live server (2026-12-16; 2 cores shared with everything else): one call's finished lines
came 3 to 12 s late. It still has to be timed on the live server.

## Models and licences

Put in the image by the Dockerfile's `models` stage, under `/models`:

- `en`: sherpa-onnx streaming Zipformer, English (Apache 2.0).
- `en-final`: NVIDIA Parakeet TDT 0.6B v2, int8 (CC-BY-4.0). Without it, `punct-en` (sherpa-onnx's online punctuation model) is used.
- `translate/en-es`, `translate/es-en`: Mozilla's translation models (MPL-2.0), converted to CTranslate2 int8.
- `en-quick`: NVIDIA Parakeet TDT-CTC 110M, int8 (CC-BY-4.0).
- `es-final`: NVIDIA Parakeet TDT 0.6B v3, int8 (CC-BY-4.0, 25 languages), and `es-quick`: NVIDIA's Spanish FastConformer Hybrid Large
  P&C, int8 (CC-BY-4.0). A README beside each names the model, NVIDIA and the licence; NVIDIA does not endorse Caller Whale.
- `vad/silero_vad.onnx`: Silero VAD (MIT), which tells when someone starts and stops talking.

They are downloaded by name, and their publisher sometimes replaces a file under the same name. The image's build ends with
`speech-engine -check`, which opens every model as the user the engine runs as, so one that cannot be opened stops the build.

### Real-estate words

Parakeet hears ordinary English well but mishears the trade's words: on 20 call lines full of them (`tools/eval/lines_re.txt`,
`make.py ... re`) it wrote "RV" for ARV, "this growth" for escrow, "lie in" for lien, "Hoe" for HOA and "Doku Sahine" for
DocuSign. The English accurate pass now listens for the words in `hear/hotwords-en.txt` (the image puts them beside the model as
`hotwords.txt`, with a `bpe.vocab` made from its `tokens.txt`), searching four paths and favouring those words at a strength of 1.0:

| Strength | Real-estate set, finished words wrong | General set, finished words wrong |
| --- | --- | --- |
| No list (before) | 14.9% | 7.4% |
| **1.0 (the engine)** | **13.6%** | **7.4%** |
| 1.5 | 13.2% | 8.1% |
| 3 | 26.8% (the words take over whole lines) | |

Add a word to the list only when calls show it misheard; at higher strengths the list starts writing its words where none were said.

## Spanish

Spanish has no streaming model with a licence we could check, so it is heard without one (`hear/vad.go`): Silero VAD tells when a
line starts and ends, keeping the 0.8 s before speech was noticed so the first word is not cut, and a recogniser (see Levels) hears the line so far
about once a second for the live words, then the whole line when the speaker stops. If the finished pass hears nothing (it
rarely does on a line it heard words in a moment before), the last live words are the finished line.

On 25 call-like Spanish lines in four synthetic voices (Spain, Mexico, Argentina) as noisy phone audio, numbers left out of the
count because the models write them as words or digits, both right:

| Way | Words wrong while speaking | Words wrong, finished line | Finished lines punctuated | Work per second of call |
| --- | --- | --- | --- | --- |
| Kroko streaming model alone (licence unchecked) | 13.7% | 10.3% | 9 of 25 | 0.05 s |
| Kroko + Parakeet v3 (licence unchecked) | 7.8% | 8.8% | 25 of 25 | 0.58 s |
| Silero VAD + Parakeet v3 | 8.3% | 7.8% | 25 of 25 | 0.49 s |
| Silero VAD + Parakeet Ultra, int8 | 5.9% | 6.9% | 25 of 25 | 0.50 s |
| Silero VAD + Parakeet Ultra, full size | 3.4% | 3.9% | 25 of 25 | 0.64 s |

The first live words come about 0.6 s into a line (the streaming English way shows them sooner). Parakeet writes numbers as
digits ("210-555-0101"), which reads better in a CRM. For English, v2 stays: as the finished pass, v3 got 13.7% of English words wrong and Ultra 9.6%, against v2's 7.4%. NVIDIA's streaming
Parakeet (parakeet-unified-en-0.6b, 560 ms chunks, NVIDIA Open Model License) was tried for the English live words and left
out: 13.7% of live words wrong against the zipformer's 7.4%, at 7.1 s of work per second of call on a CPU. OpenAI's Whisper was
tried as the English finished pass too (MIT, through sherpa-onnx) and left out: large-v3 got 8.1% of words wrong at 17.5 s of work
per second of call, turbo 11.1% at 3.6 s, distil-large-v3.5 13.3% at 3.3 s.
Full-size Parakeet Ultra was the engine's Spanish until 2026-12-16. On 100 lines it got 4.5% of finished words wrong against 5.0% for
v3 int8 and 5.9% for Ultra int8, but took 2.7 GB of memory against 1.2 GB, on a server that had begun to swap. So v3 int8 is the
accurate pass now, and NVIDIA's Spanish FastConformer (5.4%, at a fifth of the work) the quick one. `--build-arg ES_FINAL_MODEL=`
leaves Spanish out, and an empty `EN_QUICK_MODEL` or `ES_QUICK_MODEL` leaves a quick one out. For English the full-size v2 did
worse than its int8 version (8.5% of finished words wrong against 7.4%), so English stays int8.

## Translation

On 30 English↔Spanish call lines (`tools/eval/translate_pairs.tsv`), scored with chrF (higher is closer to the reference), one
CPU thread, greedy decoding:

| Model | English→Spanish | Spanish→English | Time per line |
| --- | --- | --- | --- |
| Mozilla's Firefox Translations teachers (the engine, MPL-2.0) | 75.3 | 80.1 | 0.15 s |
| Opus-MT tc-big en-es and opus-mt es-en (CC-BY-4.0, Apache-2.0) | 74.1 | 75.7 | 0.1–0.2 s |
| MADLAD-400 3B (Apache-2.0) | 76.4 | 76.1 | 2.4 s |
| M2M-100 1.2B (MIT) | 59.5 | 68.8 | 1.3 s |

Mozilla's stay: none of the bigger models is better both ways, and MADLAD-400 is 15 times slower for one point English→Spanish.

A finished line is translated one sentence at a time. Given two at once, the models sometimes leave the second out: "What kind of
offer are we talking about? I'm not sure what it's worth right now." came back as only the question.

## Telling a voicemail from a person

When Caller Whale's owner picks our own detector (management dashboard, Calling and data, Captions and voicemail), the dialer streams the
lead's side of each answered call here, with the captions or alone, and package `detect` answers within 6 seconds of audio. The caller
is connected from the start and does not wait for it:

- **machine** only for what voicemails say ("leave a message", "after the tone"; English and Spanish) or a beep after talking. Talking for
  long is never enough: hanging up on a person is the worst mistake.
- **human** when someone says something else and waits.
- **not_sure** for silence, a phone menu, an assistant that screens calls, or no answer in time. The call goes on.

After a voicemail it listens on for the beep, so a recorded message starts at the right moment. Silero VAD tells when someone talks, and the
words come from Parakeet v3 (the Spanish model, which knows English too), so an engine built without Spanish has no detector. It works beside
the captions, not after them.

Measured 2026-12-16 on 437 test calls: none of 329 people was taken for a voicemail (230 of them real phone callers, MInDS-14, CC-BY-4.0). Of
96 voicemails, in computer voices, 73 were caught (76%), half within 3 seconds; the other 23 would go on until the caller hangs up. The beep was heard on all
58 caught ones that had one. Missed are greetings that say nothing a voicemail says, or only after a pause ("Hi, this is Carol. …"). The 110M
English model caught fewer (58) and not Spanish. A call takes 1.15 s of work on one core. Not yet tried on real voicemails.

`tools/eval/make_greetings.py` makes test calls from `greetings.txt`, and `speech-eval -detect` scores them.

## Settings

| Variable | Default | Meaning |
| --- | --- | --- |
| `CAPTIONS_TOKEN` | (required, 32+ characters) | Shared with the dialer: checks the dialer's signed audio address and signs the lines sent back. |
| `DIALER_URL` | (required) | Where lines are sent (`POST /internal/v1/captions`). |
| `SPEECH_MODELS` | `/models` | The models folder. |
| `PORT` | 8130 | |
| `CAPTIONS_MAX_CALLS` | 40 | Calls at once; more are refused (503) and the call goes on without captions. |
| `CAPTIONS_THREADS` | 2 | Threads for each model. |
| `CAPTIONS_REFRESH_SECONDS` | 1.0 | How often the live words are heard again at the best level; 0 turns the refresh off. |

Each audio address is signed by the dialer for one call, one language and one translation language, and expires after 10 minutes.

## Trying captions without a call

From the app (Settings, Live captions, Try captions), someone plays a sample call or talks into their microphone, and the page
streams that audio here itself, in the carrier's format (16 kHz L16, the agent as `outbound`, the lead or the microphone as
`inbound`). The dialer signs the address (`POST /api/v1/calls/captions-try`) with a call named `try-…`; for such a stream the lines
come back on the same socket as `{"event":"caption", …}`, the same fields as a call's, and nothing goes to the dialer. A practice
lasts at most 5 minutes, its address must be opened within 2, and each person may start 20 an hour. The sample calls are in
`apps/crm/public/captions-samples`, made by `tools/eval/sample_calls.py` with openly licensed synthetic voices.
`GET /healthz` lists the loaded languages and translations and the calls under way.

## Tests

`go test ./...` needs the C++ headers and libraries (see the `speech-engine` job in `.github/workflows/ci.yml`, which builds them as
the Dockerfile does). With `SPEECH_TEST_MODEL_EN` it hears a real recording (`hear/testdata`); with `SPEECH_TEST_TRANSLATE` it
translates with the real models.
