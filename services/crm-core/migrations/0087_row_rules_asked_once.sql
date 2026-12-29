-- The same rule, asked once for each request instead of once for each row: a workspace sees only its own leads and properties.
-- Reading which workspace is asking took most of the time of every search, count and report that goes through a big one's leads.
ALTER POLICY org_isolation ON leads USING (org_id = (SELECT cw_org()));
ALTER POLICY org_isolation ON properties USING (org_id = (SELECT cw_org()));

-- The trigram indexes of 0020 never served a search: a row rule comes before any test that could show a hidden row, so an index cannot
-- find text for a role the rules apply to. They only made every import and change slower. leads_search and properties_search (lateIndexes
-- in db.go) serve it now.
DROP INDEX IF EXISTS leads_name_trgm;
DROP INDEX IF EXISTS leads_email_trgm;
DROP INDEX IF EXISTS leads_phone_digits_trgm;
DROP INDEX IF EXISTS properties_address_trgm;
