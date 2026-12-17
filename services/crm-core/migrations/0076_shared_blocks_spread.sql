-- Caller Whale's database (0032): why staff added a number, and when its block was written onto the leads of every agency. A number that
-- was already confirmed has no spread_at, so the first pass after this migration catches up on it.
ALTER TABLE shared_blocks ADD COLUMN note text NOT NULL DEFAULT '' CHECK (length(note) <= 500);
ALTER TABLE shared_blocks ADD COLUMN spread_at timestamptz;
