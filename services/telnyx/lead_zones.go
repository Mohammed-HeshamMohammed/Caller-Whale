package telnyx

// A lead's own time zone, from their number's area code (the US and its territories, and Canada), for the calling and texting hours: the law counts
// the called person's time, not the agency's, and each region's own hours (legalHours: the US 8:00 to 21:00, Canada its own). An area code that spans two zones gives both, and the call must fit
// the hours in each. A number outside these (another country, a code not listed) falls back to the agency's zone.

import (
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the zones are inside the program, whatever the container has
)

var zoneAreaCodes = map[string]string{
	"America/New_York": "201 202 203 207 212 227 229 231 269 215 216 220 223 234 239 240 248 252 260 267 272 276 283 301 302 303x 304 305 313 315 317 321 326 329 330 332 336 339 340x " +
		"347 351 352 363 380 386 401 404 407 410 412 413 419 423 434 436 440 443 445 448 463 470 472 475 478 484 501x 502 508 513 516 517 518 " +
		"540 551 561 567 570 571 574 582 585 586 603 606 607 609 610 614 616 617 624 631 640 646 656 667 678 679 680 681 689 703 704 706 716 " +
		"717 718 724 727 732 734 740 743 754 757 762 765 770 771 772 774 781 786 802 803 804 810 813 814 826 828 835 838 839 843 845 848 854 " +
		"856 857 859 860 862 863 864 865 878 904 908 910 912 914 917 919 929 930 934 937 941 943 947 948 954 959 973 978 980 984 989",
	"America/Chicago": "205 210 214 217 218 219 224 225 228 251 254 256 262 274 281 309 312 314 316 318 319 320 325 327 331 334 337 346 361 402 405 409 414 417 " +
		"430 432 447 464 469 479 501 504 507 512 515 531 534 539 557 563 572 573 580 601 608 612 615 618 629 630 636 641 651 659 660 662 682 " +
		"708 712 713 715 726 730 731 737 763 769 773 779 806 815 816 817 830 832 847 861 870 872 901 903 913 918 920 936 938 940 945 952 956 " +
		"972 975 979 985",
	"America/Denver":      "303 307 385 406 435 505 575 719 720 801 915 970 983",
	"America/Phoenix":     "480 520 602 623 928x",
	"America/Los_Angeles": "206 209 213 253 279 310 323 341 350 360 369 408 415 424 425 442 503 509 510 530 559 562 564 619 626 628 650 657 661 669 702 707 714 725 747 760 775 805 818 820 831 840 858 909 916 925 949 951 971",
	"America/Anchorage":   "907",
	"Pacific/Honolulu":    "808",
	"America/Puerto_Rico": "787 939 340",
	"Pacific/Guam":        "671",
	"Pacific/Pago_Pago":   "684",
	"Pacific/Saipan":      "670",
	// Canada, also called by default (TELNYX_ALLOWED_PREFIXES is +1); its codes that span two zones are below.
	"America/Toronto": "416 647 437 942 905 289 365 742 613 343 753 705 249 683 519 226 548 382 " +
		"514 438 263 450 579 354 819 873 468",
	"America/Halifax":   "902 782 506 428",
	"America/Winnipeg":  "204 431 584",
	"America/Regina":    "306 639 474",
	"America/Edmonton":  "403 587 780 825 368",
	"America/Vancouver": "604",
}

// Area codes whose people live in two zones: the call must fit the hours in both.
var splitAreaCodes = map[string][]string{
	"208": {"America/Denver", "America/Los_Angeles"}, "986": {"America/Denver", "America/Los_Angeles"},
	"270": {"America/Chicago", "America/New_York"}, "364": {"America/Chicago", "America/New_York"},
	"308": {"America/Chicago", "America/Denver"}, "458": {"America/Los_Angeles", "America/Denver"},
	"541": {"America/Los_Angeles", "America/Denver"}, "605": {"America/Chicago", "America/Denver"},
	"620": {"America/Chicago", "America/Denver"}, "701": {"America/Chicago", "America/Denver"},
	"785": {"America/Chicago", "America/Denver"}, "812": {"America/New_York", "America/Chicago"},
	"850": {"America/New_York", "America/Chicago"}, "906": {"America/New_York", "America/Chicago"},
	"931": {"America/Chicago", "America/New_York"}, "423": {"America/New_York", "America/Chicago"},
	"574": {"America/New_York", "America/Chicago"}, "915": {"America/Denver", "America/Chicago"},
	// The Navajo Nation, in 928, keeps daylight time; the rest of Arizona does not.
	"928": {"America/Phoenix", "America/Denver"},
	// Canada: eastern Quebec keeps Atlantic time; Labrador; north-western Ontario; British Columbia's east and north-east; the
	// northern territories.
	"418": {"America/Toronto", "America/Halifax"}, "581": {"America/Toronto", "America/Halifax"}, "367": {"America/Toronto", "America/Halifax"},
	"709": {"America/St_Johns", "America/Halifax"}, "879": {"America/St_Johns", "America/Halifax"},
	"807": {"America/Toronto", "America/Winnipeg"},
	"250": {"America/Vancouver", "America/Edmonton", "America/Dawson_Creek"}, "257": {"America/Vancouver", "America/Edmonton", "America/Dawson_Creek"},
	"778": {"America/Vancouver", "America/Edmonton", "America/Dawson_Creek"}, "236": {"America/Vancouver", "America/Edmonton", "America/Dawson_Creek"},
	"672": {"America/Vancouver", "America/Edmonton", "America/Dawson_Creek"},
	"867": {"America/Whitehorse", "America/Yellowknife", "America/Winnipeg", "America/Toronto"},
}

