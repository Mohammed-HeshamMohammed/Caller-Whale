-- D448: a client's people see who they talk with. The CRM's directory shows them nobody, so this service keeps the name in the
-- sign-in token of whoever uses an agency that has a client signed in, and shows it in that client's conversation only.
CREATE TABLE names (
  org_id uuid NOT NULL,
  user_id uuid NOT NULL,
  name text NOT NULL,
  PRIMARY KEY (org_id, user_id)
);
ALTER TABLE names ENABLE ROW LEVEL SECURITY;
ALTER TABLE names FORCE ROW LEVEL SECURITY;
-- Everyone writes their own name; it is read by whoever is in a conversation that person is or was in.
CREATE POLICY own_name ON names USING (org_id = cw_org() AND user_id = cw_user()) WITH CHECK (org_id = cw_org() AND user_id = cw_user());
CREATE POLICY seen_in_conversation ON names FOR SELECT USING (org_id = cw_org()
  AND EXISTS (SELECT 1 FROM members m WHERE m.org_id = names.org_id AND m.user_id = names.user_id AND cw_member(m.conversation_id)));
-- The agency's own requests take away the names of people who left it (teams.go). A client's never do.
CREATE POLICY seen_by_agency ON names FOR SELECT USING (org_id = cw_org() AND current_setting('cw.external', true) IS DISTINCT FROM 'on');
CREATE POLICY gone_with_member ON names FOR DELETE USING (org_id = cw_org() AND current_setting('cw.external', true) IS DISTINCT FROM 'on');
-- As every table with org_id has since 0005 and 0007.
CREATE POLICY counted_for_deletion ON names FOR SELECT USING (current_setting('cw.inventory', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
CREATE POLICY deleted_with_agency ON names FOR DELETE USING (current_setting('cw.deleting', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));

-- As 0006, with the names for a client's conversation, also of those who were in it and wrote there. Who happened to open it stays the
-- agency's: that may be someone the client has nothing to do with.
CREATE OR REPLACE FUNCTION conversation_json(c conversations) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', c.id, 'kind', c.kind, 'title', c.title, 'team_id', c.team_id, 'client_id', c.client_id,
    'created_by', CASE WHEN c.kind <> 'client' THEN c.created_by END, 'created_at', c.created_at,
    'last_seq', c.last_seq, 'last_message_at', c.last_message_at,
    'last_read_seq', me.last_read_seq, 'unread', greatest(c.last_seq - me.last_read_seq, 0), 'muted', me.muted, 'archived', me.archived,
    'members', (SELECT jsonb_agg(jsonb_build_object('user_id', m.user_id, 'role', m.role, 'last_read_seq', m.last_read_seq) ORDER BY m.joined_at, m.user_id)
      FROM members m WHERE m.conversation_id = c.id AND m.left_at IS NULL),
    'last_message', (SELECT message_json(x) FROM messages x WHERE x.conversation_id = c.id AND x.seq = c.last_seq))
    || CASE WHEN c.kind = 'client' THEN jsonb_build_object('names', coalesce((SELECT jsonb_object_agg(n.user_id, n.name) FROM members m
      JOIN names n ON n.org_id = m.org_id AND n.user_id = m.user_id WHERE m.conversation_id = c.id), '{}'::jsonb)) ELSE '{}'::jsonb END
  FROM members me WHERE me.conversation_id = c.id AND me.user_id = cw_user() AND me.left_at IS NULL
$$;
