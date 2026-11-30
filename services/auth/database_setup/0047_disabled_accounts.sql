-- Staff disable an account: who did it and why (disabled_at is there since the start).
ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled_by TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled_reason TEXT NOT NULL DEFAULT '';
