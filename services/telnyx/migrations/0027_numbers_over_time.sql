-- D442: numbers over time. An agency gives one back at the end of the time it is paid for; one it took and nobody covers any more goes on
-- payment hold; and one that left an agency rests before another gets it.
ALTER TABLE numbers
  ADD COLUMN by_agency boolean NOT NULL DEFAULT false,  -- the agency took it itself. Only these are ever put on payment hold: one staff gave stays
  ADD COLUMN unpaid_at timestamptz,                     -- payment hold: nothing goes out from it until it is covered again
  ADD COLUMN ends_at timestamptz;                       -- given back: it works until then, and then leaves the agency
UPDATE numbers n SET by_agency = true WHERE EXISTS (SELECT 1 FROM number_log l WHERE l.phone_number = n.phone_number AND l.org_id = n.org_id AND l.action = 'bought' AND l.by_agency);
CREATE INDEX numbers_ending ON numbers (ends_at) WHERE ends_at IS NOT NULL;

ALTER TABLE number_log DROP CONSTRAINT number_log_action_check;
ALTER TABLE number_log ADD CONSTRAINT number_log_action_check
  CHECK (action IN ('bought', 'given', 'changed', 'taken_back', 'held', 'released', 'locked', 'unlocked', 'freed', 'unpaid', 'covered', 'giving_back', 'kept', 'given_back'));

-- Where a number rests after it left an agency, so that the next one gets neither its bad name nor its callers. The agency that had it may
-- have it again. A trigger, so that it holds however the number left: also when the agency itself is deleted.
CREATE TABLE number_rests (
  phone_number text PRIMARY KEY,
  last_org uuid NOT NULL,
  until timestamptz NOT NULL
);
CREATE FUNCTION number_rests_after_leaving() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
  INSERT INTO number_rests (phone_number, last_org, until) VALUES (OLD.phone_number, OLD.org_id, now() + interval '90 days')
    ON CONFLICT (phone_number) DO UPDATE SET last_org = EXCLUDED.last_org, until = EXCLUDED.until;
  RETURN NULL;
END $$;
CREATE TRIGGER numbers_rest AFTER DELETE ON numbers FOR EACH ROW EXECUTE FUNCTION number_rests_after_leaving();
-- Those taken back lately rest for what is left of their 90 days.
INSERT INTO number_rests (phone_number, last_org, until)
  SELECT DISTINCT ON (phone_number) phone_number, org_id, at + interval '90 days' FROM number_log l
  WHERE action = 'taken_back' AND at > now() - interval '90 days' AND NOT EXISTS (SELECT 1 FROM numbers n WHERE n.phone_number = l.phone_number)
  ORDER BY phone_number, id DESC;
