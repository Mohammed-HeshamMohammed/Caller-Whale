-- Giving leads in a random order (assign.go): a run that picks its leads at random walks them by a key made from each lead's id and
-- the run's id, so the order is the same after a restart, and keeps the last key here instead of the last lead id.
ALTER TABLE assignment_runs ADD COLUMN cursor_key text;
