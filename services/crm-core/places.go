package crm

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Where each property is on the map (crm-places, 0074). Two free sources, both from the US Census Bureau, as in the desktop engine
// (engines/skip-engine/callerwhale_service/geo.py):
//
//   - The centre of the property's ZIP code, from the file places/zip_centres.csv (the engine's own copy; a test keeps the two the
//     same). It needs no connection, so a list shows on the map, by area, as soon as it is imported.
//   - The exact address, from the Bureau's public batch geocoder, 1,000 addresses a request. Only street, city, state and ZIP are sent,
//     never names, phones or emails. An answer is kept only when the geocoder matched the address in the same state and ZIP.
//
// Each property is looked up once (place_tried_at); a changed address is looked up again (the trigger in 0074). Supplied
// coordinates are never touched. Each place found is announced like any change to the lead, so the apps redraw their maps.

//go:embed places/zip_centres.csv
var zipCentresFile []byte

type zipCentre struct {
	lat, lng float64
	states   []string
}

var zipCentres = sync.OnceValue(func() map[string]zipCentre {
	rows, err := csv.NewReader(bytes.NewReader(zipCentresFile)).ReadAll()
	if err != nil {
		panic(fmt.Sprintf("places/zip_centres.csv: %v", err))
	}
	centres := make(map[string]zipCentre, len(rows))
	for _, row := range rows {
		lat, err1 := strconv.ParseFloat(row[1], 64)
		lng, err2 := strconv.ParseFloat(row[2], 64)
		if len(row) == 4 && err1 == nil && err2 == nil {
			centres[row[0]] = zipCentre{lat, lng, strings.Split(row[3], "|")}
		}
	}
	return centres
})

var (
	zipShort = regexp.MustCompile(`^(\d{3,5})(?:\.0+)?(?:-\d{4})?$`)
	zipLong  = regexp.MustCompile(`^(\d{5})\d{4}$`)
)

// normalZip is the five-digit ZIP in a value, or "": a ZIP+4 loses its last four, and a ZIP a spreadsheet stripped of its leading zeros
// gets them back (the engine's normal_zip).
func normalZip(value string) string {
	value = strings.TrimSpace(value)
	if m := zipShort.FindStringSubmatch(value); m != nil {
		return strings.Repeat("0", 5-len(m[1])) + m[1]
	}
	if m := zipLong.FindStringSubmatch(value); m != nil {
		return m[1]
	}
	return ""
}

// usCountry: the Census Bureau knows only the United States (and Puerto Rico); a property of another country is not looked up.
func usCountry(country string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(country, ".", ""))) {
	case "", "us", "usa", "united states", "united states of america", "pr", "puerto rico":
		return true
	}
	return false
}

// zipPlace is the centre of a property's ZIP code, when the file knows it and the property's state, if it names one, is among the ZIP's.
func zipPlace(zip, region, country string) (zipCentre, bool) {
	if !usCountry(country) {
		return zipCentre{}, false
	}
	centre, ok := zipCentres()[normalZip(zip)]
	if !ok {
		return zipCentre{}, false
	}
	state := strings.ToUpper(strings.TrimSpace(region))
	if len(state) == 2 {
		for _, s := range centre.states {
			if s == state {
				return centre, true
			}
		}
		return zipCentre{}, false
	}
	return centre, true
}

// censusAddress is what is sent for one property: street, city, state and ZIP. ok is false when there is not enough to look up.
type censusAddress struct{ street, city, state, zip string }

func lookupAddress(address, unit, city, region, zip, country string) (censusAddress, bool) {
	clean := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	a := censusAddress{street: clean(address), city: clean(city), state: strings.ToUpper(clean(region)), zip: normalZip(zip)}
	if a.street == "" || strings.EqualFold(a.street, "Address not supplied") || !usCountry(country) || (a.zip == "" && (a.city == "" || a.state == "")) {
		return a, false
	}
	return a, true
}

const (
	censusBenchmark = "Public_AR_Current"
	censusBatch     = 1000 // the geocoder takes up to 10,000; smaller requests answer sooner and lose less when one fails
	placesBudget    = 10 * time.Minute
)

// censusBatchURL is the Census Bureau's batch geocoder; tests point it at their own server.
var censusBatchURL = "https://geocoding.geo.census.gov/geocoder/locations/addressbatch"

