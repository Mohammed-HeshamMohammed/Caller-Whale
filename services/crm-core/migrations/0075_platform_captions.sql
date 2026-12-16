-- How live captions are heard, for every agency (2026-12-16): Caller Whale's owner picks one of the speech engine's levels in the
-- management dashboard, from quickest (light) to most accurate (best). Empty, or no row: automatic, the engine starts with the quickest
-- and goes up while the server has room.
CREATE TABLE IF NOT EXISTS platform_captions (
    only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    level text NOT NULL DEFAULT '' CHECK (level IN ('', 'light', 'fast', 'best')),
    changed_by text NOT NULL DEFAULT '',
    changed_at timestamptz NOT NULL DEFAULT now()
);
