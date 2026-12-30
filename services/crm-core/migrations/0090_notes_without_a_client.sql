-- An agency can share a lead without setting up a client first: with nobody linked to a client, whoever is shared a lead is "the client",
-- reads the notes shared with the client and writes there. The partners' thread (0057, D255) is told apart once somebody is linked to a
-- client; until then a note marked for partners is read by the same people. Linking the client later takes no note from them.
CREATE FUNCTION crm.cw_clients_linked() RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT EXISTS (SELECT 1 FROM crm.client_members cm WHERE cm.org_id = crm.cw_org())
$$;

CREATE OR REPLACE FUNCTION crm.cw_partner() RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT crm.cw_external() AND crm.cw_clients_linked() AND NOT EXISTS (SELECT 1 FROM crm.client_members cm
    WHERE cm.org_id = crm.cw_org() AND cm.user_id = nullif(current_setting('cw.user_id', true), '')::uuid)
$$;

CREATE OR REPLACE FUNCTION crm.cw_note_seen(p_visibility text) RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT NOT crm.cw_external() OR p_visibility = crm.cw_outside_thread() OR (p_visibility = 'partner' AND NOT crm.cw_clients_linked())
$$;
