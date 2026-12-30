package crm

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// The leads map over every lead the person sees, found the way the Leads page's list finds them (leadSearch): a device holds only some of
// a big workspace's leads, so the map asks for what is in its view, already grouped into what fits on a screen.

const (
	mapGroups     = 2000 // the most groups one view gets: far more than its cells (64 pixels each) on any screen
	mapPins       = 600  // leads standing alone that are sent with their details; the others are groups of one, which open when zoomed in
	mapUngroupAt  = 16   // from this zoom only leads on the very same spot are grouped (UNGROUP_AT in apps/crm/src/leadsMap.ts)
	mapRows       = 50   // leads of the view listed beside the map, unless more are asked for
	mapMostRows   = 500
	mapLeadPlaced = `p.latitude IS NOT NULL AND p.location_source <> 'none'`
	// Leads and their places. The workspace and what a placed property is are named so that the index properties_map (db.go) answers it.
	mapPlaces = ` JOIN properties p ON p.id = l.property_id AND p.org_id = cw_org() AND ` + mapLeadPlaced + ` WHERE `
)

type mapBox [2][2]float64 // [[south, west], [north, east]], as the map takes it

// leadsMap is GET /api/v1/leads/map with the search's own filters (q, stage, assignee, team, project). Alone it tells how many leads there
// are, how many have a place and how many an exact one, and the box around them. With zoom, south, west, north and east it answers what is
// in that view: the groups, the leads standing alone (pins), and the newest `rows` leads in it.
func (s *server) leadsMap(q *req) error {
	where, args, _, err := leadSearch(q)
	if err != nil {
		return err
	}
	query := q.r.URL.Query()
	ctx := q.r.Context()
	if query.Get("zoom") == "" {
		tx, err := s.st.begin(ctx, q.sc)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		if err = roomToSearch(ctx, tx); err != nil {
			return err
		}
		var total, placed, exact int64
		var south, west, north, east *float64
		if err = tx.QueryRow(ctx, `SELECT count(*), count(p.id), count(p.id) FILTER (WHERE p.location_source <> 'approximate'),
			min(p.latitude), min(p.longitude), max(p.latitude), max(p.longitude) FROM leads l LEFT`+mapPlaces+where, args...).
			Scan(&total, &placed, &exact, &south, &west, &north, &east); err != nil {
			return err
		}
		answer := map[string]any{"total": total, "placed": placed, "exact": exact}
		if south != nil {
			answer["box"] = mapBox{{*south, *west}, {*north, *east}}
		}
		writeJSON(q.w, http.StatusOK, answer)
		return nil
	}

	zoom, err := strconv.Atoi(query.Get("zoom"))
	if err != nil || zoom < 0 || zoom > 22 {
		return bad("zoom is a number from 0 to 22.")
	}
	var edges [4]float64
	for i, key := range []string{"south", "west", "north", "east"} {
		if edges[i], err = strconv.ParseFloat(query.Get(key), 64); err != nil || math.IsNaN(edges[i]) || math.Abs(edges[i]) > 180 {
			return bad("south, west, north and east are the view's edges, in degrees.")
		}
	}
	rows, _ := strconv.Atoi(query.Get("rows"))
	if rows < 1 {
		rows = mapRows
	}
	rows = min(rows, mapMostRows)

	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = roomToSearch(ctx, tx); err != nil {
		return err
	}
	n := len(args)
	at := func(i int) string { return "$" + strconv.Itoa(n+i) }
	inView := ` FROM leads l` + mapPlaces + where +
		` AND p.latitude BETWEEN ` + at(1) + ` AND ` + at(3) + ` AND p.longitude BETWEEN ` + at(2) + ` AND ` + at(4)
	args = append(args, edges[0], edges[1], edges[2], edges[3])

	// The cell of the map's own grid (Web Mercator, 256 pixels a tile, 64 a cell) a place falls in; close up, the place itself.
	cellX, cellY := `round(p.latitude::numeric, 6)::float8`, `round(p.longitude::numeric, 6)::float8`
	grouped := args
	if zoom < mapUngroupAt {
		grouped = append(grouped, math.Exp2(float64(zoom+2)))
		cellX = `floor((p.longitude + 180) / 360 * ` + at(5) + `::float8)`
		lat := `radians(greatest(-85.05, least(85.05, p.latitude)))`
		cellY = `floor((1 - ln(tan(` + lat + `) + 1 / cos(` + lat + `)) / pi()) / 2 * ` + at(5) + `::float8)`
	}
	type group struct {
		Lat   float64 `json:"lat"`
		Lng   float64 `json:"lng"`
		N     int64   `json:"n"`
		Exact bool    `json:"exact"` // at least one is at its own address
		Box   mapBox  `json:"box"`
	}
	groups, alone, here := []group{}, []string{}, int64(0)
	found, err := tx.Query(ctx, `SELECT avg(p.latitude), avg(p.longitude), count(*), bool_or(p.location_source <> 'approximate'),
		min(p.latitude), min(p.longitude), max(p.latitude), max(p.longitude), min(l.id::text), sum(count(*)) OVER ()
		`+inView+` GROUP BY `+cellX+`, `+cellY+` ORDER BY count(*) DESC, min(l.id::text) LIMIT `+strconv.Itoa(mapGroups), grouped...)
	if err != nil {
		return err
	}
	for found.Next() {
		var g group
		var one string
		if err = found.Scan(&g.Lat, &g.Lng, &g.N, &g.Exact, &g.Box[0][0], &g.Box[0][1], &g.Box[1][0], &g.Box[1][1], &one, &here); err != nil {
			found.Close()
			return err
		}
		if g.N == 1 && len(alone) < mapPins {
			alone = append(alone, one)
			continue
		}
		groups = append(groups, g)
	}
	found.Close()
	if err = found.Err(); err != nil {
		return err
	}

	// What a pin and its card show, and no phone number or email: those come with the lead itself, when it is opened or listed.
	pins, err := s.mapLeads(q, tx, `SELECT jsonb_build_object('id', l.id, 'name', l.name, 'stage', l.stage, 'verdict', l.verdict, 'do_not_call', l.do_not_call, 'value_amount', l.value_amount,
		'property', jsonb_build_object('address', p.address, 'unit', p.unit, 'city', p.city, 'region', p.region, 'postal_code', p.postal_code, 'latitude', p.latitude, 'longitude', p.longitude,
			'location_source', p.location_source, 'details', jsonb_strip_nulls(jsonb_build_object('beds', p.details->'beds', 'baths', p.details->'baths', 'area', p.details->'area', 'units', p.details->'units', 'year_built', p.details->'year_built'))))
		FROM leads l JOIN properties p ON p.id = l.property_id WHERE l.id = ANY($1::uuid[])`, alone)
	if err != nil {
		return err
	}
	listed, err := s.mapLeads(q, tx, `SELECT to_jsonb(l) || jsonb_build_object('property', to_jsonb(p)) || `+readOnly(q.sc, "l")+` || `+leadTagsColumn("l")+inView+
		` ORDER BY l.created_at DESC, l.id DESC LIMIT `+at(5), append(args, rows)...)
	if err != nil {
		return err
	}
	ids := make([]string, len(listed))
	for i, raw := range listed {
		var lead struct {
			ID string `json:"id"`
		}
		if err = json.Unmarshal(raw, &lead); err != nil {
			return err
		}
		ids[i] = lead.ID
	}
	s.noteAccess(q, "", (len(listed)+19)/20) // as paging through the list counts (D164)
	writeJSON(q.w, http.StatusOK, map[string]any{"total": here, "sent": len(listed), "groups": groups, "pins": pins, "listed": ids, "records": map[string]any{"leads": listed}})
	return nil
}

// mapLeads reads leads as this person may see them.
func (s *server) mapLeads(q *req, tx pgx.Tx, sql string, args ...any) ([]json.RawMessage, error) {
	leads, err := queryJSON(q.r.Context(), tx, sql, args...)
	for i := 0; err == nil && i < len(leads); i++ {
		leads[i], err = redactRaw(leads[i], q.sc)
	}
	return leads, err
}
