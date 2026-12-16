-- What every agency's calls run on, picked by Caller Whale's owner in the management dashboard (2026-12-16): how live captions are heard
-- and what tells a voicemail from a person. platform_choices.go names the choices and their values. No row: the usual one.
CREATE TABLE IF NOT EXISTS platform_choices (
    name       text PRIMARY KEY,
    value      text NOT NULL,
    changed_by text NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);
