-- A management invitation's link can carry a name its sender chose instead of the random one: callerwhale.com/dashboard?invitation=
-- rana-the-smartest. An open link's name ends in four random characters (rana-the-smartest.k7q2), since anyone holding it can use it.
-- The name is the link's key too (link_key_hash is its hash). One waiting invitation per name; a used, withdrawn or ended one frees it.
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS link_name TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS access_invitations_link_name ON access_invitations(link_name) WHERE link_name IS NOT NULL AND accepted_at IS NULL AND revoked_at IS NULL;
