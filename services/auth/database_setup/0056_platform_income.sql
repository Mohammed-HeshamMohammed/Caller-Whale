-- Income the owner enters beside the costs, and the day an entry is from: one paid once counts in that month, one that repeats counts from
-- that month on. Entries from before are costs, and with no day they count from when they were added.
ALTER TABLE platform_costs ADD COLUMN IF NOT EXISTS direction TEXT NOT NULL DEFAULT 'cost'; -- cost or income
ALTER TABLE platform_costs ADD COLUMN IF NOT EXISTS day TEXT NOT NULL DEFAULT '';           -- 2026-12-31, or empty
