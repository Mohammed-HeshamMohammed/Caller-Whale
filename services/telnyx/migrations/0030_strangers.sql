-- D447: texts from numbers that are no lead of the agency's. Each such number has an id of its own, because someone who sees numbers
-- masked (D163) must not find it in an address. lead_id is the lead it became: its texts are part of that lead's conversation then.
CREATE TABLE sms_strangers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  phone_number text NOT NULL,
  lead_id uuid,
  linked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (org_id, phone_number)
);
CREATE INDEX sms_strangers_linked ON sms_strangers (org_id, linked_at) WHERE linked_at IS NOT NULL;
CREATE INDEX sms_unlinked ON sms_messages (org_id, from_number, created_at) WHERE lead_id IS NULL;
