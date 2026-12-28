-- D436: Caller Whale's staff buy the phone numbers, give them to agencies and take them back; calls are spread over an agency's numbers.
-- user_id stays the person an incoming call or text goes to when no lead has the caller's number.
ALTER TABLE numbers
  ADD COLUMN assigned_to uuid,                                     -- only this person calls new leads from it; none: everyone in the agency
  ADD COLUMN resting boolean NOT NULL DEFAULT false,               -- staff set it aside: calls go out from it only when no other is left
  ADD COLUMN daily_limit int NOT NULL DEFAULT 100 CHECK (daily_limit BETWEEN 1 AND 1000); -- calls in 24 hours before the others go first

-- What staff did with each number: buying one spends money.
CREATE TABLE number_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  at timestamptz NOT NULL DEFAULT now(),
  phone_number text NOT NULL,
  org_id uuid NOT NULL,
  action text NOT NULL CHECK (action IN ('bought', 'given', 'changed', 'taken_back')),
  staff text NOT NULL
);
CREATE INDEX number_log_org ON number_log (org_id, id DESC);

-- Choosing a number reads what each did in the last day and which one the lead last spoke with.
CREATE INDEX calls_from ON calls (org_id, from_number, created_at);
CREATE INDEX calls_to ON calls (org_id, to_number, created_at);
