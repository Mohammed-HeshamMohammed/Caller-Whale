-- D442: an agency has more phone numbers it took itself than its plan and its payments cover, since when, and what its owner was told.
-- No row: all are covered. No row security, as for number_buying: only a timer writes it, for one agency by its id.
CREATE TABLE IF NOT EXISTS numbers_not_covered (
  org_id   uuid PRIMARY KEY,
  since    timestamptz NOT NULL,
  how_many int NOT NULL CHECK (how_many > 0),
  told     int NOT NULL DEFAULT 0  -- 1: at the start, 2: before they stop, 3: when they stopped, 4: when they left
);
