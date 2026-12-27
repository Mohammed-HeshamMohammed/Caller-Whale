-- The prices the pricing page shows (owner's decision 2026-12-27): Solo $199, Duo $299, Team $139 a person, from 3 people. The same
-- numbers are in services/auth/membership_local.go and apps/website/src/pricing/plans.ts: change them together.
UPDATE billing.plans SET price_minor = 19900 WHERE key = 'solo';
UPDATE billing.plans SET price_minor = 29900 WHERE key = 'duo';
UPDATE billing.plans SET price_minor = 41700 WHERE key = 'team';

-- A plan people may buy for themselves. Pro is "Coming soon" on the pricing page and its price is not settled: staff can give it, but
-- stripe-prices does not put it on sale.
ALTER TABLE billing.plans ADD COLUMN sold_online boolean NOT NULL DEFAULT true;
UPDATE billing.plans SET sold_online = false WHERE key = 'pro';
