-- CRM-39 (D84): notifications that reach a person outside the list, and live updates of the list.
--   * Each person chooses, per channel and per category (work, personal, account), whether a notice reaches them by browser push,
--     by email at once, in the daily email digest, or by text. A category switched off in the app reaches nobody anywhere.
--   * A new notice (not one counted up into an earlier line) is queued once for each channel that is on (deliveries); the sender in
--     this container sends it, retries what failed for a while, and skips a notice already read.
--   * Every new or counted-up notice also writes a prompt to the outbox, which the live server (Centrifugo) reads and sends to the
--     person's own channel, so an open app shows it at once.

-- What each person chose; a channel and category with no row has its default (channel_default).
CREATE TABLE channel_settings (
  user_id    text NOT NULL,
  channel    text NOT NULL CHECK (channel IN ('push', 'email', 'digest', 'sms')),
  category   text NOT NULL CHECK (category IN ('work', 'personal', 'account')),
  is_on      boolean NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, channel, category)
);

-- Push to every browser a person allowed; email at once only for their account; the digest for the rest; texts only when they
-- choose them (after confirming a number).
CREATE FUNCTION channel_default(p_channel text, p_category text) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE p_channel
    WHEN 'push' THEN true
    WHEN 'email' THEN p_category = 'account'
    WHEN 'digest' THEN p_category <> 'account'
    ELSE false
  END
$$;

-- The browsers (and installed apps) a person allowed to show notifications: the push service's address and the browser's keys.
CREATE TABLE push_subscriptions (
  id           bigserial PRIMARY KEY,
  user_id      text NOT NULL,
  endpoint     text NOT NULL UNIQUE,
  p256dh       text NOT NULL,
  auth         text NOT NULL,
  label        text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_sent_at timestamptz,
  failures     int NOT NULL DEFAULT 0
);
CREATE INDEX push_subscriptions_user ON push_subscriptions (user_id, created_at);

-- The number a person gets texts on, once they confirm it with a code sent to it. The code itself is never kept, only its hash.
CREATE TABLE sms_phones (
  user_id         text PRIMARY KEY,
  phone           text NOT NULL,
  confirmed_at    timestamptz,
  code_hash       text NOT NULL DEFAULT '',
  code_expires_at timestamptz,
  tries           int NOT NULL DEFAULT 0,
  codes_sent      int NOT NULL DEFAULT 0,
  codes_since     timestamptz NOT NULL DEFAULT now()
);

-- One notice to send by one channel. Deleted once sent, refused for good, read, or too old to matter.
CREATE TABLE deliveries (
  id           bigserial PRIMARY KEY,
  notice_id    bigint NOT NULL REFERENCES notices(id) ON DELETE CASCADE,
  user_id      text NOT NULL,
  channel      text NOT NULL CHECK (channel IN ('push', 'email', 'sms')),
  attempts     int NOT NULL DEFAULT 0,
  next_at      timestamptz NOT NULL DEFAULT now(),
  leased_until timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deliveries_due ON deliveries (next_at);

-- When each person's last daily digest went.
CREATE TABLE digests (
  user_id text PRIMARY KEY,
  sent_at timestamptz NOT NULL
);

-- The live server's outbox, read like the messaging service's: 4 partitions by person, oldest first, deleted once delivered.
CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  method     text NOT NULL,
  payload    jsonb NOT NULL,
  partition  int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_by_partition ON outbox (partition, id);
CREATE INDEX outbox_age ON outbox (created_at);
CREATE FUNCTION outbox_queued() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.payload := NEW.payload || jsonb_build_object('idempotency_key', 'notice-outbox-' || NEW.id);
  PERFORM pg_notify('notifications_outbox', NEW.partition::text);
  RETURN NEW;
END $$;
CREATE TRIGGER outbox_queued BEFORE INSERT ON outbox FOR EACH ROW EXECUTE FUNCTION outbox_queued();
