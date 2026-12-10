-- CRM-43 review: the staff's caps and the calling rules count an agency's calls of the last 24 hours, by number and in all, on every
-- "may I call" from the dialer, and the traceback looks a number up in every agency's calls. None of them had an index to read from.
CREATE INDEX IF NOT EXISTS call_events_number ON call_events (org_id, crm.phone_key(phone), occurred_at);
CREATE INDEX IF NOT EXISTS call_events_org_time ON call_events (org_id, occurred_at);
