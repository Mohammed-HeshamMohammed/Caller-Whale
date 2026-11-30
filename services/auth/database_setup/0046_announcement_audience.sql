-- Who the banner is for: everyone (visitors too), agencies on a trial, agencies on one plan, or a list of agencies.
ALTER TABLE site_announcement ADD COLUMN IF NOT EXISTS audience TEXT NOT NULL DEFAULT 'everyone';
ALTER TABLE site_announcement ADD COLUMN IF NOT EXISTS audience_plan TEXT NOT NULL DEFAULT '';
ALTER TABLE site_announcement ADD COLUMN IF NOT EXISTS audience_orgs TEXT[] NOT NULL DEFAULT '{}';
