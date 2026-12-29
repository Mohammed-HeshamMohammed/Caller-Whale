-- D442: how many extra numbers an agency pays for from its next month on, when that is fewer than now. NULL: as many as now. The provider
-- was told already; the places themselves change when the next month is paid.
ALTER TABLE billing.number_places ADD COLUMN next_places integer CHECK (next_places >= 0);
