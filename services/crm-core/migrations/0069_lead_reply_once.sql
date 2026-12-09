-- CRM-26 review: a lead's reply is filed once. SNS delivers at least once, and now delivers again when filing failed, so each
-- received email keeps SES's message id and a second delivery of it changes nothing.
CREATE UNIQUE INDEX lead_emails_received_once ON lead_emails (org_id, provider_id) WHERE direction = 'incoming' AND provider_id <> '';

-- An email to a lead is saved as 'sending' before the provider sends it, so its unsubscribe and reply links work from the moment it
-- arrives; it becomes 'sent' (or 'failed') once the provider answers.
ALTER TABLE lead_emails DROP CONSTRAINT lead_emails_status_check;
ALTER TABLE lead_emails ADD CONSTRAINT lead_emails_status_check CHECK (status IN ('sending', 'sent', 'failed', 'received', 'bounced', 'complained'));
