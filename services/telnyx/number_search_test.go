package telnyx

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// D445: numbers are found by area code, city, state and digits, in any mix; what only comes close is called that.
func TestNumbersAreFoundLikeAtTheCarrier(t *testing.T) {
	e := newEnv(t)
	look := func(ask url.Values) (int, []string, bool) {
		t.Helper()
		status, out := e.staff("GET", "/for-sale?"+ask.Encode(), nil)
		if status != 200 {
			return status, nil, false
		}
		if forAgency, out := e.staff("GET", "/for-agency?org="+e.org+"&"+ask.Encode(), nil); forAgency != 200 || len(phonesOf(out["numbers"])) == 0 {
			t.Errorf("%v for the agency: %d %v", ask, forAgency, out)
		}
		near, _ := out["close"].(bool)
		return status, phonesOf(out["numbers"]), near
	}
	for name, c := range map[string]struct {
		ask  url.Values
		many int
		all  func(string) bool
	}{
		"an area code":        {url.Values{"area_code": {"512"}}, 10, func(p string) bool { return p[2:5] == "512" }},
		"a city, typed small": {url.Values{"city": {"austin"}}, 20, func(p string) bool { return p[2:5] == "512" || p[2:5] == "737" }},
		"a city of two words": {url.Values{"city": {" NEW YORK "}}, 10, func(p string) bool { return p[2:5] == "212" }},
		"a state":             {url.Values{"state": {"tx"}}, 30, func(p string) bool { return p[2:5] != "305" && p[2:5] != "212" }},
		"the last digits":     {url.Values{"digits": {"42"}, "where": {"ends"}, "state": {"FL"}}, 1, func(p string) bool { return p == "+13055550142" }},
		"digits anywhere":     {url.Values{"digits": {"5014"}, "area_code": {"737"}}, 10, func(p string) bool { return strings.HasPrefix(p, "+173755501") }},
		"after the area code": {url.Values{"digits": {"55501"}, "where": {"starts"}, "area_code": {"214"}}, 10, func(p string) bool { return p[2:5] == "214" }},
		"a whole number":      {url.Values{"digits": {"3055550107"}}, 1, func(p string) bool { return p == "+13055550107" }},
	} {
		status, phones, near := look(c.ask)
		if status != 200 || len(phones) != c.many || near {
			t.Errorf("%s: %d, %d numbers, close %v", name, status, len(phones), near)
		}
		for _, p := range phones {
			if !c.all(p) {
				t.Errorf("%s: %s", name, p)
			}
		}
	}
	// Telnyx writes "NEW YORK CITY ZONE 01".
	if _, out := e.staff("GET", "/for-sale?area_code=212", nil); !strings.Contains(fmt.Sprint(out["numbers"]), "New York City, NY") {
		t.Errorf("the place: %v", out["numbers"])
	}
	// Nothing fits: what comes close, without the one that cannot text and the toll-free one.
	if status, phones, near := look(url.Values{"digits": {"777"}, "state": {"TX"}}); status != 200 || !near || len(phones) != 1 || phones[0] != "+15125550190" {
		t.Errorf("what comes close: %d %v %v", status, phones, near)
	}
	for name, ask := range map[string]url.Values{
		"nothing": {}, "only where": {"where": {"ends"}}, "half an area code": {"area_code": {"51"}}, "toll-free": {"area_code": {"888"}}, "a wildcard": {"city": {"Aus*"}},
		"a long state": {"state": {"Texas"}}, "one digit": {"digits": {"7"}}, "letters": {"digits": {"77a"}}, "too many after an area code": {"area_code": {"512"}, "digits": {"55501011"}},
		"a strange place": {"digits": {"77"}, "where": {"middle"}},
	} {
		if status, _, _ := look(ask); status != 400 {
			t.Errorf("%s: %d", name, status)
		}
	}
}

// Telnyx does not say what it answers when it has none. A refusal that says so is no numbers; any other stays an error.
func TestARefusalThatSaysThereAreNone(t *testing.T) {
	e := newEnv(t)
	for said, want := range map[string]int{"No numbers found for the given criteria": 200, "The request filter is invalid": 503} {
		e.sim.mu.Lock()
		e.sim.searchSaid = said
		e.sim.mu.Unlock()
		if status, out := e.staff("GET", "/for-sale?city=Nowhere", nil); status != want || want == 200 && (len(phonesOf(out["numbers"])) != 0 || out["close"] != false) {
			t.Errorf("%q: %d %v", said, status, out)
		}
	}
}
