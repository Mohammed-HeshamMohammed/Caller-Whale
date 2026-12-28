-- D435: what the carrier really charged for calls and texts, by day (UTC), agency and kind of charge, read from its own records
-- (phone_costs.go). A day is written again on each reading, as the carrier may add to it for a while.
CREATE TABLE carrier_costs (
  day date NOT NULL,
  org_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000', -- the nil id: a charge that names no call or number of ours
  product text NOT NULL,                  -- the carrier's name for the kind of record, like sip-trunking
  cost_micros bigint NOT NULL CHECK (cost_micros >= 0), -- millionths of a US dollar
  read_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (day, org_id, product)
);
