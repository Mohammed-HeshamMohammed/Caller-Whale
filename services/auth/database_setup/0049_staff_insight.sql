-- Planned maintenance for the status page, beside the outages.
CREATE TABLE IF NOT EXISTS status_maintenance (
  id           TEXT PRIMARY KEY,
  components   TEXT NOT NULL,
  title        TEXT NOT NULL,
  message      TEXT NOT NULL DEFAULT '',
  starts_at    BIGINT NOT NULL,
  ends_at      BIGINT NOT NULL,
  created_by   TEXT NOT NULL,
  cancelled_at BIGINT
);
-- Staff access reviews: who was looked at, what was decided for each, and who signed it.
CREATE TABLE IF NOT EXISTS access_reviews (
  id        TEXT PRIMARY KEY,
  at        BIGINT NOT NULL,
  by_id     TEXT NOT NULL,
  decisions JSONB NOT NULL,
  note      TEXT NOT NULL DEFAULT ''
);
-- Things outside this service that should report in (backups, a restore test, a test call): when each last did, and whether it worked.
CREATE TABLE IF NOT EXISTS heartbeats (
  name       TEXT PRIMARY KEY,
  at         BIGINT NOT NULL,
  ok         BOOLEAN NOT NULL,
  note       TEXT NOT NULL DEFAULT '',
  every_h    INTEGER NOT NULL DEFAULT 26,
  alerted_at BIGINT NOT NULL DEFAULT 0
);
-- Each usage alert is sent once: an agency passing a share of its minutes in one billing period's month.
CREATE TABLE IF NOT EXISTS usage_alerts (
  org_id TEXT NOT NULL,
  month  TEXT NOT NULL,
  level  INTEGER NOT NULL,
  at     BIGINT NOT NULL,
  PRIMARY KEY (org_id, month, level)
);
