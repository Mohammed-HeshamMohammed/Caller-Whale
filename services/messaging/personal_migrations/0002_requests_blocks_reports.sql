-- Message requests, blocking, reports and limits for personal chats (build step 7, CRM-02; D11, D12, D31-D35, D50, D60, D61, D73,
-- D88, D89, D190-D196). Plan: docs/2-work/plans/in-depth/people-teams-chats-clients/03-chats.md.
--
-- Two more things a transaction can say about itself, besides the person (cw.user_id):
--   cw.staff = 'on'  the platform owner or cofounder reviewing reports, with their second step (the service checks both first);
--   cw.sweep = 'on'  the service's own clean-up: requests unanswered for 30 days, report copies older than 90 days.

CREATE FUNCTION cw_staff() RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT coalesce(current_setting('cw.staff', true), '') = 'on' $$;
CREATE FUNCTION cw_sweeper() RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT coalesce(current_setting('cw.sweep', true), '') = 'on' $$;

-- People asked to join a conversation who have not answered yet (a message request, or being added to a group by someone they do not
-- know). They see the conversation's row, never what is said in it: cw_member still reads member_ids only. Someone who turned a
-- request down goes to former_ids, which shows them the bare row for the moment they answer and nothing more.
ALTER TABLE conversations ADD COLUMN asked_ids uuid[] NOT NULL DEFAULT '{}';
CREATE INDEX conversations_by_asked ON conversations USING gin (asked_ids);

DROP POLICY seen_by_members ON conversations;
CREATE POLICY seen_by_members ON conversations FOR SELECT
  USING (cw_user() = ANY (member_ids) OR cw_user() = ANY (former_ids) OR cw_user() = ANY (asked_ids) OR cw_sweeper());
DROP POLICY changed_by_members ON conversations;
CREATE POLICY changed_by_members ON conversations FOR UPDATE
  USING (cw_user() = ANY (member_ids) OR cw_user() = ANY (asked_ids) OR cw_sweeper()) WITH CHECK (true);
-- Only the clean-up removes a conversation: a direct chat that never got past its request.
CREATE POLICY removed_by_sweep ON conversations FOR DELETE USING (cw_sweeper());

-- A message request (D11, D73, D190-D192). The opening message is kept here as plain text, so the person asked reads it without
-- being in the conversation. The row stays after it is answered or taken away: it is how the 30-day rules and the spam protection
-- count, and the person who asked never learns whether it was declined (D192).
CREATE TABLE requests (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id uuid REFERENCES conversations(id) ON DELETE SET NULL,
  kind text NOT NULL CHECK (kind IN ('direct', 'group')),
  user_id uuid NOT NULL,                        -- the person asked
  asked_by uuid NOT NULL,
  asker_name text NOT NULL DEFAULT '',          -- the asker's name and tag when they asked (D190)
  asker_tag text NOT NULL DEFAULT '',
  group_title text NOT NULL DEFAULT '',
  first_message text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  answer text CHECK (answer IN ('accepted', 'declined', 'reported')),
  answered_at timestamptz,
  removed_at timestamptz,                       -- taken away unanswered after 30 days, or when one of the two blocked the other
  CHECK (user_id <> asked_by)
);
CREATE INDEX requests_to ON requests (user_id, created_at);
CREATE INDEX requests_from ON requests (asked_by, created_at);
CREATE UNIQUE INDEX requests_one_open ON requests (conversation_id, user_id) WHERE answer IS NULL AND removed_at IS NULL;

-- Each new person someone starts a personal chat with, asks or adds, for the 20 a day (D60).
CREATE TABLE new_people (
  user_id uuid NOT NULL,
  person_id uuid NOT NULL,
  at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX new_people_by_user ON new_people (user_id, at);

-- Blocks (D31-D35). Who blocked whom is read by the service for every pair, to close every route between two people; the API
-- shows each person only the blocks they made, and tells someone blocked only that they cannot message (D31).
CREATE TABLE blocks (
  user_id uuid NOT NULL,
  blocked_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, blocked_id),
  CHECK (user_id <> blocked_id)
);
CREATE INDEX blocks_by_blocked ON blocks (blocked_id);

