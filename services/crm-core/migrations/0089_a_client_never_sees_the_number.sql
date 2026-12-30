-- "What agents see of the phone number" (0088) is about the agency's own people. A client's person, or a partner, who is shown a lead never
-- gets its whole number (D163), also when agents do.
CREATE OR REPLACE FUNCTION crm.cw_phone_for(phone text, team uuid, show_number boolean) RETURNS text LANGUAGE sql STABLE AS $$
  SELECT CASE WHEN current_setting('cw.mask_phones', true) = 'on' AND coalesce(phone, '') <> ''
      AND (crm.cw_external() OR NOT coalesce(show_number, team = ANY(nullif(current_setting('cw.full_team_ids', true), '')::uuid[]), false))
    THEN '••• ' || right(regexp_replace(phone, '\D', '', 'g'), 4) ELSE phone END
$$;
