-- Goals (D-goals): a number to reach per day, week or month, for the whole agency, one team or one person: calls made, people
-- reached, leads qualified, callbacks set, tasks done or leads worked. A person's own goal comes before their team's, which comes
-- before the agency's. The owner or an admin sets any goal; a team's leads set their teams' goals and their people's.
CREATE TABLE IF NOT EXISTS goals (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  team_id uuid,
  user_id uuid,
  metric text NOT NULL CHECK (metric IN ('dials', 'connects', 'qualified', 'callbacks', 'tasks_done', 'leads_worked')),
  period text NOT NULL CHECK (period IN ('day', 'week', 'month')),
  target integer NOT NULL CHECK (target BETWEEN 1 AND 100000),
  set_by uuid,
  set_at timestamptz NOT NULL DEFAULT now(),
  CHECK (team_id IS NULL OR user_id IS NULL)
);
CREATE UNIQUE INDEX IF NOT EXISTS goals_one ON goals (org_id, coalesce(team_id::text, ''), coalesce(user_id::text, ''), metric, period);
ALTER TABLE goals ENABLE ROW LEVEL SECURITY;
ALTER TABLE goals FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON goals;
CREATE POLICY org_isolation ON goals USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
