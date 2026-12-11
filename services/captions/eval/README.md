# Captions accuracy test (AI-18)

A small, repeatable way to compare ways of hearing calls before changing a model.

1. `lines.txt`: 25 call-like lines with names, streets, towns, prices and callback times.
2. `make.py <models folder>`: speaks each line in a different voice (the open `vits-piper-en_US-libritts_r-medium` voice, with
   `pip install piper-tts`), turns it into 8 kHz mu-law phone audio, adds noise about 12 dB under the voice to every second line, and
   writes `audio/` and `set.json`. The names in each line are kept, to count how many were missed.
3. `score.py <models folder> <ways…>`: prints the share of words wrong, the names missed and the work per second of audio for each
   way: `now` (the streaming model alone), `beam`, `nemo-stream`, `2nd:whisper`, `2nd:moonshine`, `2nd:parakeet`. `SHOW=1` prints
   the lines it got wrong.

The models come from [sherpa-onnx's releases](https://github.com/k2-fsa/sherpa-onnx/releases). The voices are synthetic, so a set of
recorded calls (with the people's consent) should replace them before the numbers are relied on. The results so far are in
`../README.md`.
