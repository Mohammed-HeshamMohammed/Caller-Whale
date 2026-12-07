-- Deleting closed agencies' data after their 30 days (CRM-05): staff turn it on or off here; off until they turn it on. While off, each
-- agency due is only counted (dry_run). On: it is deleted (deleted), refused by a legal hold (refused), or tried again the next day
-- when a service could not be reached or counted (failed).
CREATE TABLE IF NOT EXISTS agency_deletion_switch (
  only_row   BOOLEAN PRIMARY KEY DEFAULT true CHECK (only_row),
  is_on      BOOLEAN NOT NULL DEFAULT false,
  changed_by TEXT NOT NULL DEFAULT '',
  changed_at BIGINT NOT NULL DEFAULT 0
);
INSERT INTO agency_deletion_switch (only_row) VALUES (true) ON CONFLICT DO NOTHING;

ALTER TABLE agency_deletion_checks DROP CONSTRAINT IF EXISTS agency_deletion_checks_mode_check;
ALTER TABLE agency_deletion_checks ADD CONSTRAINT agency_deletion_checks_mode_check CHECK (mode IN ('dry_run', 'deleted', 'refused', 'failed'));
ALTER TABLE agency_deletion_checks ADD COLUMN IF NOT EXISTS deleted_at BIGINT;
