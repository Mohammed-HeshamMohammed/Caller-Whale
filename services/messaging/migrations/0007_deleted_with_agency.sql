-- Deleting a closed agency's chats after its 30 days to reopen (D82, D206; CRM-05). Beside each counting rule (0005), one rule that lets
-- the agency's rows be deleted: with cw.deleting on and cw.org_id set. Only the private POST /internal/v1/agency-data/{org}/delete route
-- turns it on, when the sign-in service asks. A table with org_id that has no counting rule yet (added after 0005) gets one here too.
DO $$
DECLARE t record;
BEGIN
  FOR t IN SELECT c.oid AS id, c.relname AS r FROM pg_class c
    JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
    WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition AND c.relrowsecurity
  LOOP
    IF NOT EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = t.id AND p.polname = 'counted_for_deletion') THEN
      EXECUTE format('CREATE POLICY counted_for_deletion ON %I FOR SELECT USING (current_setting(''cw.inventory'', true) = ''on'' AND org_id::text = current_setting(''cw.org_id'', true))', t.r);
    END IF;
    EXECUTE format('CREATE POLICY deleted_with_agency ON %I FOR DELETE USING (current_setting(''cw.deleting'', true) = ''on'' AND org_id::text = current_setting(''cw.org_id'', true))', t.r);
  END LOOP;
END $$;
