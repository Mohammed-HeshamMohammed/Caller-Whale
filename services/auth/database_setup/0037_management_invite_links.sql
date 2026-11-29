-- One link invites someone into the management: a platform invitation can also place them in the inviter's own agency
-- and give them an agency of their own. What they get is kept on the invitation and applied together when they accept it.
-- join_org_id is the inviter's agency ('' for none), with the roles and teams there; give_agency is the plan of their own agency
-- (plan, payment, days, months, role), or NULL for none. role can now be '' on a platform invitation: no staff role, only the agency parts.
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS join_org_id TEXT NOT NULL DEFAULT '';
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS join_org_name TEXT NOT NULL DEFAULT '';
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS join_roles TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS join_team_ids TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS give_agency JSONB;
