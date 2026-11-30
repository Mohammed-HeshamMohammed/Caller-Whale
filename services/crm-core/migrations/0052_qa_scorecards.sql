-- QA scorecards: a checklist a team lead scores a call against ("Said who they are", "Asked for the decision maker", ...), each
-- item worth some points, and the reviews of calls with them: the answers, the score, a comment for the caller, and when the caller
-- saw it. The owner or an admin makes the agency's scorecards, a team's leads their team's; reviewers are those who manage the caller.
CREATE TABLE IF NOT EXISTS qa_scorecards (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  team_id uuid,
  name text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
  items jsonb NOT NULL,
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  archived_at timestamptz
);
ALTER TABLE qa_scorecards ENABLE ROW LEVEL SECURITY;
ALTER TABLE qa_scorecards FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON qa_scorecards;
CREATE POLICY org_isolation ON qa_scorecards USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());

CREATE TABLE IF NOT EXISTS qa_reviews (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  call_id uuid NOT NULL REFERENCES call_events(id) ON DELETE CASCADE,
  agent_id uuid NOT NULL,
  reviewer_id uuid NOT NULL,
  scorecard_id uuid NOT NULL REFERENCES qa_scorecards(id),
  answers jsonb NOT NULL,
  score integer NOT NULL,
  max_score integer NOT NULL,
  comment text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  seen_at timestamptz
);
CREATE INDEX IF NOT EXISTS qa_reviews_agent ON qa_reviews (org_id, agent_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS qa_reviews_one ON qa_reviews (call_id, reviewer_id);
ALTER TABLE qa_reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE qa_reviews FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON qa_reviews;
CREATE POLICY org_isolation ON qa_reviews USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