var censusClient = &http.Client{Timeout: 5 * time.Minute}

// geocode sends one batch (key -> address) and answers the places found, by key: [lat, lng].
func geocode(ctx context.Context, batch map[string]censusAddress) (map[string][2]float64, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("benchmark", censusBenchmark)
	file, err := form.CreateFormFile("addressFile", "addresses.csv")
	if err != nil {
		return nil, err
	}
	rows := csv.NewWriter(file)
	for key, a := range batch {
		_ = rows.Write([]string{key, a.street, a.city, a.state, a.zip})
	}
	rows.Flush()
	if err = form.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, censusBatchURL, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := censusClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the Census geocoder answered HTTP %d", res.StatusCode)
	}
	answer, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	return readCensusAnswer(answer, batch), nil
}

// readCensusAnswer keeps a place only when the geocoder matched the address in the same state and ZIP as were sent (the engine's
// _read_answer). Its lines: id, address sent, Match | No_Match | Tie, Exact | Non_Exact, address matched, "lng,lat", line id, side.
func readCensusAnswer(answer []byte, sent map[string]censusAddress) map[string][2]float64 {
	found := map[string][2]float64{}
	r := csv.NewReader(bytes.NewReader(answer))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	for {
		line, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			continue
		}
		a, ok := sent[strings.TrimSpace(line[0])]
		if !ok || len(line) < 6 || line[2] != "Match" {
			continue
		}
		matched := strings.Split(line[4], ",")
		for i := range matched {
			matched[i] = strings.TrimSpace(matched[i])
		}
		if len(matched) < 4 || (a.state != "" && !strings.EqualFold(matched[len(matched)-2], a.state)) || (a.zip != "" && matched[len(matched)-1] != a.zip) {
			continue
		}
		point := strings.Split(line[5], ",")
		if len(point) != 2 {
			continue
		}
		lng, err1 := strconv.ParseFloat(strings.TrimSpace(point[0]), 64)
		lat, err2 := strconv.ParseFloat(strings.TrimSpace(point[1]), 64)
		if err1 != nil || err2 != nil || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
			continue
		}
		found[strings.TrimSpace(line[0])] = [2]float64{lat, lng}
	}
	return found
}

type waitingPlace struct {
	id                                        string
	version                                   int32
	address, unit, city, region, zip, country string
	approximate                               bool
}

