-- D439: an agency says who uses its numbers and can put one on hold; Caller Whale's staff can lock one. Two switches apart, so that
-- lifting one never lifts the other. Neither touches calls and texts coming in: a lead's STOP must always arrive.
ALTER TABLE numbers
  ADD COLUMN held_at timestamptz,                   -- the agency's owner, or staff: nothing goes out from it
  ADD COLUMN locked_at timestamptz,                 -- staff only
  ADD COLUMN lock_reason text NOT NULL DEFAULT '';  -- what the agency is told

ALTER TABLE number_log DROP CONSTRAINT number_log_action_check;
ALTER TABLE number_log
  ADD CONSTRAINT number_log_action_check CHECK (action IN ('bought', 'given', 'changed', 'taken_back', 'held', 'released', 'locked', 'unlocked', 'freed')),
  ADD COLUMN by_agency boolean NOT NULL DEFAULT false,  -- someone in the agency did it; otherwise Caller Whale
  ADD COLUMN note text NOT NULL DEFAULT '';             -- why it was locked
