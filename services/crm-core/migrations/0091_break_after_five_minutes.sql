-- D451: someone Taking calls with no activity in the CRM goes on Break after 5 minutes, not 15, counted from their last activity. An
-- agency still on the old standard gets the new one; a number of minutes an agency chose stays.
ALTER TABLE orgs ALTER COLUMN idle_break_minutes SET DEFAULT 5;
UPDATE orgs SET idle_break_minutes = 5 WHERE idle_break_minutes = 15;
