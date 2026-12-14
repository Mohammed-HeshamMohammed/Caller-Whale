-- The Overview's one request (overview_mine.go) counts every lead a person sees by stage and check, and finds the first callbacks, tasks and
-- notes: these let it do that without reading the leads themselves, in a workspace of hundreds of thousands.
CREATE INDEX IF NOT EXISTS leads_open_counts ON crm.leads (org_id, stage, verdict, do_not_call) WHERE deleted_at IS NULL AND archived_at IS NULL;
CREATE INDEX IF NOT EXISTS leads_callbacks ON crm.leads (org_id, next_action_at) WHERE next_action_at IS NOT NULL AND deleted_at IS NULL AND archived_at IS NULL;
CREATE INDEX IF NOT EXISTS tasks_open ON crm.tasks (org_id, due_at) WHERE done_at IS NULL;
CREATE INDEX IF NOT EXISTS notes_recent ON crm.notes (org_id, occurred_at);
