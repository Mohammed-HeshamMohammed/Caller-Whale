-- Stripe's test mode and its live mode share nothing: a customer or a price made in one does not exist in the other. Each row says which
-- one it is from, and billing uses only those of the mode its key is for, so moving to the live key starts clean and loses nothing.

-- Everything here before this was made with a test key: no live key was ever set. From now on every row says so itself.
ALTER TABLE billing.customers ADD COLUMN test boolean NOT NULL DEFAULT true;
ALTER TABLE billing.customers ALTER COLUMN test SET DEFAULT false;
ALTER TABLE billing.customers DROP CONSTRAINT customers_provider_org_id_key;
ALTER TABLE billing.customers ADD CONSTRAINT customers_provider_org_id_test_key UNIQUE (provider, org_id, test);

ALTER TABLE billing.stripe_prices ADD COLUMN test boolean NOT NULL DEFAULT true;
ALTER TABLE billing.stripe_prices ALTER COLUMN test SET DEFAULT false;
DROP INDEX billing.stripe_prices_on_sale;
CREATE UNIQUE INDEX stripe_prices_on_sale ON billing.stripe_prices (plan_key, test) WHERE on_sale;
