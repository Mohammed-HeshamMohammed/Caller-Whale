-- CRM-02 review.
--
-- A report waiting past its day (threats 1 day, others 3, D196) sends the owner and cofounder one email reminder: the sign-in service
-- asks for the ones not yet reminded, and they are marked here.
ALTER TABLE reports ADD COLUMN reminded_at timestamptz;

-- A person may update their own standing only to appeal it (D89): row security lets them update the row, and this keeps everything
-- else (the kind, its end, lifting it, the appeal's decision) to staff.
CREATE FUNCTION standing_changed_by_self() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NOT cw_staff() AND (NEW.user_id, NEW.kind, NEW.until, NEW.decided_by, NEW.note, NEW.created_at, NEW.lifted_at, NEW.lifted_by,
      NEW.appeal_decision, NEW.appeal_decided_by, NEW.appeal_decided_at) IS DISTINCT FROM (OLD.user_id, OLD.kind, OLD.until,
      OLD.decided_by, OLD.note, OLD.created_at, OLD.lifted_at, OLD.lifted_by, OLD.appeal_decision, OLD.appeal_decided_by, OLD.appeal_decided_at) THEN
    RAISE EXCEPTION 'only staff change a decision; the person may only appeal it' USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER standing_changed_by_self BEFORE UPDATE ON standing FOR EACH ROW EXECUTE FUNCTION standing_changed_by_self();
