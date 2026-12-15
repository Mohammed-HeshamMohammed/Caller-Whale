# Speech engine accuracy test (AI-18)

A small, repeatable way to compare ways of hearing calls before changing a model.

1. `lines.txt`: 25 call-like lines with names, streets, towns, prices and callback times.
2. `make.py <models folder>`: speaks each line in a different voice (the open `vits-piper-en_US-libritts_r-medium` voice, with
   `pip install piper-tts`), turns it into 8 kHz mu-law phone audio, adds noise about 12 dB under the voice to every second line, and
   writes `audio/` and `set.json`. The names in each line are kept, to count how many were missed.
3. `score.py <models folder> <ways…>`: prints the share of words wrong, the names missed and the work per second of audio for each
   way: `now` (the streaming model alone), `beam`, `nemo-stream`, `2nd:whisper`, `2nd:moonshine`, `2nd:parakeet`. `SHOW=1` prints
   the lines it got wrong.

For Spanish, `make.py <models folder> es` reads `lines_es.txt` in four open Spanish voices into `audio-es/` and `set-es.json`,
`export.py <out folder> es` exports them, and `speech-eval -lang es` leaves numbers out of the score.

4. `export.py <out folder>`: writes the same set as raw 8 kHz samples and `set.json` for the engine's own Go tool, which
   scores the engine's way of hearing (live words, refresh, second pass, punctuation) exactly as it runs:
   `go run ./cmd/speech-eval -set <out folder> -live <model> -finish <model> -punct <model> -refresh 1.0` from `engines/speech-engine`.

`make.py` and `score.py` are in Python because the voice and the other candidate models are easiest to try there; the engine itself is Go
and C++. The models come from [sherpa-onnx's releases](https://github.com/k2-fsa/sherpa-onnx/releases). The voices are synthetic, so a set of
recorded calls (with the people's consent) should replace them before the numbers are relied on. The results so far are in
`../../README.md`.

`make.py <models folder> re` and `export.py <out folder> re` make the real-estate set from `lines_re.txt` (20 lines full of the
trade's words, one English voice) for checking `hear/hotwords-en.txt`. `translate_pairs.tsv` holds 30 English↔Spanish call lines
for scoring translation models (README.md, Translation).
