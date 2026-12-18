-- Lead names start every word with a capital letter, like people's names (names.go): "john smith" becomes "John Smith". Leads are
-- written from many places (the CRM, imports, forms, skip tracing), so the database does it: on every insert, and whenever the name
-- changes. Only the first letter of each word changes ("McDonald" stays), and an email used as a name is left alone.
CREATE FUNCTION crm.name_case(name text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT CASE WHEN name IS NULL OR name LIKE '%@%' OR name !~ '(^| )[[:lower:]]' THEN name
    ELSE (SELECT string_agg(upper(left(w, 1)) || substr(w, 2), ' ' ORDER BY n) FROM regexp_split_to_table(name, ' ') WITH ORDINALITY AS t(w, n)) END
$$;

CREATE FUNCTION crm.lead_name_case() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.name := crm.name_case(NEW.name);
  RETURN NEW;
END $$;
CREATE TRIGGER leads_name_case BEFORE INSERT OR UPDATE OF name ON leads FOR EACH ROW EXECUTE FUNCTION crm.lead_name_case();

-- The leads saved before: fixed workspace by workspace (row security), each change logged so every device picks up the new name.
DO $$
DECLARE o uuid;
BEGIN
  FOR o IN SELECT id FROM orgs LOOP
    PERFORM set_config('cw.org_id', o::text, true);
    WITH changed AS (
      UPDATE leads SET name = crm.name_case(name), version = version + 1, updated_at = now()
      WHERE name ~ '(^| )[[:lower:]]' AND name NOT LIKE '%@%' RETURNING id)
    INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT o, 'lead', id, id, 'upsert' FROM changed;
  END LOOP;
  PERFORM set_config('cw.org_id', '', true);
END $$;
