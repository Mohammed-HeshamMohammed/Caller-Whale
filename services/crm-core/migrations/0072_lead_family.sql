-- CRM-40 review: a lead merge moves the merged lead's handoffs to the kept lead but leaves its history (audit events) where it was.
-- Goals and member stats match an accepted handoff to the lead's change it made, so they look across the leads merged together.
CREATE INDEX IF NOT EXISTS lead_merges_merged ON lead_merges(merged_id);

-- The leads merged together with this one (itself included): up to the lead they were kept as, then every lead merged into it.
-- Undone merges are left out. Read under the caller's own row security.
CREATE OR REPLACE FUNCTION cw_lead_family(lead uuid) RETURNS SETOF uuid LANGUAGE sql STABLE AS $$
  WITH RECURSIVE up(id) AS (
    SELECT lead
    UNION
    SELECT m.kept_id FROM lead_merges m JOIN up ON m.merged_id = up.id WHERE m.org_id = cw_org() AND m.undone_at IS NULL
  ), down(id) AS (
    SELECT u.id FROM up u WHERE NOT EXISTS (SELECT 1 FROM lead_merges m WHERE m.merged_id = u.id AND m.org_id = cw_org() AND m.undone_at IS NULL)
    UNION
    SELECT m.merged_id FROM lead_merges m JOIN down ON m.kept_id = down.id WHERE m.org_id = cw_org() AND m.undone_at IS NULL
  )
  SELECT id FROM down
$$;
