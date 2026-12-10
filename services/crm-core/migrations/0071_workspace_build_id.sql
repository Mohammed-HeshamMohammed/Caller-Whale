-- CRM-37 review: each build of a whole workspace download has its own id, so a build only finishes the request it started. The time
-- a build started was used before, and two builds can start in the same microsecond.
ALTER TABLE workspace_exports ADD COLUMN build_id uuid;
