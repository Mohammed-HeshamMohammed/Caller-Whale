-- Staff notes on one person (the Members page and the person page): what support did or learned, like "called about billing".
CREATE TABLE IF NOT EXISTS person_notes (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  author_id   text NOT NULL,
  author_name text NOT NULL DEFAULT '',
  note        text NOT NULL,
  created_at  bigint NOT NULL
);
CREATE INDEX IF NOT EXISTS person_notes_user ON person_notes (user_id, created_at DESC);
