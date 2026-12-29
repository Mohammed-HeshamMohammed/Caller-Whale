package telnyx

// Finding a number to buy, the way Telnyx's own search does it (D445): by area code, city, state, and digits at the start, at the end or
// anywhere, in any mix. When nothing fits exactly, what comes close is offered and called that. Local US numbers for calls and texts only.
//
//   ?area_code=512&city=Austin&state=TX&digits=777&where=starts|contains|ends      at least one of the first four

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

type numberSearch struct {
	area, city, state, digits, where string
	reservable                       bool
	close                            bool // also what only comes close
}

const mostFound = "50"

var (
	cityName  = regexp.MustCompile(`^\p{L}[\p{L} .'-]{1,59}$`)
	stateCode = regexp.MustCompile(`^[A-Z]{2}$`)
	someDigit = regexp.MustCompile(`^\d{2,10}$`)
	tollFree  = []string{"800", "833", "844", "855", "866", "877", "888"}
	digitsAt  = map[string]string{"starts": "starts_with", "contains": "contains", "ends": "ends_with"}
	noneFound = regexp.MustCompile(`(?i)no (phone |available )?numbers`)
	cityZone  = regexp.MustCompile(`(?i)[ :]+(zone|da) \d+$`) // "NEW YORK CITY ZONE 15", "LOS ANGELES:DA 04"
)

// titled writes a place the way people do: "FORT WORTH" is Fort Worth.
func titled(place string) string {
	start := true
	return strings.Map(func(c rune) rune {
		was := start
		start = c == ' ' || c == '-'
		if was {
			return unicode.ToUpper(c)
		}
		return unicode.ToLower(c)
	}, place)
}

func readNumberSearch(r *http.Request) (numberSearch, error) {
	get := func(name string) string { return strings.TrimSpace(r.URL.Query().Get(name)) }
	q := numberSearch{area: get("area_code"), city: get("city"), state: strings.ToUpper(get("state")), digits: get("digits"), where: cmp.Or(get("where"), "contains")}
	switch {
	case q.area == "" && q.city == "" && q.state == "" && q.digits == "":
		return q, bad("Type an area code, a city, a state or some digits.")
	case q.area != "" && !areaCode.MatchString(q.area):
		return q, bad("Type a US area code of three digits, like 512.")
	case q.area != "" && slices.Contains(tollFree, q.area):
		return q, bad("That is a toll-free code. Only local numbers can be taken here.")
	case q.city != "" && !cityName.MatchString(q.city):
		return q, bad("Type the city's name, like Austin.")
	case q.state != "" && !stateCode.MatchString(q.state):
		return q, bad("Choose a state.")
	case q.digits != "" && !someDigit.MatchString(q.digits):
		return q, bad("Type 2 to 10 digits to look for.")
	case q.area != "" && len(q.digits) > 7:
		return q, bad("With an area code, type at most the 7 digits after it.")
	case digitsAt[q.where] == "":
		return q, bad("Say where the digits are: at the start, at the end or anywhere.")
	}
	// Telnyx's documents write "Boston" and do not say whether another way of writing it is found too.
	if q.city == strings.ToLower(q.city) || q.city == strings.ToUpper(q.city) {
		q.city = titled(q.city)
	}
	// Telnyx has nothing in "New York" and plenty in "New York City" (tried on 29 December 2026).
	if strings.EqualFold(q.city, "New York") {
		q.city = "New York City"
	}
	return q, nil
}

func (t *telnyx) numbersForSale(ctx context.Context, q numberSearch) ([]forSale, error) {
	ask := url.Values{"filter[country_code]": {"US"}, "filter[features][]": {"voice", "sms"}, "filter[phone_number_type]": {"local"},
		"filter[best_effort]": {"false"}, "filter[limit]": {mostFound}, "filter[exclude_held_numbers]": {"true"}} // those an agency's owner is taking just now
	if q.close {
		ask.Set("filter[best_effort]", "true")
	}
	if q.reservable {
		ask.Set("filter[reservable]", "true")
	}
	for name, value := range map[string]string{"national_destination_code": q.area, "locality": q.city, "administrative_area": q.state} {
		if value != "" {
			ask.Set("filter["+name+"]", value)
		}
	}
	if q.digits != "" {
		ask.Set("filter[phone_number]["+digitsAt[q.where]+"]", q.digits)
	}
	var out struct {
		Data []struct {
			Phone      string `json:"phone_number"`
			Reservable *bool  `json:"reservable"`
			Region     []struct {
				Type string `json:"region_type"`
				Name string `json:"region_name"`
			} `json:"region_information"`
			Features []struct {
				Name string `json:"name"`
			} `json:"features"`
			Cost struct {
				Once    string `json:"upfront_cost"`
				Monthly string `json:"monthly_cost"`
			} `json:"cost_information"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodGet, "/available_phone_numbers?"+ask.Encode(), nil, "", &out); err != nil {
		// What Telnyx answers when it has none is not in its documents: an empty list, or perhaps a refusal that says so.
		var no *refusal
		if errors.As(err, &no) && no.status/100 == 4 && noneFound.MatchString(no.what) {
			return []forSale{}, nil
		}
		return nil, err
	}
	list := []forSale{}
	for _, n := range out.Data {
		place, can := map[string]string{}, []string{}
		for _, r := range n.Region {
			place[r.Type] = r.Name
		}
		for _, f := range n.Features {
			can = append(can, f.Name)
		}
		// What only comes close may miss any part of what was asked, also those nobody can do without.
		if q.close && (!northNumber.MatchString(n.Phone) || slices.Contains(tollFree, n.Phone[2:5]) || !slices.Contains(can, "voice") || !slices.Contains(can, "sms") ||
			cmp.Or(place["country_code"], "US") != "US" || q.reservable && n.Reservable != nil && !*n.Reservable) {
			continue
		}
		where := []string{}
		for _, part := range []string{titled(cityZone.ReplaceAllString(cmp.Or(place["rate_center"], place["location"]), "")), place["state"]} {
			if part != "" {
				where = append(where, part)
			}
		}
		list = append(list, forSale{n.Phone, strings.Join(where, ", "), n.Cost.Once, n.Cost.Monthly})
	}
	return list, nil
}

// findNumbers is what is for sale and may be offered; near says that nothing was exactly what was asked, and these come close.
func (s *server) findNumbers(ctx context.Context, q numberSearch, may func(forSale) bool) (found []forSale, near bool, err error) {
	for _, q.close = range []bool{false, true} {
		if found, err = s.carrier.numbersForSale(ctx, q); err != nil {
			return nil, false, err
		}
		if found = slices.DeleteFunc(found, func(n forSale) bool { return !may(n) }); len(found) > 0 {
			break
		}
	}
	return found, q.close && len(found) > 0, nil
}
