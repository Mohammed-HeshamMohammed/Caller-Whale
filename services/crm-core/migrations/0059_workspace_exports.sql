-- CRM-37: a whole workspace download. The agency's owner asks for it with their second step; the dialer adds the agency's calls and
-- texts; the outbox queue builds one zip (every CRM table as CSV and as JSON lines, the files on leads, the calls and texts) and the
-- owner downloads it for 7 days. Every request and every download is kept here.

-- Who asked and where it stands. No lead data: the dialer's internal route and the queue read it across agencies, so it has no row
-- security (listed in crossAgencyTables).
CREATE TABLE workspace_exports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  asked_by uuid NOT NULL,
  asked_label text NOT NULL DEFAULT '',
  status text NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'building', 'ready', 'failed', 'expired')),
  -- the dialer's calls and texts: waiting for them, included, missing (the dialer did not send them in time) or off (no dialer)
  dialer text NOT NULL DEFAULT 'waiting' CHECK (dialer IN ('waiting', 'included', 'missing', 'off')),
  attempts int NOT NULL DEFAULT 0,
  asked_at timestamptz NOT NULL DEFAULT now(),
  building_since timestamptz,
  ready_at timestamptz,
  expires_at timestamptz,
  size_bytes bigint NOT NULL DEFAULT 0,
  tables jsonb NOT NULL DEFAULT '{}',      -- rows in each file of the zip
  error text NOT NULL DEFAULT '',
  downloads int NOT NULL DEFAULT 0,
  last_download_at timestamptz,
  last_download_by uuid
);
CREATE INDEX workspace_exports_org ON workspace_exports (org_id, asked_at DESC);
CREATE INDEX workspace_exports_open ON workspace_exports (status, asked_at) WHERE status IN ('waiting', 'building', 'ready');
-- One request at a time per agency.
CREATE UNIQUE INDEX workspace_exports_one_open ON workspace_exports (org_id) WHERE status IN ('waiting', 'building');

-- The bytes, in pieces of up to 4 MB: each table the dialer sent ('dialer/<table>', gzipped JSON lines) and the finished zip ('zip').
-- They are the agency's data, so they are under its row security; a restore leaves them alone (restoreSkip).
CREATE TABLE workspace_export_chunks (
  export_id uuid NOT NULL REFERENCES workspace_exports(id) ON DELETE CASCADE,
  org_id uuid NOT NULL,
  part text NOT NULL CHECK (part = 'zip' OR part ~ '^dialer/[a-z_]{1,40}$'),
  n int NOT NULL CHECK (n >= 0),
  data bytea NOT NULL,
  PRIMARY KEY (export_id, part, n)
);
ALTER TABLE workspace_export_chunks ENABLE ROW LEVEL SECURITY;
ALTER TABLE workspace_export_chunks FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS org_isolation ON workspace_export_chunks;
CREATE POLICY org_isolation ON workspace_export_chunks USING (org_id = cw_org()) WITH CHECK (org_id = cw_org());
-- Counted with the rest when a closed agency's rows are counted (CRM-05).
CREATE POLICY counted_for_deletion ON workspace_export_chunks FOR SELECT
  USING (current_setting('cw.inventory', true) = 'on' AND org_id::text = current_setting('cw.org_id', true));
