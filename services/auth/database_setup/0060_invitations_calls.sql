-- A seat is for someone who works leads (D432). An invited team lead or admin takes one only when they will make calls, so an invitation
-- says whether they will. Everyone else's stays true; invitations from before this hold a seat, as they did.
ALTER TABLE access_invitations ADD COLUMN IF NOT EXISTS calls boolean NOT NULL DEFAULT true;
