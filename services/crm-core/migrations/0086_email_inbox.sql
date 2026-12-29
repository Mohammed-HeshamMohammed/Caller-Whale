-- D446: the CRM's Mail page lists emails with leads as conversations: one lead and one subject, however often it was answered.
CREATE FUNCTION crm.email_conversation(lead uuid, subject text) RETURNS uuid LANGUAGE sql IMMUTABLE AS $$
  SELECT md5(lead::text || ':' || regexp_replace(lower(btrim(subject)), '^((re|fw|fwd)[[:space:]]*:[[:space:]]*)+', ''))::uuid
$$;
CREATE INDEX lead_emails_latest ON lead_emails (org_id, created_at DESC);

-- What each person has read and put away, so it is the same on every device they use.
CREATE TABLE email_marks (
  org_id uuid NOT NULL,
  user_id uuid NOT NULL,
  lead_id uuid NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
  conversation uuid NOT NULL,
  read_at timestamptz,
  archived_at timestamptz,
  PRIMARY KEY (org_id, user_id, conversation)
);
CREATE INDEX email_marks_lead ON email_marks (lead_id);
ALTER TABLE email_marks ENABLE ROW LEVEL SECURITY;
ALTER TABLE email_marks FORCE ROW LEVEL SECURITY;
CREATE POLICY org_isolation ON email_marks USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
CREATE POLICY counted_for_deletion ON email_marks FOR SELECT
  USING (current_setting('cw.inventory', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
CREATE POLICY deleted_with_agency ON email_marks FOR DELETE
  USING (current_setting('cw.deleting', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
