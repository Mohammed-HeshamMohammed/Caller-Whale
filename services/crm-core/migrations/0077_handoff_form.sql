-- The agency's own handoff form (calls topic 6): the questions a caller answers when a lead is qualified, made by the owner or an admin.
-- Empty means the agency has not made one, and a handoff keeps its free-text note. A handoff keeps the answers it was sent with, with
-- each question's words at that time, so changing the form later never changes what a closer was told.
ALTER TABLE orgs ADD COLUMN handoff_form jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(handoff_form) = 'array');
ALTER TABLE handoffs ADD COLUMN answers jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(answers) = 'array');
