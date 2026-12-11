-- Local presence (2026-12-11): a lead is called and texted from the agency's number nearest them, so more people answer.
--   - After the number asked for, the one the lead already knows (D117) and the lead's team's (D116), the agency's number with the
--     lead's own area code comes first, then one in the lead's time zone, then the agency's default as before.
--   - On by default; the owner or an admin can switch it off (then the default number comes next, as before).
ALTER TABLE sms_settings ADD COLUMN local_presence boolean NOT NULL DEFAULT true;
