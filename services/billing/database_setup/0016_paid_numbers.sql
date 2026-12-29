-- D441: phone numbers past those a plan comes with, paid by the month. Which provider takes the money is not decided, so nothing here names
-- one: `provider` is whatever the gateway in numbers.py calls itself.

-- What one extra number costs a month. One row: change it here and new orders cost that; what an agency pays already is with its provider.
CREATE TABLE billing.number_price (
  one boolean PRIMARY KEY DEFAULT true CHECK (one),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$')
);
INSERT INTO billing.number_price (amount_minor, currency) VALUES (300, 'USD');

-- How many extra numbers an agency pays for each month (its places). Apart from its plan, which has one subscription of its own.
CREATE TABLE billing.number_places (
  org_id uuid PRIMARY KEY,
  places integer NOT NULL CHECK (places >= 0),
  status text NOT NULL CHECK (status IN ('active', 'past_due', 'ended')),
  provider text NOT NULL,
  subscription_id text NOT NULL,          -- the provider's name for the monthly payment
  period_start timestamptz NOT NULL,
  period_end timestamptz NOT NULL,
  disputed_at timestamptz,                -- a bank took a payment back or questions it: staff look before the agency takes more
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider, subscription_id)
);

-- Each time an agency pays for more. awaiting_payment: a page is open, nothing is taken. paid: the numbers are being bought. choosing: some
-- could not be bought, the owner picks others or gets the money back. refunding: on its way back. closed: never paid.
CREATE TABLE billing.number_orders (
  id uuid PRIMARY KEY,                    -- the phone service's order, which holds the numbers
  org_id uuid NOT NULL,
  payer_id uuid NOT NULL,
  quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),  -- how many are paid for
  target integer NOT NULL CHECK (target > 0),  -- how many numbers the agency has once all of the order arrived
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
  state text NOT NULL DEFAULT 'awaiting_payment' CHECK (state IN ('awaiting_payment', 'paid', 'choosing', 'done', 'refunding', 'refunded', 'closed')),
  provider text NOT NULL,
  pay_ref text NOT NULL DEFAULT '',       -- the provider's name for the open page
  pay_url text NOT NULL DEFAULT '',
  expires_at timestamptz NOT NULL,
  payment_id text NOT NULL DEFAULT '',
  subscription_id text NOT NULL DEFAULT '',
  paid_minor bigint NOT NULL DEFAULT 0,   -- with tax, so it can be more than the amount
  late boolean NOT NULL DEFAULT false,    -- paid after it was closed: all of it goes back
  test boolean NOT NULL DEFAULT false,
  unused integer NOT NULL DEFAULT 0,      -- paid for and not delivered
  refund_minor bigint NOT NULL DEFAULT 0,
  choose_until timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX number_orders_one_page ON billing.number_orders (org_id) WHERE state = 'awaiting_payment';
CREATE INDEX number_orders_org ON billing.number_orders (org_id, created_at DESC);
CREATE INDEX number_orders_open ON billing.number_orders (org_id) WHERE state IN ('awaiting_payment', 'paid', 'choosing', 'refunding');

-- A payment for numbers is income, but never an agency's first payment for its plan, which commissions follow.
ALTER TABLE billing.payments ADD COLUMN for_numbers boolean NOT NULL DEFAULT false;
