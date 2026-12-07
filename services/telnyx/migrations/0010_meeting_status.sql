-- D406: Meeting is a status beside Available, Break and Off. Like Break, nobody in a Meeting is rung (only "available" people are):
-- auto dial stops after the current call, and an incoming call goes to the others on the number. The CRM counts it as work time.
ALTER TABLE agent_status DROP CONSTRAINT IF EXISTS agent_status_status_check;
ALTER TABLE agent_status ADD CONSTRAINT agent_status_status_check CHECK (status IN ('available', 'break', 'meeting', 'off'));
