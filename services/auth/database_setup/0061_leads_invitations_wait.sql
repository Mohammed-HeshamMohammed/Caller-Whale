-- Team leads may now invite into their own teams in every agency, and the owner approves each invitation before it is sent. That is on
-- until the owner turns it off. An agency saved before this has "off" only because off was the starting value: leads could not invite there.
ALTER TABLE workspace_invitation_settings ALTER COLUMN leads_need_approval SET DEFAULT true;
UPDATE workspace_invitation_settings SET leads_need_approval = true WHERE NOT leads_need_approval;
