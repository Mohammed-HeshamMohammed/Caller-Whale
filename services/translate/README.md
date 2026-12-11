# translate

Our own translation server for translated captions (AI-19). The dialer sends each of the lead's finished caption lines here
when the agency picked another language to see them in, and keeps the answer beside the line. Nothing goes to an outside
service, and nothing is kept here.

| | |
| --- | --- |
| Language | Python 3.13 |
| Port | 8131, private: no gateway route, only the dialer reaches it |
| Image | `services/translate/Dockerfile`, its own image |
| Models | Mozilla's [Firefox Translations models](https://github.com/mozilla/firefox-translations-models) (MPL-2.0), English to Spanish and Spanish to English |
| Runtime | [CTranslate2](https://github.com/OpenNMT/CTranslate2), int8 on CPU |

## How it works

- `POST /v1/translate` `{"text", "from", "to"}` with `Authorization: Bearer <TRANSLATE_TOKEN>` answers `{"text"}`.
  A line is at most 2,000 characters. An unknown pair is a 404, a missing or wrong token a 401.
- `GET /healthz` answers `{"ok": true, "pairs": [...]}`.
- Each pair is a folder named for it under `TRANSLATE_MODELS` (`/models/en-es`, `/models/es-en`), holding the converted model and
  Mozilla's SentencePiece vocabulary (`vocab.spm`, one for both languages).

## The models

`build_models.py` runs while the image is built: it downloads each pair's model and vocabulary from Mozilla's public bucket, checks
their SHA-256 hashes, and converts them to CTranslate2 int8 (about 210 MB a pair). It uses Mozilla's teacher models: the smaller
student models use a decoder CTranslate2 cannot run. A line takes about a fifth of a second on one core.

Mozilla's models are under the Mozilla Public License 2.0; the converted files keep that licence.

## Settings

| Variable | |
| --- | --- |
| `TRANSLATE_TOKEN` | Secret, 32+ characters, the same as the dialer's `TRANSLATE_TOKEN` |
| `TRANSLATE_MODELS` | The pairs folder; default `/models` |
| `TRANSLATE_THREADS` | Threads translating; default 2 |
| `PORT` | Default 8131 |

## Tests

```
python -m unittest discover -s tests -v
```

A stand-in translator checks the server's rules. With `TRANSLATE_TEST_MODELS` set to a folder of built pairs, the real models
translate call lines both ways too.
