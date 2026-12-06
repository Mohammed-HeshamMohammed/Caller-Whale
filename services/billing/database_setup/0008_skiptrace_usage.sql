-- CRM-07 (D218, D221, D223): skip tracing is counted like minutes. A trace is charged to the lead's team and client (and the person
-- who ran it), within their monthly budgets, and taken from the plan's skip tracing credits for the period (skiptrace_credits).
ALTER TABLE billing.usage DROP CONSTRAINT usage_kind_check;
ALTER TABLE billing.usage ADD CONSTRAINT usage_kind_check CHECK (kind IN ('minutes', 'texts', 'ai', 'skiptrace'));
ALTER TABLE billing.budgets DROP CONSTRAINT budgets_kind_check;
ALTER TABLE billing.budgets ADD CONSTRAINT budgets_kind_check CHECK (kind IN ('minutes', 'texts', 'ai', 'skiptrace'));
ALTER TABLE billing.raise_requests DROP CONSTRAINT raise_requests_kind_check;
ALTER TABLE billing.raise_requests ADD CONSTRAINT raise_requests_kind_check CHECK (kind IN ('minutes', 'texts', 'ai', 'skiptrace'));
-- The ledger: account_id is the workspace for skip tracing credits, as for call minutes.
ALTER TABLE billing.ledger DROP CONSTRAINT ledger_kind_check;
ALTER TABLE billing.ledger ADD CONSTRAINT ledger_kind_check CHECK (kind IN ('minutes', 'credits', 'skiptrace'));
