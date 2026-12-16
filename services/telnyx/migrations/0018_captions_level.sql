-- The captions level (2026-12-16): the owner or an admin may pick how the agency's calls are heard, from quickest (light) to most
-- accurate (best). Empty: automatic, the speech engine starts with the quickest and goes up while the server has room.
ALTER TABLE sms_settings ADD COLUMN captions_level text CHECK (captions_level IN ('light', 'fast', 'best'));
