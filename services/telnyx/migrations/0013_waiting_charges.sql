-- TEL-22 review: a call's minutes or a text that billing did not take when it ended (billing down), kept and sent again until it
-- does. The request id is the call's or the text's own, so billing counts it once however often it is sent.
CREATE TABLE waiting_charges (
  request_id text PRIMARY KEY,
  org_id uuid NOT NULL,
  ask jsonb NOT NULL,
  tries int NOT NULL DEFAULT 0,
  error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  tried_at timestamptz
);
