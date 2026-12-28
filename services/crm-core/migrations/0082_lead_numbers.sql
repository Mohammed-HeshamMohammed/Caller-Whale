-- Each lead's number as it is matched (crm.phone_key), kept beside the leads so a call to a typed number starts at once: finding the leads
-- with a number read every lead of the agency, 2.7 s at 428,000 leads. An index on crm.phone_key(phone) does not help: the function is not
-- "leakproof", so PostgreSQL does not use it under row security (as 0050 found for addresses). It is not a column of leads either: whole
-- lead rows go to the devices, where some people see only a number's last digits (D163). This table is sent nowhere.
-- A lead without a usable number has no row. The triggers keep it; nothing else writes here.
CREATE TABLE lead_numbers (
  lead_id uuid NOT NULL,
  org_id uuid NOT NULL,
  phone_key text NOT NULL
);

CREATE FUNCTION crm.keep_new_lead_numbers() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO crm.lead_numbers (lead_id, org_id, phone_key)
    SELECT id, org_id, crm.phone_key(phone) FROM added WHERE crm.phone_key(phone) IS NOT NULL;
  RETURN NULL;
END $$;
-- Once per statement: an import adds thousands of leads with each.
CREATE TRIGGER leads_number_added AFTER INSERT ON leads REFERENCING NEW TABLE AS added
  FOR EACH STATEMENT EXECUTE FUNCTION crm.keep_new_lead_numbers();

CREATE FUNCTION crm.keep_lead_number() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  DELETE FROM crm.lead_numbers WHERE lead_id = NEW.id;
  INSERT INTO crm.lead_numbers (lead_id, org_id, phone_key)
    SELECT NEW.id, NEW.org_id, crm.phone_key(NEW.phone) WHERE crm.phone_key(NEW.phone) IS NOT NULL;
  RETURN NULL;
END $$;
CREATE TRIGGER leads_number_changed AFTER UPDATE OF phone ON leads
  FOR EACH ROW WHEN (OLD.phone IS DISTINCT FROM NEW.phone) EXECUTE FUNCTION crm.keep_lead_number();

-- The leads there are now, every agency's (cw.matching reads across them, 0002), before the keys and row security.
SELECT set_config('cw.matching', 'on', true);
INSERT INTO lead_numbers (lead_id, org_id, phone_key)
  SELECT id, org_id, key FROM (SELECT id, org_id, crm.phone_key(phone) AS key FROM leads) l WHERE key IS NOT NULL;

ALTER TABLE lead_numbers ADD PRIMARY KEY (lead_id);
CREATE INDEX lead_numbers_key ON lead_numbers (org_id, phone_key);
ALTER TABLE lead_numbers ADD FOREIGN KEY (lead_id) REFERENCES leads(id) ON DELETE CASCADE;
SELECT set_config('cw.matching', '', true); -- only now: checking the key reads the leads too
ANALYZE lead_numbers;

ALTER TABLE lead_numbers ENABLE ROW LEVEL SECURITY;
ALTER TABLE lead_numbers FORCE ROW LEVEL SECURITY;
CREATE POLICY org_isolation ON lead_numbers USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
CREATE POLICY counted_for_deletion ON lead_numbers FOR SELECT
  USING (current_setting('cw.inventory', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
CREATE POLICY deleted_with_agency ON lead_numbers FOR DELETE
  USING (current_setting('cw.deleting', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