// findPlaces is the timed task find_places (crm-places): one agency at a time, it places every waiting property at its ZIP's centre,
// then looks the addresses up, 1,000 a request, for up to placesBudget. What is left waits for the next run.
func (s *server) findPlaces(ctx context.Context) error {
	started := time.Now()
	for time.Since(started) < placesBudget {
		org, err := s.orgWithPlacesWaiting(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		waiting, err := s.waitingPlaces(ctx, org, censusBatch)
		if err != nil || len(waiting) == 0 {
			return err
		}
		if err = s.placeByZip(ctx, org, waiting); err != nil {
			return err
		}
		batch := map[string]censusAddress{}
		for i, w := range waiting {
			if a, ok := lookupAddress(w.address, w.unit, w.city, w.region, w.zip, w.country); ok {
				batch[strconv.Itoa(i)] = a
			}
		}
		found := map[string][2]float64{}
		if len(batch) > 0 {
			if found, err = geocode(ctx, batch); err != nil {
				return err // nothing is marked tried: the whole batch is asked again next run
			}
		}
		exact := map[int][2]float64{}
		for key, point := range found {
			i, _ := strconv.Atoi(key)
			exact[i] = point
		}
		n, err := s.savePlaces(ctx, org, waiting, exact)
		if err != nil {
			return err
		}
		log.Printf("INFO places: looked up %d addresses of workspace %s, %d found", len(waiting), org, n)
	}
	return nil
}

// orgWithPlacesWaiting is an agency with a property still to look up (read across agencies, as fillAddressKeys does).
func (s *server) orgWithPlacesWaiting(ctx context.Context) (string, error) {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT set_config('cw.matching', 'on', true)`); err != nil {
		return "", err
	}
	var org string
	err = tx.QueryRow(ctx, `SELECT org_id::text FROM properties WHERE place_tried_at IS NULL LIMIT 1`).Scan(&org)
	return org, err
}

func (s *server) waitingPlaces(ctx context.Context, org string, limit int) ([]waitingPlace, error) {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id::text, version, address, unit, city, region, postal_code, country, location_source = 'approximate'
		FROM properties WHERE org_id = cw_org() AND place_tried_at IS NULL ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (waitingPlace, error) {
		var w waitingPlace
		err := row.Scan(&w.id, &w.version, &w.address, &w.unit, &w.city, &w.region, &w.zip, &w.country, &w.approximate)
		return w, err
	})
}

// placeByZip puts the waiting properties that have no place yet at their ZIP's centre, so the map shows them before the lookup ends.
func (s *server) placeByZip(ctx context.Context, org string, waiting []waitingPlace) error {
	var ids []string
	var versions []int32
	var lats, lngs []float64
	for i, w := range waiting {
		if w.approximate {
			continue
		}
		if c, ok := zipPlace(w.zip, w.region, w.country); ok {
			ids, versions, lats, lngs = append(ids, w.id), append(versions, w.version), append(lats, c.lat), append(lngs, c.lng)
			waiting[i].approximate = true
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return s.writePlaces(ctx, org, `UPDATE properties p SET latitude = u.lat, longitude = u.lng, location_source = 'approximate', version = p.version + 1
		FROM unnest($1::uuid[], $2::int[], $3::float8[], $4::float8[]) AS u(id, version, lat, lng)
		WHERE p.id = u.id AND p.version = u.version AND p.org_id = cw_org() AND p.location_source = 'none' RETURNING p.id`, ids, versions, lats, lngs)
}

// savePlaces marks the batch looked up and keeps the exact places found. A property whose address changed meanwhile (its version
// moved on) is left for the next run. It answers how many exact places were kept.
func (s *server) savePlaces(ctx context.Context, org string, waiting []waitingPlace, exact map[int][2]float64) (int, error) {
	var ids, addresses, cities, regions, zips []string
	var lats, lngs []*float64
	for i, w := range waiting {
		ids, addresses, cities, regions, zips = append(ids, w.id), append(addresses, w.address), append(cities, w.city), append(regions, w.region), append(zips, w.zip)
		if p, ok := exact[i]; ok {
			lats, lngs = append(lats, &p[0]), append(lngs, &p[1])
		} else {
			lats, lngs = append(lats, nil), append(lngs, nil)
		}
	}
	// placeByZip moved the version of the properties it placed; the address is what must not have changed (a changed one is looked up
	// again, 0074's trigger), so it is compared instead.
	err := s.writePlaces(ctx, org, `UPDATE properties p SET place_tried_at = now(),
			latitude = coalesce(u.lat, p.latitude), longitude = coalesce(u.lng, p.longitude),
			location_source = CASE WHEN u.lat IS NULL THEN p.location_source ELSE 'geocoded' END, version = p.version + 1
		FROM unnest($1::uuid[], $2::float8[], $3::float8[], $4::text[], $5::text[], $6::text[], $7::text[]) AS u(id, lat, lng, address, city, region, zip)
		WHERE p.id = u.id AND p.org_id = cw_org() AND p.place_tried_at IS NULL AND p.location_source IN ('none', 'approximate')
			AND (p.address, p.city, p.region, p.postal_code) = (u.address, u.city, u.region, u.zip)
		RETURNING CASE WHEN u.lat IS NULL THEN NULL ELSE p.id END`, ids, lats, lngs, addresses, cities, regions, zips)
	return len(exact), err
}

// writePlaces runs one update in the agency's own scope and announces the leads of the properties it changed.
func (s *server) writePlaces(ctx context.Context, org, sql string, args ...any) error {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `CREATE TEMP TABLE IF NOT EXISTS _placed (id uuid) ON COMMIT DROP`); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `WITH changed AS (`+sql+`) INSERT INTO _placed SELECT * FROM changed`, args...); err != nil {
		return err
	}
	var leads int
	if err = tx.QueryRow(ctx, `WITH logged AS (
			INSERT INTO change_log (org_id, entity, entity_id, lead_id, op)
			SELECT cw_org(), 'lead', l.id, l.id, 'upsert' FROM leads l JOIN _placed p ON p.id = l.property_id WHERE l.org_id = cw_org() RETURNING 1
		) SELECT count(*) FROM logged`).Scan(&leads); err != nil {
		return err
	}
	if leads > 0 {
		if _, err = tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'places.found', 'entity', 'lead', 'seq', 0)::text)`); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
