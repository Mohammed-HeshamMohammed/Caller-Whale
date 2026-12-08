-- The grace email is recorded per person (CRM-04 review): when the email to one owner or admin fails and another's goes, only the
-- one that failed is tried again the next hour. Rows from before have no person and are left to age out.
ALTER TABLE plan_grace_emails ADD COLUMN IF NOT EXISTS user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE plan_grace_emails DROP CONSTRAINT IF EXISTS plan_grace_emails_pkey;
ALTER TABLE plan_grace_emails ADD PRIMARY KEY (org_id, unpaid_since, day, user_id);
ALTER TABLE plan_grace_emails DROP COLUMN IF EXISTS sent_to;
