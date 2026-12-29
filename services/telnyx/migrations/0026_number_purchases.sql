-- D440: an agency's owner picks its own numbers. What each agency was offered: it can only take a number that was for sale to it in the
-- last hour, at the normal price, whatever it sends.
CREATE TABLE numbers_offered (
  org_id uuid NOT NULL,
  phone_number text NOT NULL,
  cost numeric(8, 2) NOT NULL,  -- once and the first month, in the carrier's price
  offered_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, phone_number)
);
CREATE INDEX numbers_offered_at ON numbers_offered (offered_at);

-- Every purchase, by an agency or by staff for one. reserved: held at Telnyx for 30 minutes, nothing bought. buying: Telnyx is asked, and
-- asked about, until it says what it sold. done: some or all are the agency's. failed: nothing was sold. released: let go, or time ran out.
CREATE TABLE number_purchases (
  id uuid PRIMARY KEY,  -- also Telnyx's customer_reference
  org_id uuid NOT NULL,
  by_agency boolean NOT NULL,
  phones text[] NOT NULL CHECK (cardinality(phones) > 0),
  ask jsonb NOT NULL,                     -- who the numbers are for once bought
  state text NOT NULL CHECK (state IN ('reserved', 'buying', 'done', 'failed', 'released')),
  expires_at timestamptz,                 -- a reservation's
  ordered_at timestamptz,                 -- when Telnyx was last asked to sell; set before asking
  telnyx_order text NOT NULL DEFAULT '',
  missed text[] NOT NULL DEFAULT '{}',    -- those Telnyx did not sell
  note text NOT NULL DEFAULT '',          -- why, for staff and the log
  created_at timestamptz NOT NULL DEFAULT now(),
  buying_at timestamptz
);
-- One open purchase of its own per agency: two clicks or two tabs never make two.
CREATE UNIQUE INDEX number_purchases_open ON number_purchases (org_id) WHERE by_agency AND state IN ('reserved', 'buying');
CREATE INDEX number_purchases_org ON number_purchases (org_id, created_at DESC);
CREATE INDEX number_purchases_buying ON number_purchases (buying_at) WHERE state = 'buying';
