-- Whoever uploads a list or gives leads to people says whether agents see those leads' whole numbers (D449): shown, hidden, or (null) as
-- the owner set the team (team_settings.full_numbers, 0038). A run or an import keeps the choice it was started with, for the worker.
ALTER TABLE leads ADD COLUMN show_number boolean;
ALTER TABLE assignment_runs ADD COLUMN show_number boolean;
ALTER TABLE importing.jobs ADD COLUMN show_number boolean;

-- As cw_phone_for(phone, team), with the lead's own choice before its team's. The one with two values stays for copies of the service
-- that still run while this one starts.
CREATE FUNCTION crm.cw_phone_for(phone text, team uuid, show_number boolean) RETURNS text LANGUAGE sql STABLE AS $$
  SELECT CASE WHEN current_setting('cw.mask_phones', true) = 'on' AND coalesce(phone, '') <> ''
      AND NOT coalesce(show_number, team = ANY(nullif(current_setting('cw.full_team_ids', true), '')::uuid[]), false)
    THEN '••• ' || right(regexp_replace(phone, '\D', '', 'g'), 4) ELSE phone END
$$;
