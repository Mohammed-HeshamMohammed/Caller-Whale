-- Live captions for both sides of a call (AI-11, 2026-12-11).
--   - Each finished line keeps how sure the carrier was of it (0 to 1), so the app can show an unsure line as unsure.
--   - The line still being spoken, per side, is kept only while it is spoken: a finished line replaces it, and it goes with the call.
--   - The agency picks the language captions are heard in: English, or Spanish (D285). Signals are read from English captions only.
ALTER TABLE call_captions ADD COLUMN confidence real CHECK (confidence IS NULL OR confidence BETWEEN 0 AND 1);

CREATE TABLE call_caption_live (
  call_id uuid NOT NULL REFERENCES calls(id) ON DELETE CASCADE,
  speaker text NOT NULL CHECK (speaker IN ('lead', 'agent')),
  org_id uuid NOT NULL,
  at timestamptz NOT NULL,
  text text NOT NULL,
  PRIMARY KEY (call_id, speaker)
);

ALTER TABLE sms_settings ADD COLUMN captions_language text NOT NULL DEFAULT 'en' CHECK (captions_language IN ('en', 'es'));