CREATE FUNCTION blocked(a uuid, b uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
  SELECT EXISTS (SELECT 1 FROM blocks WHERE (user_id = a AND blocked_id = b) OR (user_id = b AND blocked_id = a))
$$;

-- Reports (D12, D193, D195, D196). The copy is the reported messages with a few before and after, taken by the reporter, who could
-- read them; it is all staff ever read of a personal chat, and it is emptied after 90 days. 'automatic' is the spam protection's
-- own entry (D88): the person themselves is its reporter.
CREATE TABLE reports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  reporter_id uuid NOT NULL,
  reported_id uuid NOT NULL,
  reason text NOT NULL CHECK (reason IN ('spam', 'harassment', 'lead_data', 'impersonation', 'automatic')),
  note text NOT NULL DEFAULT '',
  conversation_id uuid,                         -- no reference: the report outlives the conversation
  request_id uuid,
  copy jsonb,                                   -- null once 90 days have passed
  created_at timestamptz NOT NULL DEFAULT now(),
  decision text CHECK (decision IN ('warn', 'limit', 'suspend', 'dismiss')),
  decided_by uuid,
  decided_at timestamptz,
  copy_removed_at timestamptz
);
CREATE INDEX reports_open ON reports (reported_id, created_at) WHERE decision IS NULL;
CREATE INDEX reports_by_reporter ON reports (reporter_id, created_at);

-- What staff decided about a person, and the spam protection's automatic limit (D50, D88, D89). A limit stops new personal chats:
-- no requests, no new chats, nobody added; the person keeps the chats they have. A suspension stops personal chats altogether.
CREATE TABLE standing (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('warn', 'limit', 'suspend', 'automatic')),
  until timestamptz,                            -- a limit's end; null: until staff decide (suspend, automatic)
  decided_by uuid,                              -- null: the spam protection
  note text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  lifted_at timestamptz,
  lifted_by uuid,
  appeal text,                                  -- the person's one appeal (D89)
  appealed_at timestamptz,
  appeal_decision text CHECK (appeal_decision IN ('upheld', 'lifted')),
  appeal_decided_by uuid,
  appeal_decided_at timestamptz
);
CREATE INDEX standing_by_user ON standing (user_id, created_at);

-- Every look staff take at a report, and every decision (D61).
CREATE TABLE staff_looks (
  id bigserial PRIMARY KEY,
  staff_id uuid NOT NULL,
  report_id uuid,
  standing_id uuid,
  action text NOT NULL,
  at timestamptz NOT NULL DEFAULT now()
);

-- The 30 messages a minute (D60) count one's own sending.
CREATE INDEX messages_by_sender ON messages (sender_id, created_at);

DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['requests', 'new_people', 'blocks', 'reports', 'standing', 'staff_looks'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;

-- A request is seen by the two people it is between; the person asked answers it, either of them can take it away (a block).
CREATE POLICY between_the_two ON requests FOR SELECT USING (user_id = cw_user() OR asked_by = cw_user() OR cw_sweeper());
CREATE POLICY asked_by_self ON requests FOR INSERT WITH CHECK (asked_by = cw_user());
CREATE POLICY answered_by_the_two ON requests FOR UPDATE USING (user_id = cw_user() OR asked_by = cw_user() OR cw_sweeper()) WITH CHECK (true);
CREATE POLICY removed_by_sweep ON requests FOR DELETE USING (cw_sweeper());

CREATE POLICY own_count ON new_people FOR SELECT USING (user_id = cw_user() OR cw_sweeper());
CREATE POLICY own_count_added ON new_people FOR INSERT WITH CHECK (user_id = cw_user());
CREATE POLICY removed_by_sweep ON new_people FOR DELETE USING (cw_sweeper());

CREATE POLICY read_by_the_service ON blocks FOR SELECT USING (true);
CREATE POLICY own_block ON blocks FOR INSERT WITH CHECK (user_id = cw_user());
CREATE POLICY own_block_removed ON blocks FOR DELETE USING (user_id = cw_user());

CREATE POLICY reporter_and_staff ON reports FOR SELECT USING (reporter_id = cw_user() OR cw_staff() OR cw_sweeper());
CREATE POLICY reported_by_self ON reports FOR INSERT WITH CHECK (reporter_id = cw_user());
CREATE POLICY decided_by_staff ON reports FOR UPDATE USING (cw_staff() OR cw_sweeper()) WITH CHECK (true);

-- The person sees their own standing and appeals it; staff decide. The spam protection's limit is written in the person's own request.
CREATE POLICY own_and_staff ON standing FOR SELECT USING (user_id = cw_user() OR cw_staff());
CREATE POLICY staff_or_automatic ON standing FOR INSERT
  WITH CHECK (cw_staff() OR (user_id = cw_user() AND kind = 'automatic' AND decided_by IS NULL));
CREATE POLICY appealed_or_decided ON standing FOR UPDATE USING (user_id = cw_user() OR cw_staff()) WITH CHECK (true);

CREATE POLICY staff_only ON staff_looks FOR SELECT USING (cw_staff());
CREATE POLICY staff_only_added ON staff_looks FOR INSERT WITH CHECK (cw_staff() AND staff_id = cw_user());

-- A message as the person asking sees it: 'hidden' when one of the two blocked the other, in a group they are both in (D32). The
-- words stay, so the app can show them on demand.
CREATE OR REPLACE FUNCTION message_json(m messages) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', m.id, 'conversation_id', m.conversation_id, 'seq', m.seq, 'sender_id', m.sender_id, 'kind', m.kind,
    'body', CASE WHEN m.deleted_at IS NULL THEN m.body ELSE '' END,
    'reply_to', m.reply_to, 'mentions', to_jsonb(m.mentions), 'created_at', m.created_at, 'edited_at', m.edited_at, 'deleted', m.deleted_at IS NOT NULL,
    'hidden', m.sender_id <> cw_user() AND m.kind <> 'system' AND blocked(m.sender_id, cw_user()),
    'reactions', coalesce((SELECT jsonb_agg(jsonb_build_object('emoji', r.emoji, 'user_id', r.user_id) ORDER BY r.created_at) FROM reactions r WHERE r.message_id = m.id), '[]'::jsonb),
    'poll', (SELECT jsonb_build_object('question', p.question, 'options', p.options,
      'votes', coalesce((SELECT jsonb_agg(jsonb_build_object('user_id', v.user_id, 'option', v.option)) FROM poll_votes v WHERE v.message_id = m.id), '[]'::jsonb))
      FROM polls p WHERE p.message_id = m.id AND m.deleted_at IS NULL))
$$;

-- A conversation as the person asking sees it. 'waiting_for' is who they asked and who has not joined: a declined request looks
-- the same as one still waiting (D192). In a direct chat, 'blocked' says one of the two blocked the other, and 'you_blocked' that
-- it was them.
CREATE OR REPLACE FUNCTION conversation_json(c conversations) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object(
    'id', c.id, 'space', 'personal', 'kind', c.kind, 'title', c.title, 'created_by', c.created_by, 'created_at', c.created_at,
    'last_seq', c.last_seq, 'last_message_at', c.last_message_at,
    'last_read_seq', me.last_read_seq, 'unread', greatest(c.last_seq - me.last_read_seq, 0), 'muted', me.muted, 'archived', me.archived,
    'members', (SELECT jsonb_agg(jsonb_build_object('user_id', m.user_id, 'role', m.role, 'last_read_seq', m.last_read_seq) ORDER BY m.joined_at, m.user_id)
      FROM members m WHERE m.conversation_id = c.id AND m.left_at IS NULL),
    'waiting_for', coalesce((SELECT jsonb_agg(r.user_id ORDER BY r.created_at) FROM requests r
      WHERE r.conversation_id = c.id AND r.asked_by = cw_user() AND r.removed_at IS NULL AND r.answer IS DISTINCT FROM 'accepted'), '[]'::jsonb),
    'blocked', c.kind = 'direct' AND EXISTS (SELECT 1 FROM blocks b WHERE c.direct_key LIKE '%' || b.user_id::text || '%' AND c.direct_key LIKE '%' || b.blocked_id::text || '%'),
    'you_blocked', c.kind = 'direct' AND EXISTS (SELECT 1 FROM blocks b WHERE b.user_id = cw_user() AND c.direct_key LIKE '%' || b.blocked_id::text || '%'),
    'last_message', (SELECT message_json(x) FROM messages x WHERE x.conversation_id = c.id AND x.seq = c.last_seq))
  FROM members me WHERE me.conversation_id = c.id AND me.user_id = cw_user() AND me.left_at IS NULL
$$;
