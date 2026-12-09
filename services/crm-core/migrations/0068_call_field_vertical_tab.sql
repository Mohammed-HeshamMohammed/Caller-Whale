-- importing.call_field (0049) trimmed with E' \t\n\r\f\v', but \v is not an escape in Postgres: it is the letter v. Every field of an
-- imported call history lost a v at either end, so "voicemail" became "oicemail", which call_events refuses, and a history with a
-- voicemail failed to import. The vertical tab is written as \013 now.
CREATE OR REPLACE FUNCTION importing.call_field(d jsonb, k text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN jsonb_typeof(d -> k) = 'string' THEN btrim(d ->> k, E' \t\n\r\f\013') ELSE '' END
$$;
