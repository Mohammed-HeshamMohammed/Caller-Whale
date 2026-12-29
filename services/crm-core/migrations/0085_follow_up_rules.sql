-- The agency's follow-up rules (followups.go), set by the owner or an admin in Settings:
--   * missed_call_days: the next try after a voicemail or a call nobody answered (0: none). 1 is what it always was.
--   * handoff_wait_hours: how long a handoff may wait before the team's leads get a task about it (0: never).
--   * qualified_task: a lead that becomes qualified gets a task to start its deal.
ALTER TABLE orgs ADD COLUMN missed_call_days integer NOT NULL DEFAULT 1 CHECK (missed_call_days BETWEEN 0 AND 30);
ALTER TABLE orgs ADD COLUMN handoff_wait_hours integer NOT NULL DEFAULT 24 CHECK (handoff_wait_hours BETWEEN 0 AND 336);
ALTER TABLE orgs ADD COLUMN qualified_task boolean NOT NULL DEFAULT false;

-- Handoffs asked for from now on that nobody has decided, across agencies, for the timer that tells the team's leads. No row security, as
-- for email_waits: ids and times only, no lead data. tasks are the ones it made, closed when the handoff is decided.
CREATE TABLE handoff_waits (
  handoff_id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  asked_at timestamptz NOT NULL DEFAULT now(),
  told_at timestamptz,
  tasks uuid[] NOT NULL DEFAULT '{}'
);
CREATE INDEX handoff_waits_asked ON handoff_waits (asked_at) WHERE told_at IS NULL;
