-- TEL-28 review: a status change the CRM did not take when it was made (the CRM down), kept with its time and sent again until it
-- does, oldest first for each person. The CRM's attendance and timesheets are made of these changes.
CREATE TABLE waiting_statuses (
  id bigserial PRIMARY KEY,
  org_id uuid NOT NULL,
  user_id uuid NOT NULL,
  status text NOT NULL,
  at timestamptz NOT NULL,
  tries int NOT NULL DEFAULT 0,
  error text NOT NULL DEFAULT '',
  tried_at timestamptz
);
CREATE INDEX waiting_statuses_person ON waiting_statuses (org_id, user_id, id);
