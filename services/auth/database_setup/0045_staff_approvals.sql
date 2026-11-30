-- A second approval for dangerous staff actions (pausing an agency, giving a membership, breach notices, making a system admin): the
-- action waits here until another founder approves or refuses it. Approving runs the stored payload as the person who asked.
CREATE TABLE IF NOT EXISTS staff_approvals (
  id         TEXT PRIMARY KEY,
  action     TEXT NOT NULL,
  payload    JSONB NOT NULL,
  summary    TEXT NOT NULL,
  asked_by   TEXT NOT NULL,
  asked_at   BIGINT NOT NULL,
  decided_by TEXT NOT NULL DEFAULT '',
  decided_at BIGINT,
  decision   TEXT NOT NULL DEFAULT '' CHECK (decision IN ('', 'approved', 'refused', 'failed')),
  failure    TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS staff_approvals_waiting_idx ON staff_approvals (asked_at) WHERE decided_at IS NULL;
