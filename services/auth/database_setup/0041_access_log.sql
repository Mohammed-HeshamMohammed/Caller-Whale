-- The access history (D58 for agencies, and now the management): who invited whom, withdrew, resent or extended an invitation,
-- who accepted, claimed or declined one, and who changed a staff role or gave a membership. Agencies already keep their member
-- changes in authz's record of people; this holds what the sign-in service does, for both. Kept two years, like that record.
CREATE TABLE IF NOT EXISTS access_log (
  id BIGSERIAL PRIMARY KEY,
  scope TEXT NOT NULL,
  org_id TEXT NOT NULL DEFAULT '',
  at BIGINT NOT NULL,
  actor_id TEXT NOT NULL DEFAULT '',
  target_id TEXT NOT NULL DEFAULT '',
  target_email TEXT NOT NULL DEFAULT '',
  action TEXT NOT NULL,
  detail JSONB NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS access_log_where ON access_log (scope, org_id, at DESC);
