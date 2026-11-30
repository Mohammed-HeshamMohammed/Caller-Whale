-- Calling rules the staff enter for a state or any group of area codes (platform_rules.go). Empty until someone enters one: the law's own
-- answer comes from the lawyer, never from this file. They apply to every agency, so they carry no org_id.
CREATE TABLE IF NOT EXISTS calling_rules (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  area_codes  text[] NOT NULL,
  zones       text[] NOT NULL,
  days        int[] NOT NULL,           -- 0 Sunday to 6 Saturday
  from_min    int NOT NULL,             -- minutes of the day, in each of the zones
  until_min   int NOT NULL,
  per_day     int NOT NULL DEFAULT 0,   -- calls to one number in 24 hours; 0 for no cap
  texts       boolean NOT NULL DEFAULT false,
  source      text NOT NULL,            -- where the rule comes from, like the lawyer's letter
  is_on       boolean NOT NULL DEFAULT true,
  updated_at  timestamptz NOT NULL DEFAULT now(),
  updated_by  text NOT NULL
);
-- Agencies that staff practise in: their calls and texts stay stopped, and only the made-up leads are put in and taken out.
-- No row security: only the staff routes read it.
CREATE TABLE IF NOT EXISTS practice_agencies (
  org_id  uuid PRIMARY KEY,
  at      timestamptz NOT NULL DEFAULT now(),
  by_label text NOT NULL
);
