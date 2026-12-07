-- CRM-42, D406: the shift indicator and Meeting.
--   * Each person starts and ends their own shift (shift_sessions). Managers see who is on shift, late or missing, and the history:
--     start, end, calls, talk time, results, Break, Meeting and idle time.
--   * A shift whose app stays closed 30 minutes ends by itself at the last activity, marked for the manager (ended_by 'idle').
--   * Meeting is a status beside Available, Break and Off: it counts as work time and is shown apart. A manager may set a daily
--     limit for it per person (shifts.meeting_limit_minutes; none: unlimited).

ALTER TABLE agent_status_log DROP CONSTRAINT IF EXISTS agent_status_log_status_check;
ALTER TABLE agent_status_log ADD CONSTRAINT agent_status_log_status_check CHECK (status IN ('available', 'break', 'meeting', 'off'));

ALTER TABLE shifts ADD COLUMN meeting_limit_minutes integer CHECK (meeting_limit_minutes IS NULL OR meeting_limit_minutes BETWEEN 0 AND 1440);

CREATE TABLE shift_sessions (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  started_at timestamptz NOT NULL DEFAULT now(),
  last_activity_at timestamptz NOT NULL DEFAULT now(),
  ended_at timestamptz,
  ended_by text CHECK (ended_by IN ('person', 'idle', 'manager')),
  CHECK ((ended_at IS NULL) = (ended_by IS NULL))
);
-- One open shift per person.
CREATE UNIQUE INDEX shift_sessions_open ON shift_sessions (org_id, user_id) WHERE ended_at IS NULL;
CREATE INDEX shift_sessions_who ON shift_sessions (org_id, user_id, started_at DESC);

ALTER TABLE shift_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE shift_sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY org_isolation ON shift_sessions USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
CREATE POLICY counted_for_deletion ON shift_sessions FOR SELECT
  USING (current_setting('cw.inventory', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));

-- The open shifts, read across agencies by the queue that ends those left idle 30 minutes. No lead data: listed in crossAgencyTables.
CREATE TABLE open_shifts (
  org_id uuid NOT NULL,
  user_id uuid NOT NULL,
  last_activity_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, user_id)
);
CREATE INDEX open_shifts_idle ON open_shifts (last_activity_at);
