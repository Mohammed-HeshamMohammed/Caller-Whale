# Sample calls for trying captions

`en.mp3` and `es.mp3` are the made-up calls the app plays when someone tries live captions without a call (Settings → Workspace → Live captions → Try captions). The agent is on the left channel and the lead on the right, as the carrier streams a call's two sides. They are synthetic voices, not recordings of anyone, made by `engines/speech-engine/tools/eval/sample_calls.py`.

Voices, with their licences:

- English: [piper](https://github.com/rhasspy/piper) `en_US-libritts_r-medium`, trained on [LibriTTS-R](http://www.openslr.org/141/) (CC BY 4.0).
- Spanish agent: piper `es_ES-sharvard-medium`, trained on the [Sharvard corpus](https://datashare.ed.ac.uk/handle/10283/574) (CC BY 3.0).
- Spanish lead: piper `es_MX-ald-medium`, trained on the [Ald Mexican Spanish speech dataset](https://huggingface.co/datasets/rmcpantoja/Ald_Mexican_Spanish_speech_dataset) (Unlicense).
