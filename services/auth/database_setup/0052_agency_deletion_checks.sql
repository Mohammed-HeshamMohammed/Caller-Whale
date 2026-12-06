-- Closed agencies whose 30 days to reopen are over (D82, D206; CRM-05). Deleting is a dry run until the lawyer's list of what must be
-- kept (LAW-12) exists: each row is the latest count of what would be deleted, from each service that holds agency data.
CREATE TABLE IF NOT EXISTS agency_deletion_checks (
  org_id        TEXT PRIMARY KEY,
  name          TEXT NOT NULL DEFAULT '',
  due_at        BIGINT NOT NULL,
  checked_at    BIGINT NOT NULL,
  mode          TEXT NOT NULL CHECK (mode IN ('dry_run')),
  report        JSONB NOT NULL,
  founders_told BOOLEAN NOT NULL DEFAULT false
);
