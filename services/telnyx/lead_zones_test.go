package telnyx

import (
	"strings"
	"testing"
	"time"
)

func TestEachAreaCodeHasOneListing(t *testing.T) {
	seen := map[string]string{}
	for zone, codes := range zoneAreaCodes {
		for _, code := range strings.Fields(codes) {
			if strings.HasSuffix(code, "x") {
				continue
			}
			if len(code) != 3 {
				t.Fatalf("%q in %s is not an area code", code, zone)
			}
			if other, ok := seen[code]; ok && splitAreaCodes[code] == nil {
				t.Fatalf("%s is in %s and %s", code, other, zone)
			}
			seen[code] = zone
		}
	}
}

func TestALeadsHoursAreTheirOwn(t *testing.T) {
	zoneOf := func(phone string) string {
		zones := leadZones(phone)
		names := []string{}
		for _, z := range zones {
			names = append(names, z.String())
		}
		return strings.Join(names, ",")
	}
	for phone, want := range map[string]string{
		"(212) 555-0100": "America/New_York", "+1 312 555 0100": "America/Chicago", "7205550100": "America/Denver",
		"+16025550100": "America/Phoenix", "4155550100": "America/Los_Angeles", "8085550100": "Pacific/Honolulu",
		"+15415550100": "America/Los_Angeles,America/Denver", "+442071234567": "", "1234": "",
	} {
		if got := zoneOf(phone); got != want {
			t.Errorf("%s: %q, want %q", phone, got, want)
		}
	}
	// 8:30 in New York is 7:30 in Chicago: a New York lead may be called, a Chicago one not yet, and a Florida panhandle number
	// (both zones) not either.
	at := time.Date(2026, 12, 1, 13, 30, 0, 0, time.UTC)
	if !insideHours(at, leadZones("2125550100"), "", 8, 21) || insideHours(at, leadZones("3125550100"), "", 8, 21) || insideHours(at, leadZones("8505550100"), "", 8, 21) {
		t.Fatal("hours in the lead's own zones")
	}
	next := nextInsideHours(at, leadZones("8505550100"), "", 8, 21)
	if next.In(leadZones("3125550100")[0]).Hour() != 8 {
		t.Fatalf("the next moment for a two-zone number: %v", next)
	}
}

// TEL-07 review: Canadian numbers are called by default, so their hours are their own too, not the agency's. 8:00 in New York
// is 5:00 in Vancouver.
func TestACanadianLeadsHoursAreTheirOwn(t *testing.T) {
	at := time.Date(2026, 12, 1, 13, 30, 0, 0, time.UTC) // 8:30 in Toronto and New York
	for phone, inside := range map[string]bool{
		"+14165550100": false, // Toronto: 8:30 is before Canada's 9:00
		"+16045550100": false, // Vancouver: 5:30
		"+14035550100": false, // Calgary: 6:30
		"+13065550100": false, // Regina: 7:30
		"+19025550100": true,  // Halifax: 9:30
		"+12125550100": true,  // New York: 8:30 is inside the US hours
		"+17785550100": false, // British Columbia
		"+18675550100": false, // the territories: Whitehorse is 6:30
	} {
		zones := leadZones(phone)
		if len(zones) == 0 && phone != "+12125550100" {
			t.Errorf("%s has no zone of its own", phone)
			continue
		}
		if insideHours(at, zones, "", 8, 21) != inside {
			t.Errorf("%s at 8:30 in Toronto: inside the hours is %v", phone, !inside)
		}
	}
	// The Navajo Nation keeps daylight time: on a summer evening at 20:30 in Phoenix it is 21:30 there.
	summer := time.Date(2026, 7, 1, 3, 30, 0, 0, time.UTC)
	if insideHours(summer, leadZones("+19285550100"), "", 8, 21) || !insideHours(summer, leadZones("+16025550100"), "", 8, 21) {
		t.Error("a 928 number on a summer evening")
	}
}

