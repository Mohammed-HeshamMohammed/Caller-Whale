-- The daily email while an agency's plan is unpaid and in its grace period (D204, CRM-04): one row per agency, unpaid spell and day,
-- taken before sending, so two copies of the service or a restart never send the same day twice.
CREATE TABLE IF NOT EXISTS plan_grace_emails (
  org_id       TEXT NOT NULL,
  unpaid_since BIGINT NOT NULL,
  day          INTEGER NOT NULL,
  sent_to      INTEGER NOT NULL DEFAULT 0,
  at           BIGINT NOT NULL,
  PRIMARY KEY (org_id, unpaid_since, day)
);
