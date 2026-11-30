-- Shifts, attendance and timesheets. The phone service tells the CRM each time someone sets their status (available, break, off);
-- the time between changes is their worked and break time. A manager sets each person's shift (days and hours, in a time zone, with
-- minutes of grace before "late"), corrects a day's worked minutes with a note, and approves the days for payroll.
CREATE TABLE IF NOT EXISTS agent_status_log (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  status text NOT NULL CHECK (status IN ('available', 'break', 'off')),
  at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS agent_status_log_who ON agent_status_log (org_id, user_id, at);
ALTER TABLE agent_status_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_status_log FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON agent_status_log;
CREATE POLICY org_isolation ON agent_status_log USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());

CREATE TABLE IF NOT EXISTS shifts (
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  time_zone text NOT NULL,
  days jsonb NOT NULL,
  grace_minutes integer NOT NULL DEFAULT 10 CHECK (grace_minutes BETWEEN 0 AND 120),
  set_by uuid,
  set_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, user_id)
);
ALTER TABLE shifts ENABLE ROW LEVEL SECURITY;
ALTER TABLE shifts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON shifts;
CREATE POLICY org_isolation ON shifts USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());

CREATE TABLE IF NOT EXISTS timesheet_days (
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  day date NOT NULL,
  adjusted_minutes integer CHECK (adjusted_minutes IS NULL OR adjusted_minutes BETWEEN 0 AND 1440),
  note text NOT NULL DEFAULT '',
  approved_by uuid,
  approved_at timestamptz,
  PRIMARY KEY (org_id, user_id, day)
);
ALTER TABLE timesheet_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE timesheet_days FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON timesheet_days;
CREATE POLICY org_isolation ON timesheet_days USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
