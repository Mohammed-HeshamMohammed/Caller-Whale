-- Access that ends on a date: a tester for two weeks, a temporary caller for a month. The person who set it, and the person, are
-- emailed two days before; on the day the access is taken away by itself (the staff role, or the place in the agency) and the access
-- history says so. An invitation can carry it (access_days): it starts when the invitation is accepted.
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS access_days INT NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS access_ends (
  scope TEXT NOT NULL,
  org_id TEXT NOT NULL DEFAULT '',
  user_id TEXT NOT NULL,
  ends_at BIGINT NOT NULL,
  set_by TEXT NOT NULL,
  set_at BIGINT NOT NULL,
  reminded_at BIGINT,
  ended_at BIGINT,
  last_error TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (scope, org_id, user_id)
);
CREATE INDEX IF NOT EXISTS access_ends_due ON access_ends (ends_at) WHERE ended_at IS NULL;
