-- Registering for texts as an individual (no EIN), confirmed with a code texted to their mobile, and moving to a company later.

-- The kind of business the brand was registered as; the owner's details may since say another.
ALTER TABLE carrier_registrations ADD COLUMN brand_entity text NOT NULL DEFAULT '';
UPDATE carrier_registrations SET brand_entity = coalesce(business->>'entity_type', '') WHERE brand_id IS NOT NULL;

-- The code the carriers text to an individual's mobile. The code itself is never kept.
ALTER TABLE carrier_registrations
  ADD COLUMN code_sent_at timestamptz,
  ADD COLUMN code_first_at timestamptz,                 -- the first code of the day's few
  ADD COLUMN code_sends int NOT NULL DEFAULT 0,
  ADD COLUMN code_tries int NOT NULL DEFAULT 0,         -- wrong codes since the last one was sent
  ADD COLUMN code_failure text NOT NULL DEFAULT '',     -- why the last code could not be sent
  ADD COLUMN code_right_at timestamptz;

-- The individual registration that keeps texts going while a company's is with the carriers; empty once the numbers have moved.
ALTER TABLE carrier_registrations ADD COLUMN old_brand_id text, ADD COLUMN old_campaign_id text;

-- The company brand an agency had before it registered as an individual: the carriers take one brand per EIN, so it is taken up again.
ALTER TABLE carrier_registrations ADD COLUMN company_brand_id text;

-- When a brand or campaign was asked for and no answer came back: it may exist, so it is looked for before another is paid for.
ALTER TABLE carrier_registrations ADD COLUMN brand_asked_at timestamptz, ADD COLUMN campaign_asked_at timestamptz;

-- The campaign each number is on: an individual's takes one number, and a move to a company takes them all to another.
ALTER TABLE numbers ADD COLUMN campaign_id text NOT NULL DEFAULT '',
  ADD COLUMN campaign_refused_at timestamptz;           -- when the carriers last refused to put it on the campaign; tried again hours later
UPDATE numbers n SET campaign_id = r.campaign_id FROM carrier_registrations r
  WHERE r.org_id = n.org_id AND r.campaign_id IS NOT NULL AND n.campaign_status IN ('ADDED', 'ASSIGNED');
