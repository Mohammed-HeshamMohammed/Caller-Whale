-- When the provider's latest applied event about a workspace's subscription happened (CRM-32 review). Paddle does not deliver events in
-- order, and a retried one can arrive hours late: an event that happened before this one is kept but not applied, so a late "active"
-- cannot reopen a canceled subscription and a late "past_due" cannot lock a paying workspace. A membership staff give sets it too.
ALTER TABLE billing.subscriptions ADD COLUMN provider_event_at timestamptz;
