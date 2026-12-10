-- CRM-34 review: Google's answer is kept with its state until the person who started the connecting finishes it in the app, signed
-- in, with the one-use token only their browser was given. So a consent link someone else made cannot tie this person's Google account
-- to that other CRM account.
ALTER TABLE google_states ADD COLUMN code bytea;        -- Google's code, encrypted with GOOGLE_TOKEN_KEY, once Google has answered
ALTER TABLE google_states ADD COLUMN finish_hash bytea; -- sha256 of the token the browser was sent on to the app with
