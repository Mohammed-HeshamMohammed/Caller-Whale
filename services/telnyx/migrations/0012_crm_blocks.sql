-- TEL-23 review: an opt-out (or START) from a lead's reply, waiting for the CRM to take it. Saved with the reply, so a CRM that is
-- down when the reply comes loses nothing; sent in order for each number, and removed once the CRM took it.
CREATE TABLE crm_blocks (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL,
  user_id uuid,
  phone_number text NOT NULL,
  lead_id text NOT NULL DEFAULT '',
  payload jsonb NOT NULL,
  tries int NOT NULL DEFAULT 0,
  error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX crm_blocks_number ON crm_blocks(org_id, phone_number, id);
-- When the CRM last refused a number's block: the loop sends the numbers not tried for longest first, so one that keeps failing
-- never holds the others back.
ALTER TABLE crm_blocks ADD COLUMN tried_at timestamptz;
