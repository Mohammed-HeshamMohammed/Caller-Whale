-- What an invitation link's preview card says (WhatsApp, Telegram, Slack…) and its page shows: the invited person's name, as its
-- sender wrote it ("Rana": "Rana, you're invited to Caller Whale"), and a short message under it. Both optional ('' for none).
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS card_name TEXT NOT NULL DEFAULT '';
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS card_message TEXT NOT NULL DEFAULT '';
