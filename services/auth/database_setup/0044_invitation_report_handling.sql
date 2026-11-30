-- Staff close a reported invitation in the Reviews inbox: what they did (looked and found nothing, warned the agency, blocked the
-- inviter from inviting) and a note.
ALTER TABLE invitation_reports ADD COLUMN IF NOT EXISTS handled_at BIGINT;
ALTER TABLE invitation_reports ADD COLUMN IF NOT EXISTS handled_by TEXT NOT NULL DEFAULT '';
ALTER TABLE invitation_reports ADD COLUMN IF NOT EXISTS handled_note TEXT NOT NULL DEFAULT '';
