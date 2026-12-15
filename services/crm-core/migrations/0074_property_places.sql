-- Where each property is on the map, found on the server (crm-places): a property with an address but no coordinates is placed at its
-- ZIP code's centre at once (location_source 'approximate'), then looked up by the US Census Bureau's geocoder ('geocoded').
-- place_tried_at is when the exact lookup was done, found or not; NULL means it is still to do. Supplied coordinates are never touched.
ALTER TABLE properties ADD COLUMN IF NOT EXISTS place_tried_at timestamptz;
-- Properties that already have coordinates, or no address at all, need no lookup.
UPDATE properties SET place_tried_at = now()
  WHERE place_tried_at IS NULL AND (location_source <> 'none' OR (btrim(address) = '' AND btrim(postal_code) = ''));
CREATE INDEX IF NOT EXISTS properties_place_waiting ON properties (org_id) WHERE place_tried_at IS NULL;

-- A changed address is looked up again, and a place found for the old address is dropped, unless coordinates came with the change.
CREATE OR REPLACE FUNCTION crm.forget_found_place() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF (NEW.address, NEW.city, NEW.region, NEW.postal_code, NEW.country) IS DISTINCT FROM (OLD.address, OLD.city, OLD.region, OLD.postal_code, OLD.country)
     AND NEW.location_source IN ('approximate', 'geocoded') AND (NEW.latitude, NEW.longitude) IS NOT DISTINCT FROM (OLD.latitude, OLD.longitude) THEN
    NEW.latitude := NULL;
    NEW.longitude := NULL;
    NEW.location_source := 'none';
  END IF;
  IF (NEW.address, NEW.city, NEW.region, NEW.postal_code, NEW.country) IS DISTINCT FROM (OLD.address, OLD.city, OLD.region, OLD.postal_code, OLD.country) THEN
    NEW.place_tried_at := CASE WHEN NEW.location_source = 'none' THEN NULL ELSE now() END;
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER properties_forget_place BEFORE UPDATE OF address, city, region, postal_code, country ON properties
  FOR EACH ROW EXECUTE FUNCTION crm.forget_found_place();

-- A new property with coordinates needs no lookup.
CREATE OR REPLACE FUNCTION crm.place_supplied() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.location_source <> 'none' OR (btrim(NEW.address) = '' AND btrim(NEW.postal_code) = '') THEN
    NEW.place_tried_at := coalesce(NEW.place_tried_at, now());
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER properties_place_supplied BEFORE INSERT ON properties FOR EACH ROW EXECUTE FUNCTION crm.place_supplied();
