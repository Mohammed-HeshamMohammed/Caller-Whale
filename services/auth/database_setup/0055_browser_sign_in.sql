-- One sign-in per browser for callerwhale.com and app.callerwhale.com (browser.go). The browser holds a random cookie, only for this
-- service; its hash is kept here with the sign-in it stands for (root_sid: the first session, the others have it as parent_id).
CREATE TABLE IF NOT EXISTS browser_sign_ins (
  token_hash TEXT PRIMARY KEY,
  root_sid   TEXT NOT NULL,
  expires_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS browser_sign_ins_expiry ON browser_sign_ins (expires_at);
