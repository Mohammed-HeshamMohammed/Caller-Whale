package crm

// What a change from a device may hold, looked at before any of it is kept: how big it is, how long each text may be, and the few
// values every other person's screen has to be able to show (an amount, a currency, a time zone). ops.go decides who may change what.

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// opMax is the most one change may take: giving 5,000 leads to someone is the biggest real one, at about 200 KB.
const opMax = 512 << 10

// fieldMax is how many characters each text may have. Lists brought in may hold longer ones; those are kept as they came, and only a
// text someone changes is held to this.
var fieldMax = map[string]int{
	"name": 200, "phone": 40, "email": 254, "address": 300, "unit": 60, "city": 120, "region": 120, "zip": 20, "postal_code": 20, "country": 80, "source": 200,
	"stage": 60, "verdict": 60, "priority": 20, "next_action": 200, "sent_to": 200, "next_action_tz": 64, "timezone": 64, "currency": 3, "value_currency": 3,
	"title": 300, "type": 60, "recurrence": 60, "reason": 1000, "outcome_reason": 1000, "note": 20000, "body": 20000, "extra": 5000, "outcome": 60,
	"dnc_kind": 20, "tag": 40, "decision": 20, "visibility": 20,
}

// severalLines are the texts that may have line breaks; every other one is one line.
var severalLines = map[string]bool{"note": true, "body": true, "extra": true, "reason": true, "outcome_reason": true}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// wholePhone says whether a number has enough digits to be called; none at all is a lead without a phone.
func wholePhone(phone string) bool {
	digits := 0
	for _, r := range phone {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	return strings.TrimSpace(phone) == "" || digits >= 7
}

// phoneText is what a phone number may be written with: digits, the marks people put between them, the dots of a masked one, and an extension.
var phoneText = regexp.MustCompile(`^[\p{Nd}\s()+.,;:/#*•\x{2010}-\x{2015}-]*(?i:(extension|ext|x)[.:\s]*\p{Nd}+)?$`)

// tidy takes out what the database cannot hold (a NUL), wherever it is.
func tidy(v any) any {
	switch v := v.(type) {
	case string:
		return strings.ReplaceAll(v, "\x00", "")
	case []any:
		for i := range v {
			v[i] = tidy(v[i])
		}
	case map[string]any:
		for k, x := range v {
			if strings.Contains(k, "\x00") {
				delete(v, k)
				continue
			}
			v[k] = tidy(x)
		}
	}
	return v
}

// check says why a change from a device cannot be taken, or "" when ops.go may go on to it.
func (o *op) check() string {
	tidy(o.Payload)
	if utf8.RuneCountInString(o.Kind) > 60 || len(o.DeviceID) > 200 || strings.Contains(o.Kind+o.DeviceID, "\x00") {
		return "Unknown operation kind"
	}
	if o.internal { // from the calls service: its own fields, already checked there
		return ""
	}
	if raw, err := json.Marshal(o.Payload); err != nil || len(raw) > opMax {
		return "This change is too big to save"
	}
	if why := checkFields(o.Payload); why != "" {
		return why
	}
	return checkFields(objectField(o.Payload, "changes"))
}

func checkFields(p map[string]any) string {
	for field, most := range fieldMax {
		text, ok := p[field].(string)
		if !ok {
			continue
		}
		label := strings.ReplaceAll(field, "_", " ")
		if utf8.RuneCountInString(text) > most {
			return fmt.Sprintf("The %s is too long (up to %d characters)", label, most)
		}
		if !severalLines[field] && strings.ContainsFunc(strings.TrimSpace(text), unicode.IsControl) {
			return fmt.Sprintf("The %s has characters that cannot be saved", label)
		}
	}
	if email := str(p, "email"); email != "" {
		if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
			return "That email address does not look right"
		}
	}
	if phone := str(p, "phone"); !phoneText.MatchString(phone) {
		return "That phone number does not look right"
	}
	for _, field := range []string{"currency", "value_currency"} {
		if code := str(p, field); code != "" && !currencyCode.MatchString(code) {
			return "A currency is three letters, like USD"
		}
	}
	for _, field := range []string{"timezone", "next_action_tz"} {
		if zone := str(p, field); zone != "" {
			if _, err := time.LoadLocation(zone); err != nil {
				return "Choose a time zone from the list"
			}
		}
	}
	for _, field := range []string{"amount", "fee", "value_amount"} {
		if _, err := money(p, field); err != nil {
			return err.Error()
		}
	}
	return ""
}
