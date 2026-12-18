-- Debts the owner keeps beside costs and income: what the company owes and what is owed to it, by the company as a whole or by one person
-- (an owner, a cofounder or a staff member), with each payment made on it. Amounts are in the currency's smallest unit (cents).
CREATE TABLE IF NOT EXISTS platform_debts (
  id TEXT PRIMARY KEY,
  direction TEXT NOT NULL,              -- we_owe or owed_to_us
  person_id TEXT NOT NULL DEFAULT '',   -- a staff account, or empty for someone outside (a bank, a lender, a customer)
  party_name TEXT NOT NULL,             -- the person's name when it was added, or the name typed
  amount_minor BIGINT NOT NULL,
  currency TEXT NOT NULL,
  reason TEXT NOT NULL,
  started TEXT NOT NULL,                -- 2026-12-31
  due TEXT NOT NULL DEFAULT '',         -- 2027-03-31, or empty
  note TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL,
  created_at BIGINT NOT NULL
);
CREATE TABLE IF NOT EXISTS platform_debt_payments (
  id TEXT PRIMARY KEY,
  debt_id TEXT NOT NULL REFERENCES platform_debts(id) ON DELETE CASCADE,
  amount_minor BIGINT NOT NULL,
  day TEXT NOT NULL,                    -- 2026-12-31
  note TEXT NOT NULL DEFAULT '',
  created_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS platform_debt_payments_debt ON platform_debt_payments (debt_id);
