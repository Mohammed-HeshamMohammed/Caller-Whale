-- When our own voicemail detection last failed to answer (own_detection.go): one row, shared by the container that places calls and the one
-- that hears about them. No row: never.
CREATE TABLE IF NOT EXISTS own_detection_failure (
    one       boolean PRIMARY KEY DEFAULT true CHECK (one),
    failed_at timestamptz NOT NULL
);