// Each region's own law: Canada calls 9:00 to 21:30 on weekdays and 10:00 to 18:00 at weekends, the US 8:00 to 21:00 every day.
func TestEachRegionKeepsItsOwnCallingHours(t *testing.T) {
	toronto, newYork := leadZones("+14165550100"), leadZones("+12125550100")
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 12, day, hour+5, minute, 0, 0, time.UTC) } // Toronto and New York time
	for _, c := range []struct {
		name   string
		t      time.Time
		zones  []*time.Location
		inside bool
	}{
		{"Toronto, Tuesday 8:30", at(1, 8, 30), toronto, false},
		{"Toronto, Tuesday 9:00", at(1, 9, 0), toronto, true},
		{"New York, Tuesday 8:30", at(1, 8, 30), newYork, true},
		{"Toronto, Saturday 9:30", at(5, 9, 30), toronto, false},
		{"Toronto, Saturday 10:00", at(5, 10, 0), toronto, true},
		{"Toronto, Saturday 17:59", at(5, 17, 59), toronto, true},
		{"Toronto, Saturday 18:00", at(5, 18, 0), toronto, false},
		{"New York, Saturday 18:30", at(5, 18, 30), newYork, true},
		{"Toronto, Sunday 20:00", at(6, 20, 0), toronto, false},
	} {
		if insideHours(c.t, c.zones, "", 8, 21) != c.inside {
			t.Errorf("%s: inside the hours is %v", c.name, !c.inside)
		}
	}
	// A text kept for Saturday evening in Toronto waits for Sunday 10:00.
	if next := nextInsideHours(at(5, 18, 30), toronto, "", 8, 21); !next.Equal(at(6, 10, 0)) {
		t.Errorf("the next time for Toronto after Saturday 18:30 is %v", next.In(toronto[0]))
	}
	// The agency's shorter hours still count inside the law's.
	if insideHours(at(1, 9, 30), toronto, "", 10, 21) {
		t.Error("Toronto at 9:30 with the agency's hours from 10:00")
	}
}

// A US state whose law is stricter than the federal hours keeps its own (stateHours).
func TestAStatesOwnCallingHoursCount(t *testing.T) {
	inside := func(phone string, day, hour, minute int) bool {
		zones := leadZones(phone)
		at := time.Date(2026, 12, day, hour, minute, 0, 0, zones[0]) // 2026-12-06 is a Sunday
		return insideHours(at, zones, leadState(phone), 8, 21)
	}
	for _, c := range []struct {
		name   string
		phone  string
		day    int
		hour   int
		minute int
		inside bool
	}{
		{"Miami, Tuesday 20:30", "+13055550100", 1, 20, 30, false},
		{"New York, Tuesday 20:30", "+12125550100", 1, 20, 30, true},
		{"Dallas, Tuesday 8:30", "+12145550100", 1, 8, 30, false},
		{"Dallas, Sunday 11:30", "+12145550100", 6, 11, 30, false},
		{"Dallas, Sunday 12:00", "+12145550100", 6, 12, 0, true},
		{"Chicago, Sunday 11:30", "+13125550100", 6, 11, 30, true},
		{"Birmingham, Sunday 14:00", "+12055550100", 6, 14, 0, false},
		{"Philadelphia, Sunday 13:00", "+12155550100", 6, 13, 0, false},
		{"Philadelphia, Sunday 13:30", "+12155550100", 6, 13, 30, true},
		{"Providence, Saturday 17:30", "+14015550100", 5, 17, 30, false},
		{"Louisville, Tuesday 9:30", "+15025550100", 1, 9, 30, false},
	} {
		if inside(c.phone, c.day, c.hour, c.minute) != c.inside {
			t.Errorf("%s: inside the hours is %v", c.name, !c.inside)
		}
	}
	// Alabama calls no one on Sundays: Saturday evening waits for Monday 8:00.
	zones := leadZones("+12055550100")
	sat := time.Date(2026, 12, 5, 20, 30, 0, 0, zones[0])
	if next := nextInsideHours(sat, zones, "AL", 8, 21); !next.Equal(time.Date(2026, 12, 7, 8, 0, 0, 0, zones[0])) {
		t.Errorf("the next time for Birmingham after Saturday 20:30 is %v", next.In(zones[0]))
	}
	// Every state code is a US one the dialer knows, in one state only.
	seen := map[string]string{}
	for state, codes := range stateAreaCodes {
		if _, ok := stateHours[state]; !ok {
			t.Errorf("%s has area codes but no hours", state)
		}
		for _, code := range strings.Fields(codes) {
			if other, dup := seen[code]; dup {
				t.Errorf("%s is in %s and %s", code, other, state)
			}
			seen[code] = state
			if len(areaZones[code]) == 0 || canadianZones[areaZones[code][0].String()] {
				t.Errorf("%s (%s) is not a US area code the dialer knows", code, state)
			}
		}
	}
}
