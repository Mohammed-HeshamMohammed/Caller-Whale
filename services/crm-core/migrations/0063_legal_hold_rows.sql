-- CRM-43 review: the legal hold checks each row's own agency, not the agency the connection says it is working for, so a deletion that
-- runs without one (a cross-agency job, a cascade from the agency itself) is refused too. Notes and files, which can be removed one
-- by one, are held as well as the leads.
CREATE OR REPLACE FUNCTION held_row() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM crm.agency_limits WHERE org_id = OLD.org_id AND legal_hold) THEN
    RAISE EXCEPTION 'This agency''s records are under a legal hold: nothing is deleted until Caller Whale lifts it.' USING ERRCODE = 'CWH01';
  END IF;
  RETURN OLD;
END $$;
DROP TRIGGER IF EXISTS leads_legal_hold ON leads;
DROP FUNCTION IF EXISTS leads_legal_hold();
CREATE TRIGGER leads_legal_hold BEFORE DELETE ON leads FOR EACH ROW EXECUTE FUNCTION held_row();
CREATE TRIGGER notes_legal_hold BEFORE DELETE ON notes FOR EACH ROW EXECUTE FUNCTION held_row();
CREATE TRIGGER lead_files_legal_hold BEFORE DELETE ON lead_files FOR EACH ROW EXECUTE FUNCTION held_row();
