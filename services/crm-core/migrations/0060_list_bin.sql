-- CRM-38: a recycle bin for deleted lists, and a restore to a day the agency's owner picks.
--   * Deleting a list puts it in the bin for 30 days: the list is hidden and its leads are set aside (deleted_at, binned_with), so
--     they leave every device. Whoever may delete a list may put it back with its leads; the owner or an admin may delete it for good
--     sooner. After 30 days it is deleted for good as before (the leads, their records, the imports and the learned copy).
--   * The owner may ask, with their second step, to restore the agency to one of the last 30 daily backups; staff prepare that copy
--     and run the restore (step 41). The owner's request needs no second confirmation.

ALTER TABLE projects ADD COLUMN deleted_at timestamptz;
ALTER TABLE projects ADD COLUMN deleted_by uuid;
ALTER TABLE projects ADD COLUMN deleted_label text NOT NULL DEFAULT '';
-- The list in the bin a lead went with: only these come back with it. (Its index is built later, without blocking: db.go.)
ALTER TABLE leads ADD COLUMN binned_with uuid;

-- The lists in the bin, read across agencies by the queue that deletes them after 30 days. No lead data: listed in crossAgencyTables.
CREATE TABLE list_bin (
  project_id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  deleted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX list_bin_due ON list_bin (deleted_at);

ALTER TABLE agency_restores ADD COLUMN asked_by text NOT NULL DEFAULT 'staff' CHECK (asked_by IN ('staff', 'owner'));
