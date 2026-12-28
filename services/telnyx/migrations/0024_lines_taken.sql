-- D437: the calls going now, every agency's, are counted before each call.
CREATE INDEX calls_live ON calls (created_at) WHERE report_state = 'live' AND ended_at IS NULL;
