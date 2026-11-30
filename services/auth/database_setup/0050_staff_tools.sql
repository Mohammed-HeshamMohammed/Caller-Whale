-- Help articles the staff wrote or changed (staff_tools.go). One with the address of a built-in article replaces it; a hidden one hides it.
CREATE TABLE IF NOT EXISTS help_articles (
  slug       TEXT PRIMARY KEY,
  topic      TEXT NOT NULL,
  title      TEXT NOT NULL,
  body       TEXT NOT NULL,
  hidden     BOOLEAN NOT NULL DEFAULT false,
  updated_by TEXT NOT NULL,
  updated_at BIGINT NOT NULL
);
-- When each person was last asked whether they would recommend Caller Whale. The answers are staff records of the kind survey.
CREATE TABLE IF NOT EXISTS survey_asks (
  user_id TEXT PRIMARY KEY,
  at      BIGINT NOT NULL
);
-- What the background sends once for a period, like the founders' week.
CREATE TABLE IF NOT EXISTS staff_marks (
  name TEXT PRIMARY KEY,
  at   BIGINT NOT NULL
);
