-- How many phone numbers a plan comes with (D436, D440): the owner picks that many without paying. Team is sold per person, so its number
-- is for the fewest people and grows with them (2 each). Pro has none yet: staff decide for each agency. The same numbers are in
-- services/auth/membership_local.go and apps/website/src/staff-numbers.ts: change them together.
ALTER TABLE billing.plan_limits DROP CONSTRAINT IF EXISTS plan_limits_key_check;
ALTER TABLE billing.plan_limits ADD CONSTRAINT plan_limits_key_check
  CHECK (key IN ('clients', 'active_leads', 'imports_monthly', 'skiptrace_credits', 'file_storage_mb', 'phone_numbers'));
ALTER TABLE billing.org_limit_overrides DROP CONSTRAINT IF EXISTS org_limit_overrides_key_check;
ALTER TABLE billing.org_limit_overrides ADD CONSTRAINT org_limit_overrides_key_check
  CHECK (key IN ('seats', 'clients', 'active_leads', 'imports_monthly', 'monthly_minutes', 'skiptrace_credits', 'file_storage_mb', 'phone_numbers'));
INSERT INTO billing.plan_limits (plan_key, key, value) VALUES
  ('trial', 'phone_numbers', 1), ('solo', 'phone_numbers', 5), ('duo', 'phone_numbers', 10), ('team', 'phone_numbers', 6), ('pro', 'phone_numbers', 0), ('custom', 'phone_numbers', 0)
ON CONFLICT DO NOTHING;
