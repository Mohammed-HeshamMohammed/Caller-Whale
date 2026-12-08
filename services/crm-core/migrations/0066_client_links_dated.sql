-- When each client link was made (CRM-06 review): authz says when a person's membership began, and a link from before it is from
-- an earlier time in the agency (they were removed and invited back), so crm-core drops it before it shows them a client's leads.
-- Links from before this column count as made now, which keeps them for memberships that began before authz kept the date.
ALTER TABLE client_members ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
