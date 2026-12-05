-- Build step 6, roster sync: someone who leaves an agency leaves all its conversations, direct chats included (teams.go). If they come
-- back and open the direct chat with the same person again, it is the same chat with its history: the row of a direct chat is visible
-- to both people it is between, even while one of them is out. What was said in it stays with its members only.
DROP POLICY members_only ON conversations;
CREATE POLICY members_only ON conversations
  USING (org_id = cw_org() AND (created_by = cw_user() OR cw_member(id) OR kind IN ('team', 'announcements')
    OR (kind = 'direct' AND cw_user()::text = ANY (string_to_array(direct_key, '|')))))
  WITH CHECK (org_id = cw_org());
