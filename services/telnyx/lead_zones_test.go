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
	if !insideHours(at, leadZones("2125550100"), 8, 21) || insideHours(at, leadZones("3125550100"), 8, 21) || insideHours(at, leadZones("8505550100"), 8, 21) {
		t.Fatal("hours in the lead's own zones")
	}
	next := nextInsideHours(at, leadZones("8505550100"), 8, 21)
	if next.In(leadZones("3125550100")[0]).Hour() != 8 {
		t.Fatalf("the next moment for a two-zone number: %v", next)
	}
}
