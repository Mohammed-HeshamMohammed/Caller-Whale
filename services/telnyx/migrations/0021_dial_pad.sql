-- D402: calling a number that is not a lead, from the dial pad. Off until someone who manages callers turns it on: the owner or an
-- admin for everyone who calls (subject_id the nil id), they or a team's lead for a team, and any of them for themself.
CREATE TABLE dial_pad (
  org_id uuid NOT NULL,
  subject_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
  person boolean NOT NULL DEFAULT false, -- subject_id is a person, not a team
  set_by uuid NOT NULL,
  set_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, subject_id)
);
-- An agency's calls to numbers that are not leads count toward the staff's caps on a day's calls.
CREATE INDEX calls_not_leads ON calls (org_id, created_at) WHERE lead_id IS NULL;
