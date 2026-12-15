package crm

import (
	"bytes"
	"context"
	"encoding/csv"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

// The ZIP centres are the desktop engine's own file; the two copies must not drift apart.
func TestZipCentresAreTheEnginesFile(t *testing.T) {
	engine, err := os.ReadFile("../../engines/skip-engine/callerwhale_service/data/zip_centres.csv")
	if err != nil {
		t.Skipf("the engine's file is not in this checkout: %v", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(engine, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(zipCentresFile, []byte("\r\n"), []byte("\n"))) {
		t.Fatal("places/zip_centres.csv differs from engines/skip-engine/callerwhale_service/data/zip_centres.csv: copy it again")
	}
	if len(zipCentres()) < 30000 {
		t.Fatalf("only %d ZIP centres were read", len(zipCentres()))
	}
}

func TestAZipIsPlacedOnlyInItsOwnState(t *testing.T) {
	for _, z := range []string{"78701", "78701-1234", "787011234", "78701.0"} {
		if normalZip(z) != "78701" {
			t.Fatalf("normalZip(%q) = %q", z, normalZip(z))
		}
	}
	if normalZip("601") != "00601" || normalZip("Austin") != "" {
		t.Fatal("a ZIP that lost its leading zeros, or a word, was read wrongly")
	}
	if c, ok := zipPlace("78701", "TX", ""); !ok || c.lat < 30 || c.lat > 31 {
		t.Fatalf("Austin's ZIP was not placed in Texas: %v %v", c, ok)
	}
	if _, ok := zipPlace("78701", "Texas", "USA"); !ok {
		t.Fatal("a state written out in full stopped the ZIP place")
	}
	for _, wrong := range [][3]string{{"78701", "FL", ""}, {"78701", "TX", "Canada"}, {"00000", "", ""}, {"", "TX", ""}} {
		if _, ok := zipPlace(wrong[0], wrong[1], wrong[2]); ok {
			t.Fatalf("placed %v", wrong)
		}
	}
}

func TestOnlyAFullUSAddressIsSentToTheCensus(t *testing.T) {
	if a, ok := lookupAddress("  12  Oak St ", "", "Austin", "tx", "78701-1234", ""); !ok || a != (censusAddress{"12 Oak St", "Austin", "TX", "78701"}) {
		t.Fatalf("%+v %v", a, ok)
	}
	if _, ok := lookupAddress("12 Oak St", "", "Austin", "TX", "", ""); !ok {
		t.Fatal("a street, city and state without a ZIP is enough")
	}
	for _, no := range [][5]string{{"", "Austin", "TX", "78701", ""}, {"Address not supplied", "", "", "78701", ""}, {"12 Oak St", "Austin", "", "", ""}, {"12 Oak St", "", "", "78701", "UK"}} {
		if _, ok := lookupAddress(no[0], "", no[1], no[2], no[3], no[4]); ok {
			t.Fatalf("looked up %v", no)
		}
	}
}

// The geocoder gets a multipart form with the benchmark and a CSV of id, street, city, state, ZIP; only a match in the same state and
// ZIP is kept.
func TestTheCensusAnswerIsKeptOnlyWhereItMatchesTheAddress(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.FormValue("benchmark") != censusBenchmark {
			t.Errorf("benchmark %q", r.FormValue("benchmark"))
		}
		file, _, err := r.FormFile("addressFile")
		if err != nil {
			t.Error(err)
			return
		}
		body, _ := io.ReadAll(file)
		rows, _ := csv.NewReader(bytes.NewReader(body)).ReadAll()
		if len(rows) != 4 {
			t.Errorf("sent %d rows: %s", len(rows), body)
		}
		for _, row := range rows {
			if len(row) != 5 || strings.Contains(strings.Join(row, " "), "Pat") {
				t.Errorf("sent %v", row)
			}
		}
		_, _ = io.WriteString(w, `"0","12 Oak St, Austin, TX, 78701","Match","Exact","12 OAK ST, AUSTIN, TX, 78701","-97.7431,30.2672","1","L"
"1","9 Elm St, Austin, TX, 78702","No_Match"
"2","5 Pine Rd, Austin, TX, 78703","Match","Non_Exact","5 PINE RD, ROUND ROCK, TX, 78664","-97.6789,30.5083","2","R"
"3","7 Bay St, Tampa, FL, 33602","Tie","","","","",""
`)
	}))
	defer srv.Close()
	was := censusBatchURL
	censusBatchURL = srv.URL
	defer func() { censusBatchURL = was }()
	sent := map[string]censusAddress{
		"0": {"12 Oak St", "Austin", "TX", "78701"}, "1": {"9 Elm St", "Austin", "TX", "78702"},
		"2": {"5 Pine Rd", "Austin", "TX", "78703"}, "3": {"7 Bay St", "Tampa", "FL", "33602"},
	}
	found, err := geocode(context.Background(), sent)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found["0"] != [2]float64{30.2672, -97.7431} || calls.Load() != 1 {
		t.Fatalf("found %v in %d calls", found, calls.Load())
	}
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) })
	if _, err := geocode(context.Background(), sent); err == nil {
		t.Fatal("a failed request was taken as no matches")
	}
}

