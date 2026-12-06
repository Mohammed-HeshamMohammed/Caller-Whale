-- CRM-06 part B (D137): each client has one conversation with the agency. It holds the owner and admins and the client's own people
-- (client-role members linked to that client in authz), and the managers and agents the owner or an admin adds (teams.go).
ALTER TABLE conversations DROP CONSTRAINT conversations_kind_check;
ALTER TABLE conversations ADD CONSTRAINT conversations_kind_check CHECK (kind IN ('direct', 'group', 'lead', 'team', 'announcements', 'client'));
ALTER TABLE conversations ADD COLUMN client_id uuid;   -- kind 'client': the CRM client it is with
ALTER TABLE conversations ADD CONSTRAINT one_chat_per_client UNIQUE (org_id, client_id);

-- That a client's conversation exists is visible to the agency's own people, so whoever is asking keeps it in step with the roster.
-- A client's people never see another client's (cw.external is on for them), only their own, as members.
DROP POLICY members_only ON conversations;
CREATE POLICY members_only ON conversations
  USING (org_id = cw_org() AND (created_by = cw_user() OR cw_member(id) OR kind IN ('team', 'announcements')
    OR (kind = 'client' AND current_setting('cw.external', true) IS DISTINCT FROM 'on')
    OR (kind = 'direct' AND cw_user()::text = ANY (string_to_array(direct_key, '|')))))
  WITH CHECK (org_id = cw_org());

CREATE OR REPLACE FUNCTION conversation_json(c conversations) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', c.id, 'kind', c.kind, 'title', c.title, 'team_id', c.team_id, 'client_id', c.client_id, 'created_by', c.created_by, 'created_at', c.created_at,
    'last_seq', c.last_seq, 'last_message_at', c.last_message_at,
    'last_read_seq', me.last_read_seq, 'unread', greatest(c.last_seq - me.last_read_seq, 0), 'muted', me.muted, 'archived', me.archived,
    'members', (SELECT jsonb_agg(jsonb_build_object('user_id', m.user_id, 'role', m.role, 'last_read_seq', m.last_read_seq) ORDER BY m.joined_at, m.user_id)
      FROM members m WHERE m.conversation_id = c.id AND m.left_at IS NULL),
    'last_message', (SELECT message_json(x) FROM messages x WHERE x.conversation_id = c.id AND x.seq = c.last_seq))
  FROM members me WHERE me.conversation_id = c.id AND me.user_id = cw_user() AND me.left_at IS NULL
$$;
