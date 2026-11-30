-- What Caller Whale's staff set for one agency (platform_ops.go): stopped calls or texts, caps, and a legal hold; and every change, kept.
-- No row security: only the staff routes and the dialer's question read it, always for one agency by its id.
CREATE TABLE IF NOT EXISTS agency_limits (
  org_id          uuid PRIMARY KEY,
  calls_stopped   boolean NOT NULL DEFAULT false,
  texts_stopped   boolean NOT NULL DEFAULT false,
  stop_reason     text NOT NULL DEFAULT '',
  calls_per_lead  int NOT NULL DEFAULT 0,
  calls_at_once   int NOT NULL DEFAULT 0,
  calls_per_day   int NOT NULL DEFAULT 0,
  legal_hold      boolean NOT NULL DEFAULT false,
  legal_hold_why  text NOT NULL DEFAULT '',
  updated_at      timestamptz NOT NULL DEFAULT now(),
  updated_by      text NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS agency_limit_changes (
  id       bigserial PRIMARY KEY,
  org_id   uuid NOT NULL,
  at       timestamptz NOT NULL DEFAULT now(),
  by_id    text NOT NULL,
  by_label text NOT NULL,
  limits   jsonb NOT NULL,
  why      text NOT NULL
);
CREATE INDEX IF NOT EXISTS agency_limit_changes_org ON agency_limit_changes (org_id, at DESC);

-- Under a legal hold no lead of the agency is deleted, by any path: lead by lead, a list, an undone import, the retention rule, a data
-- request or a restore. The calls, notes and deals go only with their lead, so they are held with it.
CREATE OR REPLACE FUNCTION leads_legal_hold() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM crm.agency_limits WHERE org_id = crm.cw_org() AND legal_hold) THEN
    RAISE EXCEPTION 'This agency''s records are under a legal hold: nothing is deleted until Caller Whale lifts it.' USING ERRCODE = 'CWH01';
  END IF;
  RETURN NULL;
END $$;
DROP TRIGGER IF EXISTS leads_legal_hold ON leads;
CREATE TRIGGER leads_legal_hold BEFORE DELETE ON leads FOR EACH STATEMENT EXECUTE FUNCTION leads_legal_hold();
