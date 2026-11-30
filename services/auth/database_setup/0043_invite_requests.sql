-- Invite requests (like Slack's): an agency owner can say that team leads' invitations wait for their approval. A waiting one is
-- not emailed and cannot be opened or accepted; approving sends it, with its full validity from then; denying ends it.
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS awaiting_approval BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE workspace_invitation_settings ADD COLUMN IF NOT EXISTS leads_need_approval BOOLEAN NOT NULL DEFAULT false;
