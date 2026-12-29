-- D444: the CRM's Inbox lists text conversations. What each person has read and put away, per conversation, so it is the same on every
-- device they use. An alert about a conversation is seen once they open it.
CREATE TABLE sms_marks (
  org_id uuid NOT NULL,
  user_id uuid NOT NULL,
  lead_id uuid NOT NULL,
  read_at timestamptz,
  archived_at timestamptz,
  PRIMARY KEY (org_id, user_id, lead_id)
);
CREATE INDEX sms_marks_lead ON sms_marks (org_id, lead_id);
-- The pages ask every few seconds for what changed since they last asked.
CREATE INDEX sms_changed ON sms_messages (org_id, updated_at);
