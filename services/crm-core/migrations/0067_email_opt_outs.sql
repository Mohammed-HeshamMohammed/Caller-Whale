-- CRM-10 review: staff see each agency's opt-out rate beside its complaint rate (D269). Opt-outs are the unsubscribe link's, counted
-- over the same window as bounces and complaints.
ALTER TABLE email_standing ADD COLUMN opt_outs int NOT NULL DEFAULT 0;
