-- An incoming call rings people who may not pick up. This service answers it first, so its own answer says nothing: who was rung, when one of
-- them answered, and when the caller was asked for a voicemail instead are kept apart. In a table of their own: the version before this one
-- reads every column of calls, and one it does not know would stop its calls while a release is under way, or after going back to it.
CREATE TABLE call_rings (
  call_id uuid PRIMARY KEY REFERENCES calls (id) ON DELETE CASCADE,
  rung text[] NOT NULL DEFAULT '{}',
  agent_answered_at timestamptz,
  voicemail_at timestamptz
);
