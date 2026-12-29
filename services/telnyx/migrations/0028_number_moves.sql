-- D444: a number goes from one agency to another without resting. Its owner makes a code, the other agency's owner types it in; or Caller
-- Whale's staff move it. Once taken it goes as soon as it is off the first agency's texting campaign, which the carriers may need minutes for.
CREATE TABLE number_moves (
  phone_number text PRIMARY KEY REFERENCES numbers (phone_number) ON DELETE CASCADE,
  org_id uuid NOT NULL,                      -- the agency that has it
  code_hash bytea UNIQUE,                    -- none: staff move it
  expires_at timestamptz,                    -- of the code
  made_by text NOT NULL,
  to_org uuid,                               -- taken: where it goes
  to_user uuid,
  taken_by text NOT NULL DEFAULT '',
  by_agency boolean NOT NULL DEFAULT true    -- the agencies did it themselves; otherwise staff
);
CREATE INDEX number_moves_on_their_way ON number_moves (phone_number) WHERE to_org IS NOT NULL;

ALTER TABLE number_log DROP CONSTRAINT number_log_action_check;
ALTER TABLE number_log ADD CONSTRAINT number_log_action_check
  CHECK (action IN ('bought', 'given', 'changed', 'taken_back', 'held', 'released', 'locked', 'unlocked', 'freed', 'unpaid', 'covered', 'giving_back', 'kept', 'given_back',
    'moving', 'not_moving', 'moved_out', 'moved_in'));
