-- CRM-41 review: each QA review keeps the scorecard's items as they were when the call was scored, so changing a scorecard later
-- never changes what an old review says. Reviews made before this have none and show the scorecard as it is now.
ALTER TABLE qa_reviews ADD COLUMN items jsonb;
