-- D427: the four statuses (Taking calls, Break, Meeting, Off) switch on their own by the agency's rules, set by the owner or an admin:
--   * idle_break_minutes: someone Taking calls with no activity in the app this long goes on Break (0: never).
--   * off_after_shift: someone with a shift goes Off when it ends (after its grace minutes).
ALTER TABLE orgs ADD COLUMN idle_break_minutes integer NOT NULL DEFAULT 15 CHECK (idle_break_minutes BETWEEN 0 AND 240);
ALTER TABLE orgs ADD COLUMN off_after_shift boolean NOT NULL DEFAULT true;
