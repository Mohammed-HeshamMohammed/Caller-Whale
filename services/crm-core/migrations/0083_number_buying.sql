-- D440: what Caller Whale's staff set about an agency taking its own phone numbers. No row: it may, as many as its plan comes with.
-- No row security, as for agency_limits: only the staff routes write it, and it is always read for one agency by its id.
CREATE TABLE IF NOT EXISTS number_buying (
  org_id      uuid PRIMARY KEY,
  stopped     boolean NOT NULL DEFAULT false,
  reason      text NOT NULL DEFAULT '',  -- why it is stopped: the owner reads it
  included    int CHECK (included BETWEEN 0 AND 200),  -- instead of the plan's number; NULL: the plan's
  updated_at  timestamptz NOT NULL DEFAULT now(),
  updated_by  text NOT NULL DEFAULT ''
);
