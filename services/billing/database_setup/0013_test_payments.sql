-- D435: a payment made in the provider's test mode moved no money. Stripe says so on every event ("livemode": false). It is kept and
-- opens the plan like any other, but it is not income.
ALTER TABLE billing.payments ADD COLUMN test boolean NOT NULL DEFAULT false;
ALTER TABLE billing.subscriptions ADD COLUMN test boolean NOT NULL DEFAULT false;

-- Those already here, by the events they came from. A failed try and a refund carry the invoice's or charge's id with more after it.
UPDATE billing.payments p SET test = true FROM billing.webhook_events e
WHERE p.provider = 'stripe' AND e.provider = 'stripe' AND e.payload ->> 'livemode' = 'false'
  AND e.payload -> 'data' -> 'object' ->> 'id' = split_part(p.provider_payment_id, ':', 1);
UPDATE billing.subscriptions s SET test = true FROM billing.webhook_events e
WHERE s.provider = 'stripe' AND e.provider = 'stripe' AND e.payload ->> 'livemode' = 'false'
  AND e.payload -> 'data' -> 'object' ->> 'id' = s.provider_subscription_id;
