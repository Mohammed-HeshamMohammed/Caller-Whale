-- Translated captions (AI-19, 2026-12-11).
--   - The agency may pick a language the lead's finished lines are also shown in, for agents who speak it better than the language
--     the lead is heard in (English or Spanish). Empty: no translation.
--   - Each finished line of the lead's keeps its translation beside it, made on our own translation server (services/translate). It is
--     removed with the line, after the agency's keeping time.
ALTER TABLE sms_settings ADD COLUMN captions_translate_to text CHECK (captions_translate_to IN ('en', 'es'));
ALTER TABLE call_captions ADD COLUMN translation text;
