-- Stripe beside Paddle: who each workspace is at the provider, and the provider prices each plan is sold as.

-- A workspace's customer at the provider. Stripe's events name the customer, never the workspace, so this is how an event finds the
-- workspace it is about. Written before the first checkout or invoice.
CREATE TABLE billing.customers (
  provider text NOT NULL,
  customer_id text NOT NULL,
  org_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (provider, customer_id),
  UNIQUE (provider, org_id)
);

-- Every Stripe price a plan was ever sold as. A price at Stripe cannot be changed, so a new amount is a new price; the old one stays
-- here, because the agencies who bought at it keep paying it and their events must still name a plan. One per plan is on sale.
CREATE TABLE billing.stripe_prices (
  price_id text PRIMARY KEY,
  plan_key text NOT NULL REFERENCES billing.plans (key),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
  on_sale boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX stripe_prices_on_sale ON billing.stripe_prices (plan_key) WHERE on_sale;
