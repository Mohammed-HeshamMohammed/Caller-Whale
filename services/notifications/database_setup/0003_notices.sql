-- The notification list (D40, D197, D198): what each person is told inside the app, in four categories. Other services add notices
-- through POST /v1/notices with their NOTIFY_TOKENS token; people read them through the gateway. "Other agencies" is not stored: it is
-- an agency's work seen from anywhere but that agency, and is shown without details (D39).
CREATE TABLE notices (
  id         bigserial PRIMARY KEY,
  user_id    text NOT NULL,
  category   text NOT NULL CHECK (category IN ('work', 'personal', 'account')),
  org_id     text,
  kind       text NOT NULL,
  grp        text NOT NULL DEFAULT '',
  text_one   text NOT NULL,
  text_many  text NOT NULL DEFAULT '',
  link       text NOT NULL DEFAULT '',
  link_many  text NOT NULL DEFAULT '',
  count      integer NOT NULL DEFAULT 1,
  caller     text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  read_at    timestamptz,
  CHECK ((category = 'work') = (org_id IS NOT NULL))
);
CREATE INDEX notices_by_user ON notices (user_id, updated_at DESC, id DESC);
CREATE INDEX notices_unread ON notices (user_id, kind) WHERE read_at IS NULL;
CREATE INDEX notices_age ON notices (updated_at);

-- The categories a person switched off. Account and security cannot be (D40).
CREATE TABLE notice_settings (
  user_id    text PRIMARY KEY,
  off        text[] NOT NULL DEFAULT '{}',
  updated_at timestamptz NOT NULL DEFAULT now()
);
