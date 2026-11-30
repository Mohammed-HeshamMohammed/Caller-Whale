-- The staff's own work, kept in one shape for every kind of it (staff_records.go lists the kinds and their steps): the sales inbox, notes
-- and tasks about an agency, business checks, contracts, privacy and traceback requests, reviews after an outage, and so on.
CREATE TABLE IF NOT EXISTS staff_records (
  id          TEXT PRIMARY KEY,
  kind        TEXT NOT NULL,
  org_id      TEXT NOT NULL DEFAULT '',
  title       TEXT NOT NULL,
  body        TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL,
  closed      BOOLEAN NOT NULL DEFAULT false,
  fields      JSONB NOT NULL DEFAULT '{}',
  assignee_id TEXT NOT NULL DEFAULT '',
  due_at      BIGINT NOT NULL DEFAULT 0,
  created_by  TEXT NOT NULL DEFAULT '',
  created_at  BIGINT NOT NULL,
  updated_at  BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS staff_records_kind_idx ON staff_records (kind, closed, due_at);
CREATE INDEX IF NOT EXISTS staff_records_org_idx ON staff_records (org_id) WHERE org_id <> '';
-- What was said and changed on a record, in order.
CREATE TABLE IF NOT EXISTS staff_record_notes (
  id        BIGSERIAL PRIMARY KEY,
  record_id TEXT NOT NULL REFERENCES staff_records(id) ON DELETE CASCADE,
  at        BIGINT NOT NULL,
  by_id     TEXT NOT NULL DEFAULT '',
  note      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS staff_record_notes_idx ON staff_record_notes (record_id, at);
