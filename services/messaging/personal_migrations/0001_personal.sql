-- Personal chats (D6, D10): conversations that belong to the people in them, not to any agency. They live in a database of their own,
-- served by the messaging service, and share no table with agency chats. There is no agency id, no lead, no outside number and no
-- text-message transport anywhere here, so a lead thread cannot exist in this database. Plan:
-- docs/2-work/plans/in-depth/people-teams-chats-clients/03-chats.md.
--
-- Row security shows a conversation, its members and everything said in it only to the people in it now. Who is in a conversation
-- is kept twice: in members (with each person's own settings) and in conversations.member_ids, which the policies read, so a
-- policy never reads the table it guards. The service writes both in the same transaction.

CREATE FUNCTION cw_user() RETURNS uuid LANGUAGE sql STABLE AS $$ SELECT nullif(current_setting('cw.user_id', true), '')::uuid $$;

CREATE TABLE conversations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind text NOT NULL CHECK (kind IN ('direct', 'group')),
  title text NOT NULL DEFAULT '',
  direct_key text UNIQUE,                       -- the two people of a direct chat, smaller id first: one chat per pair
  member_ids uuid[] NOT NULL,                   -- the people in it now (members without left_at)
  former_ids uuid[] NOT NULL DEFAULT '{}',      -- the people who have left: the row stays theirs to save as they leave, nothing more
  created_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_seq bigint NOT NULL DEFAULT 0,
  last_message_at timestamptz
);
CREATE INDEX conversations_by_person ON conversations USING gin (member_ids);

CREATE TABLE members (
  conversation_id uuid NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  role text NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'member')),
  last_read_seq bigint NOT NULL DEFAULT 0,
  muted boolean NOT NULL DEFAULT false,
  archived boolean NOT NULL DEFAULT false,
  joined_at timestamptz NOT NULL DEFAULT now(),
  left_at timestamptz,
  PRIMARY KEY (conversation_id, user_id)
);

CREATE TABLE messages (
  id uuid PRIMARY KEY,                          -- made by the app before sending, so a retry is the same message
  conversation_id uuid NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  seq bigint NOT NULL,
  sender_id uuid NOT NULL,
  kind text NOT NULL DEFAULT 'text' CHECK (kind IN ('text', 'system', 'poll')),
  body text NOT NULL DEFAULT '',
  reply_to uuid,
  mentions uuid[] NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  edited_at timestamptz,
  deleted_at timestamptz,
  UNIQUE (conversation_id, seq)
);

CREATE TABLE reactions (
  message_id uuid NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  emoji text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (message_id, user_id, emoji)
);

CREATE TABLE polls (
  message_id uuid PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
  question text NOT NULL,
  options jsonb NOT NULL
);

CREATE TABLE poll_votes (
  message_id uuid NOT NULL REFERENCES polls(message_id) ON DELETE CASCADE,
  user_id uuid NOT NULL,
  option int NOT NULL,
  PRIMARY KEY (message_id, user_id)
);