var areaZones = func() map[string][]*time.Location {
	out := map[string][]*time.Location{}
	load := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		if err != nil {
			panic("time zone " + name + ": " + err.Error())
		}
		return loc
	}
	for zone, codes := range zoneAreaCodes {
		loc := load(zone)
		for _, code := range strings.Fields(codes) {
			if strings.HasSuffix(code, "x") { // listed under its real zone elsewhere
				continue
			}
			out[code] = []*time.Location{loc}
		}
	}
	for code, zones := range splitAreaCodes {
		locs := []*time.Location{}
		for _, z := range zones {
			locs = append(locs, load(z))
		}
		out[code] = locs
	}
	return out
}()

// leadZones is the time zones of the person behind a number, or nil when the number does not say.
func leadZones(phone string) []*time.Location {
	n := e164(phone)
	if len(n) != 12 || !strings.HasPrefix(n, "+1") {
		return nil
	}
	return areaZones[n[2:5]]
}

// nearbyAreaCodes is a number's own area code and the other area codes wholly in its time zone (US and Canada), for local presence;
// "" and none for a number they do not cover.
func nearbyAreaCodes(phone string) (string, []string) {
	zones := leadZones(phone)
	if len(zones) == 0 {
		return "", []string{}
	}
	code, near := e164(phone)[2:5], []string{}
	for c, z := range areaZones {
		if c != code && len(z) == 1 && z[0].String() == zones[0].String() {
			near = append(near, c)
		}
	}
	slices.Sort(near)
	return code, near
}

// canadianZones are the zones above that are in Canada, where the CRTC's telemarketing rules set the hours: 9:00 to 21:30 on
// weekdays, 10:00 to 18:00 on Saturdays and Sundays. Everywhere else the US federal hours count: 8:00 to 21:00 every day.
var canadianZones = map[string]bool{"America/Toronto": true, "America/Halifax": true, "America/St_Johns": true, "America/Winnipeg": true,
	"America/Regina": true, "America/Edmonton": true, "America/Vancouver": true, "America/Dawson_Creek": true, "America/Whitehorse": true,
	"America/Yellowknife": true}

// weekHours is a state's calling hours for each day of the week, Sunday first, in minutes after midnight; {0, 0} is a day with no
// calls.
type weekHours [7][2]int

func everyDay(from, until int) weekHours {
	return weekHours{{from, until}, {from, until}, {from, until}, {from, until}, {from, until}, {from, until}, {from, until}}
}

func withSunday(w weekHours, from, until int) weekHours {
	w[time.Sunday] = [2]int{from, until}
	return w
}

func withSaturday(w weekHours, from, until int) weekHours {
	w[time.Saturday] = [2]int{from, until}
	return w
}

