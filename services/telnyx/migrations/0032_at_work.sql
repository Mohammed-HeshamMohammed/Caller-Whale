-- D451: time is counted only while somebody works. The CRM says, while it is open, that it is (seen_at) and when the person last did
-- something in it (active_at). Someone Taking calls or in a Meeting whose app has gone goes Off, from when they stopped (status_work.go).
-- Both stay empty for an app from before this, which is left as it was.
ALTER TABLE agent_status ADD COLUMN seen_at timestamptz;
ALTER TABLE agent_status ADD COLUMN active_at timestamptz;
-- Each person's call in progress, asked for with every status: without this it reads all the agency's calls.
CREATE INDEX calls_open ON calls (org_id, user_id) WHERE ended_at IS NULL;
