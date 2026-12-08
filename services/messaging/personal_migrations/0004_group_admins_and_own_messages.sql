-- CRM-01 review.
--
-- A personal group's owner names admins; the owner and admins add and remove people (D73).
ALTER TABLE members DROP CONSTRAINT IF EXISTS members_role_check;
ALTER TABLE members ADD CONSTRAINT members_role_check CHECK (role IN ('owner', 'admin', 'member'));

-- Only the person who sent a message changes it (edits it, or deletes it). Row security lets every member lock a message (reactions
-- and votes do), so the change itself is checked here; before, only the service's own check stopped it.
CREATE FUNCTION message_changed_by_sender() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.sender_id IS DISTINCT FROM cw_user() OR NEW.sender_id IS DISTINCT FROM OLD.sender_id THEN
    RAISE EXCEPTION 'only its sender changes a message' USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER message_changed_by_sender BEFORE UPDATE ON messages FOR EACH ROW EXECUTE FUNCTION message_changed_by_sender();
