-- Deleting a closed agency's data after its 30 days to reopen (D82, D206; CRM-05). Beside each counting rule (0056), one rule that lets
-- the agency's rows be deleted: with cw.deleting on and cw.org_id set, every row of that agency, whatever the teams and roles rules say.
-- Only the private POST /internal/v1/agency-data/{org}/delete route turns cw.deleting on, and only when the sign-in service asks: the
-- owner's switch is on, the agency is closed and past its day, and it is not under a legal hold. A table added later needs this rule too
-- (TestEveryAgencyTableCanBeDeletedWithTheAgency).
DO $$
DECLARE t record;
BEGIN
  FOR t IN SELECT n.nspname AS s, c.relname AS r FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
    JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
    WHERE n.nspname IN ('crm', 'importing') AND c.relkind IN ('r', 'p') AND NOT c.relispartition AND c.relrowsecurity
  LOOP
    EXECUTE format('CREATE POLICY deleted_with_agency ON %I.%I FOR DELETE USING (current_setting(''cw.deleting'', true) = ''on'' AND org_id::text = current_setting(''cw.org_id'', true))', t.s, t.r);
  END LOOP;
END $$;
