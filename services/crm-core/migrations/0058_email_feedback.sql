-- CRM-10 (steps 29 and 39, D269): the agency's own wait time for unanswered emails, and bounces and complaints from Amazon SES.
--   * A permanent bounce or a complaint marks the email, and the address gets no more email from the agency (a complaint counts as
--     unsubscribing, D317).
--   * Each agency's bounce and complaint rates over 30 days (from the last time staff cleared it) move it through steps: warned, then
--     limited (a daily cap on emails), then suspended (no email) until staff review. Each step is recorded, the owner is told, and
--     the owner can appeal (D269).

ALTER TABLE orgs ADD COLUMN email_wait_minutes int NOT NULL DEFAULT 15 CHECK (email_wait_minutes BETWEEN 5 AND 1440);

ALTER TABLE lead_emails DROP CONSTRAINT lead_emails_status_check;
ALTER TABLE lead_emails ADD CONSTRAINT lead_emails_status_check CHECK (status IN ('sent', 'failed', 'received', 'bounced', 'complained'));
ALTER TABLE email_unsubscribes ADD COLUMN reason text NOT NULL DEFAULT 'unsubscribed' CHECK (reason IN ('unsubscribed', 'bounced', 'complained'));

-- Which agency sent the email SES reports on, by SES's message id: SES's reports carry no token of ours. No lead data here.
CREATE TABLE email_sent (
  provider_id text PRIMARY KEY,
  org_id uuid NOT NULL,
  email_id uuid NOT NULL,
  at timestamptz NOT NULL DEFAULT now()
);

-- Each agency's email standing, read across agencies by staff (agency-level numbers only, like carrier_standing).
CREATE TABLE email_standing (
  org_id uuid PRIMARY KEY,
  step text NOT NULL DEFAULT 'ok' CHECK (step IN ('ok', 'warned', 'limited', 'suspended')),
  step_since timestamptz,
  reason text NOT NULL DEFAULT '',
  sent int NOT NULL DEFAULT 0,
  bounces int NOT NULL DEFAULT 0,
  complaints int NOT NULL DEFAULT 0,
  appeal text NOT NULL DEFAULT '' CHECK (length(appeal) <= 2000),
  appeal_at timestamptz,
  cleared_at timestamptz,
  cleared_by uuid,
  clear_note text NOT NULL DEFAULT '' CHECK (length(clear_note) <= 1000),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- Every step taken, raised by the rates, appealed by the owner or cleared by staff.
CREATE TABLE email_standing_steps (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL,
  step text NOT NULL,
  kind text NOT NULL CHECK (kind IN ('raised', 'appealed', 'cleared')),
  note text NOT NULL DEFAULT '',
  by_user uuid,
  at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX email_standing_steps_org ON email_standing_steps (org_id, at);
