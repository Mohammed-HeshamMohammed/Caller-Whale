-- TEL-35 review: delivery reports that came before their text's carrier id was saved, found by that id (the send applies them,
-- and the scheduled-texts loop applies any it could not).
CREATE INDEX webhook_events_waiting_text ON webhook_events ((payload->'payload'->>'id')) WHERE message_id IS NULL AND event_type LIKE 'message.%';
