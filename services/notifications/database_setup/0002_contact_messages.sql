-- What people wrote in the website's contact form, for the staff's sales inbox (read by the sign-in service with its own token). Kept
-- 180 days, then deleted.
CREATE TABLE contact_messages (
  id      bigserial PRIMARY KEY,
  name    text NOT NULL DEFAULT '',
  email   text NOT NULL,
  message text NOT NULL,
  at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX contact_messages_at ON contact_messages (at);
