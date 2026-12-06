-- Counting what a closed agency holds before it is deleted (D82, D206; CRM-05, dry run). One read-only rule per table that carries
-- org_id: with cw.inventory on and cw.org_id set, every row of that agency can be counted, whoever is in its conversations. Only the
-- private /internal/v1/agency-data route turns cw.inventory on, and it only counts.
DO $$
DECLARE t record;
BEGIN
  FOR t IN SELECT c.relname AS r FROM pg_class c
    JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
    WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition AND c.relrowsecurity
  LOOP
    EXECUTE format('CREATE POLICY counted_for_deletion ON %I FOR SELECT USING (current_setting(''cw.inventory'', true) = ''on'' AND org_id::text = current_setting(''cw.org_id'', true))', t.r);
  END LOOP;
END $$;
