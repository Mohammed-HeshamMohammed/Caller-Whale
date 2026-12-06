-- CRM-06 part C (D245, D255): a lead's partner thread. A partner is someone outside the agency (the client / partner role) who is not
-- one of a client's people: a lender, a title company or another agent the agency shares specific leads with (lead_shares). Notes
-- shared with partners ('partner') and notes shared with the client ('shared') are two threads: partners read only the first, the
-- client's people only the second, and what an outsider writes goes to their own thread. The agency reads both.
ALTER TABLE notes DROP CONSTRAINT notes_visibility_check;
ALTER TABLE notes ADD CONSTRAINT notes_visibility_check CHECK (visibility IN ('internal', 'shared', 'partner'));

CREATE FUNCTION cw_partner() RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT cw_external() AND NOT EXISTS (SELECT 1 FROM client_members cm
    WHERE cm.org_id = cw_org() AND cm.user_id = nullif(current_setting('cw.user_id', true), '')::uuid)
$$;

-- The thread an outsider writes to and reads: 'partner' for a partner, 'shared' for a client's person.
CREATE FUNCTION cw_outside_thread() RETURNS text LANGUAGE sql STABLE AS $$
  SELECT CASE WHEN cw_partner() THEN 'partner' ELSE 'shared' END
$$;

CREATE FUNCTION cw_note_seen(p_visibility text) RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT NOT cw_external() OR p_visibility = cw_outside_thread()
$$;