-- What still has to be told to the live server, read by its "personal" consumer as the agency one reads messaging.outbox.
CREATE TABLE outbox (
  id bigserial PRIMARY KEY,
  method text NOT NULL,
  payload jsonb NOT NULL,
  partition int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_by_partition ON outbox (partition, id);

CREATE FUNCTION outbox_queued() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.payload := NEW.payload || jsonb_build_object('idempotency_key', 'personal-' || NEW.id);
  PERFORM pg_notify('personal_outbox', NEW.partition::text);
  RETURN NEW;
END $$;
CREATE TRIGGER outbox_queued BEFORE INSERT ON outbox FOR EACH ROW EXECUTE FUNCTION outbox_queued();

-- cw_member: the person asking is in the conversation now. It reads conversations, whose own policy reads only its own row.
CREATE FUNCTION cw_member(p_conversation uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT EXISTS (SELECT 1 FROM conversations c WHERE c.id = p_conversation AND cw_user() = ANY (c.member_ids))
$$;

DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['conversations', 'members', 'messages', 'reactions', 'polls', 'poll_votes'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;

-- A conversation is seen by the people in it. Whoever starts one must be in it. PostgreSQL checks a changed row against this policy
-- too, so the row stays visible to those who left (former_ids) for the moment they leave; what was said stays with cw_member, which
-- reads member_ids only, and every request below asks for cw_member.
CREATE POLICY seen_by_members ON conversations FOR SELECT USING (cw_user() = ANY (member_ids) OR cw_user() = ANY (former_ids));
CREATE POLICY started_by_a_member ON conversations FOR INSERT WITH CHECK (created_by = cw_user() AND cw_user() = ANY (member_ids));
CREATE POLICY changed_by_members ON conversations FOR UPDATE USING (cw_user() = ANY (member_ids)) WITH CHECK (true);

-- Membership rows: one's own (even after leaving), and those of the conversations one is in.
CREATE POLICY members_seen ON members FOR SELECT USING (user_id = cw_user() OR cw_member(conversation_id));
CREATE POLICY members_added ON members FOR INSERT WITH CHECK (cw_member(conversation_id));
CREATE POLICY members_changed ON members FOR UPDATE USING (user_id = cw_user() OR cw_member(conversation_id)) WITH CHECK (true);

-- What is said: only the people in the conversation, and each writes as themselves.
CREATE POLICY members_only ON messages FOR SELECT USING (cw_member(conversation_id));
CREATE POLICY sent_by_self ON messages FOR INSERT WITH CHECK (cw_member(conversation_id) AND sender_id = cw_user());
CREATE POLICY changed_by_members ON messages FOR UPDATE USING (cw_member(conversation_id)) WITH CHECK (cw_member(conversation_id));
CREATE POLICY members_only ON reactions FOR SELECT USING (EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id));
CREATE POLICY own_reaction ON reactions FOR INSERT WITH CHECK (user_id = cw_user() AND EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id));
CREATE POLICY own_reaction_removed ON reactions FOR DELETE USING (user_id = cw_user());
CREATE POLICY members_only ON polls FOR SELECT USING (EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id));
CREATE POLICY poll_added ON polls FOR INSERT WITH CHECK (EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id AND m.sender_id = cw_user()));
CREATE POLICY members_only ON poll_votes FOR SELECT USING (EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id));
CREATE POLICY own_vote ON poll_votes FOR INSERT WITH CHECK (user_id = cw_user() AND EXISTS (SELECT 1 FROM messages m WHERE m.id = message_id));
CREATE POLICY own_vote_changed ON poll_votes FOR UPDATE USING (user_id = cw_user()) WITH CHECK (user_id = cw_user());
CREATE POLICY own_vote_removed ON poll_votes FOR DELETE USING (user_id = cw_user());

-- One message as the apps receive it. A deleted message keeps its place and loses its words.
CREATE FUNCTION message_json(m messages) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', m.id, 'conversation_id', m.conversation_id, 'seq', m.seq, 'sender_id', m.sender_id, 'kind', m.kind,
    'body', CASE WHEN m.deleted_at IS NULL THEN m.body ELSE '' END,
    'reply_to', m.reply_to, 'mentions', to_jsonb(m.mentions), 'created_at', m.created_at, 'edited_at', m.edited_at, 'deleted', m.deleted_at IS NOT NULL,
    'reactions', coalesce((SELECT jsonb_agg(jsonb_build_object('emoji', r.emoji, 'user_id', r.user_id) ORDER BY r.created_at) FROM reactions r WHERE r.message_id = m.id), '[]'::jsonb),
    'poll', (SELECT jsonb_build_object('question', p.question, 'options', p.options,
      'votes', coalesce((SELECT jsonb_agg(jsonb_build_object('user_id', v.user_id, 'option', v.option)) FROM poll_votes v WHERE v.message_id = m.id), '[]'::jsonb))
      FROM polls p WHERE p.message_id = m.id AND m.deleted_at IS NULL))
$$;

-- One conversation as the person asking sees it. 'space' tells the apps it is a personal chat.
CREATE FUNCTION conversation_json(c conversations) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', c.id, 'space', 'personal', 'kind', c.kind, 'title', c.title, 'created_by', c.created_by, 'created_at', c.created_at,
    'last_seq', c.last_seq, 'last_message_at', c.last_message_at,
    'last_read_seq', me.last_read_seq, 'unread', greatest(c.last_seq - me.last_read_seq, 0), 'muted', me.muted, 'archived', me.archived,
    'members', (SELECT jsonb_agg(jsonb_build_object('user_id', m.user_id, 'role', m.role, 'last_read_seq', m.last_read_seq) ORDER BY m.joined_at, m.user_id)
      FROM members m WHERE m.conversation_id = c.id AND m.left_at IS NULL),
    'last_message', (SELECT message_json(x) FROM messages x WHERE x.conversation_id = c.id AND x.seq = c.last_seq))
  FROM members me WHERE me.conversation_id = c.id AND me.user_id = cw_user() AND me.left_at IS NULL
$$;