// End to end on the database: a property waiting is placed at its ZIP's centre, then exactly; supplied coordinates are untouched; a
// changed address drops its found place and is looked up again; another agency's properties are not changed in the wrong scope.
func TestPropertiesArePlacedOnTheMap(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	e.call(alice, orgA, "GET", "/sync/snapshot?limit=1", nil)
	e.call(carol, orgB, "GET", "/sync/snapshot?limit=1", nil)
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		file, _, _ := r.FormFile("addressFile")
		body, _ := io.ReadAll(file)
		rows, _ := csv.NewReader(bytes.NewReader(body)).ReadAll()
		for _, row := range rows {
			if row[1] == "12 Oak St" {
				_, _ = io.WriteString(w, `"`+row[0]+`","x","Match","Exact","12 OAK ST, AUSTIN, TX, 78701","-97.7431,30.2672","1","L"`+"\n")
			}
		}
	}))
	defer srv.Close()
	was := censusBatchURL
	censusBatchURL = srv.URL
	defer func() { censusBatchURL = was }()

	add := func(org, address, zip string, lat, lng any) string {
		var id string
		if err := e.admin.QueryRow(ctx, `INSERT INTO crm.properties (org_id, address, city, region, postal_code, latitude, longitude, location_source)
			VALUES ($1, $2, 'Austin', 'TX', $3, $4, $5, CASE WHEN $4::float8 IS NULL THEN 'none' ELSE 'supplied' END) RETURNING id::text`, org, address, zip, lat, lng).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	exact, zipOnly, supplied, other := add(orgA, "12 Oak St", "78701", nil, nil), add(orgA, "9 Elm St", "78702", nil, nil), add(orgA, "1 Main St", "78701", 30.1, -97.1), add(orgB, "4 Ash St", "78701", nil, nil)
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name, property_id) VALUES ($1, 'Pat Owner', $2)`, orgA, exact); err != nil {
		t.Fatal(err)
	}
	place := func(id string) (src string, lat *float64, tried bool) {
		if err := e.admin.QueryRow(ctx, `SELECT location_source, latitude, place_tried_at IS NOT NULL FROM crm.properties WHERE id = $1`, id).Scan(&src, &lat, &tried); err != nil {
			t.Fatal(err)
		}
		return
	}
	if _, _, tried := place(supplied); !tried {
		t.Fatal("a property with supplied coordinates waits for a lookup")
	}
	var logged int
	_ = e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.change_log`).Scan(&logged)

	if err := e.s.findPlaces(ctx); err != nil {
		t.Fatal(err)
	}
	if src, lat, tried := place(exact); src != "geocoded" || lat == nil || *lat != 30.2672 || !tried {
		t.Fatalf("the matched address: %s %v %v", src, lat, tried)
	}
	if src, lat, tried := place(zipOnly); src != "approximate" || lat == nil || !tried {
		t.Fatalf("the unmatched address stays at its ZIP's centre: %s %v %v", src, lat, tried)
	}
	if src, lat, _ := place(supplied); src != "supplied" || *lat != 30.1 {
		t.Fatalf("supplied coordinates were changed: %s %v", src, *lat)
	}
	if src, _, tried := place(other); src != "approximate" || !tried {
		t.Fatalf("the other agency's property: %s %v", src, tried)
	}
	var after int
	_ = e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.change_log WHERE entity = 'lead' AND op = 'upsert'`).Scan(&after)
	if after <= logged {
		t.Fatal("a lead whose property was placed was not announced")
	}
	n := asked.Load()
	if err := e.s.findPlaces(ctx); err != nil || asked.Load() != n {
		t.Fatalf("a second run asked the Census again (%d calls): %v", asked.Load()-n, err)
	}

	if _, err := e.admin.Exec(ctx, `UPDATE crm.properties SET address = '14 Oak St' WHERE id = $1`, exact); err != nil {
		t.Fatal(err)
	}
	if src, lat, tried := place(exact); src != "none" || lat != nil || tried {
		t.Fatalf("a changed address kept the old place: %s %v %v", src, lat, tried)
	}
	if err := e.s.findPlaces(ctx); err != nil {
		t.Fatal(err)
	}
	if src, _, tried := place(exact); src != "approximate" || !tried {
		t.Fatalf("the changed address was not looked up again: %s %v", src, tried)
	}
}
