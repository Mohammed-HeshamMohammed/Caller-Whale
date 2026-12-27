-- Plans sold per person. For those, `seats` is the fewest people the plan is sold for and `price_minor` is what that many pay a
-- month, so one person costs price_minor / seats; every limit grows with the people paid for. Team is sold this way, from 3 people.
ALTER TABLE billing.plans ADD COLUMN per_person boolean NOT NULL DEFAULT false;
ALTER TABLE billing.plans ADD CONSTRAINT plans_per_person_check CHECK (NOT per_person OR (seats > 0 AND price_minor % seats = 0));
UPDATE billing.plans SET per_person = true WHERE key = 'team';

-- How many people a workspace pays for, on a plan sold per person. NULL: the plan's own seats.
ALTER TABLE billing.subscriptions ADD COLUMN people integer CHECK (people > 0);
