-- An open invitation link: a management invitation made without an email address. Whoever opens it first, signed in or signing
-- up inside it, claims it: its email becomes theirs and its key is used up, so it works once. Until then its email is ''.
-- claimed_at is when it was claimed (NULL: an email invitation, or an open link nobody has claimed yet).
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS open_link BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS claimed_at BIGINT;
-- One waiting invitation per address and place; open links nobody has claimed yet have no address, so any number may wait.
DROP INDEX IF EXISTS access_invitations_open;
CREATE UNIQUE INDEX IF NOT EXISTS access_invitations_open ON access_invitations(scope, org_id, email) WHERE accepted_at IS NULL AND revoked_at IS NULL AND email <> '';