// stateHours are the US states whose telemarketing laws are stricter than the federal 8:00 to 21:00, as known on 2026-12-11. To be
// checked by someone who knows the law before launch, and kept up to date. Not modelled: the states that also bar calls on their
// public holidays (Alabama, Louisiana, Rhode Island, Utah).
var stateHours = map[string]weekHours{
	"AL": withSunday(everyDay(8*60, 20*60), 0, 0), // no Sundays
	"CT": everyDay(9*60, 20*60),                   // 2023
	"FL": everyDay(8*60, 20*60),                   // Florida Telephone Solicitation Act, 2021
	"KS": everyDay(9*60, 20*60),
	"KY": everyDay(10*60, 21*60),
	"LA": withSunday(everyDay(8*60, 20*60), 0, 0), // no Sundays
	"MA": everyDay(8*60, 20*60),
	"MD": everyDay(8*60, 20*60), // Stop the Spam Calls Act, 2023
	"MN": everyDay(9*60, 21*60),
	"MS": withSunday(everyDay(8*60, 20*60), 0, 0),                             // no Sundays
	"OK": everyDay(8*60, 20*60),                                               // Oklahoma Telephone Solicitation Act, 2022
	"PA": withSunday(everyDay(8*60, 21*60), 13*60+30, 21*60),                  // Sundays from 13:30
	"RI": withSunday(withSaturday(everyDay(9*60, 18*60), 10*60, 17*60), 0, 0), // Saturdays 10:00 to 17:00, no Sundays
	"TX": withSunday(everyDay(9*60, 21*60), 12*60, 21*60),                     // Sundays from noon
	"UT": withSunday(everyDay(8*60, 21*60), 0, 0),                             // no Sundays
	"WA": everyDay(8*60, 20*60),
}

// stateAreaCodes are the area codes of the states in stateHours.
var stateAreaCodes = map[string]string{
	"AL": "205 251 256 334 659 938",
	"CT": "203 475 860 959",
	"FL": "239 305 321 352 386 407 448 561 656 689 727 754 772 786 813 850 863 904 941 954",
	"KS": "316 620 785 913",
	"KY": "270 364 502 606 859",
	"LA": "225 318 337 504 985",
	"MA": "339 351 413 508 617 774 781 857 978",
	"MD": "227 240 301 410 443 667",
	"MN": "218 320 507 612 651 763 952",
	"MS": "228 601 662 769",
	"OK": "405 539 572 580 918",
	"PA": "215 223 267 272 412 445 484 570 582 610 717 724 814 835 878",
	"RI": "401",
	"TX": "210 214 254 281 325 346 361 409 430 432 469 512 682 713 726 737 806 817 830 832 903 915 936 940 945 956 972 979",
	"UT": "385 435 801",
	"WA": "206 253 360 425 509 564",
}

var areaState = func() map[string]string {
	out := map[string]string{}
	for state, codes := range stateAreaCodes {
		for _, code := range strings.Fields(codes) {
			out[code] = state
		}
	}
	return out
}()

// leadState is the US state of a number in stateHours, or "".
func leadState(phone string) string {
	n := e164(phone)
	if len(n) != 12 || !strings.HasPrefix(n, "+1") {
		return ""
	}
	return areaState[n[2:5]]
}

// legalHours is the window the law of the lead's region allows on a day, in minutes after midnight, local time: their state's
// when it is stricter, else Canada's or the US federal hours.
func legalHours(zone *time.Location, state string, day time.Weekday) (from, until int) {
	if w, ok := stateHours[state]; ok {
		return w[day][0], w[day][1]
	}
	if canadianZones[zone.String()] {
		if day == time.Saturday || day == time.Sunday {
			return 10 * 60, 18 * 60
		}
		return 9 * 60, 21*60 + 30
	}
	return 8 * 60, 21 * 60
}

// localWindow is the window that counts in one zone on t's day there: the region's legal hours, cut to the agency's from:00 to
// until:00.
func localWindow(t time.Time, zone *time.Location, state string, from, until int) (lo, hi int) {
	lo, hi = legalHours(zone, state, t.In(zone).Weekday())
	return max(lo, from*60), min(hi, until*60)
}

// insideHours says whether t is within the hours in every one of the zones: the agency's from:00 to until:00, inside what the law of
// each zone's region allows that day.
func insideHours(t time.Time, zones []*time.Location, state string, from, until int) bool {
	for _, zone := range zones {
		local := t.In(zone)
		m := local.Hour()*60 + local.Minute()
		lo, hi := localWindow(t, zone, state, from, until)
		if m < lo || m >= hi {
			return false
		}
	}
	return true
}

// nextInsideHours is the first moment at or after t that is within the hours in every zone (checked half hour by half hour, four
// days ahead, past a weekend with no calls).
func nextInsideHours(t time.Time, zones []*time.Location, state string, from, until int) time.Time {
	if insideHours(t, zones, state, from, until) {
		return t
	}
	next := t.Truncate(30 * time.Minute).Add(30 * time.Minute)
	for i := 0; i < 4*48; i++ {
		if insideHours(next, zones, state, from, until) {
			return next
		}
		next = next.Add(30 * time.Minute)
	}
	return t
}
