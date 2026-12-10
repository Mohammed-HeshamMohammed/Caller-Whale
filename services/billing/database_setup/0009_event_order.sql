-- When the provider's latest applied event about a workspace's subscription happened (CRM-32 review). Paddle does not deliver events in
-- order, and a retried one can arrive hours late: an event that happened before this one is kept but not applied, so a late "active"
-- cannot reopen a canceled subscription and a late "past_due" cannot lock a paying workspace. A membership staff give sets it too.
ALTER TABLE billing.subscriptions ADD COLUMN provider_event_at timestamptz;

-- Subscriptions the provider already keeps start from the latest of its events applied to them, so a late event after this update is
-- put in order too.
UPDATE billing.subscriptions s SET provider_event_at = e.at
FROM (
  SELECT payload -> 'data' -> 'custom_data' ->> 'org_id' AS org, max((payload ->> 'occurred_at')::timestamptz) AS at
  FROM billing.webhook_events
  WHERE event_type LIKE 'subscription.%' AND processed_at IS NOT NULL
    AND payload ->> 'occurred_at' ~ '^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$'
    AND payload -> 'data' -> 'custom_data' ->> 'org_id' ~ '^[0-9a-fA-F-]{36}$'
  GROUP BY 1
) e
WHERE s.org_id::text = lower(e.org) AND s.provider = 'paddle';
