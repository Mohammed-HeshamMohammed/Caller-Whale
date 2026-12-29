package telnyx

// What may not go out. A text with a public link shortener or a topic carriers refuse on these campaigns is stopped here, before it costs
// the agency its campaign or Caller Whale a fine; a number outside the countries allowed is never dialled or texted (international fraud
// is paid by whoever owns the carrier account).

import (
	"log"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// publicShorteners hide where a link goes; carriers treat them as phishing.
var publicShorteners = regexp.MustCompile(`(?i)\b(?:https?://)?(?:www\.)?(bit\.ly|tinyurl\.com|goo\.gl|t\.co|ow\.ly|is\.gd|buff\.ly|rebrand\.ly|cutt\.ly|shorturl\.at|rb\.gy|tiny\.cc|t\.ly|bl\.ink|lnkd\.in)(?:/|\b)`)

// refusedTopics are what carriers refuse in texts: sex, hate, alcohol, firearms, tobacco, cannabis, gambling and drugs sold without a
// prescription. Whole words, and only ones an ordinary text to a homeowner has no reason to use. This is a first net, not a judgement:
// the rules are the carriers' and the lawyer's.
var refusedTopics = regexp.MustCompile(`(?i)\b(porn\w*|escorts?|onlyfans|casino|sportsbook|marijuana|cannabis|thc|cbd|kratom|vapes?|vaping|ammunition|viagra|cialis|xanax|oxycodone)\b`)

// asksForSecrets are the marks of phishing: asking for a password, a one-time code, a card or a social security number.
var asksForSecrets = regexp.MustCompile(`(?i)\b(?:send|reply|text|confirm|verify|give|enter|provide)\b[^.!?\n]{0,60}\byour\s+(?:\w+\s+)?(?:password|pin code|one[- ]time code|verification code|social security|ssn|card number|cvv|bank login)\b`)

// textProblem is why a text may not go out, or "".
func textProblem(text string) string {
	if m := publicShorteners.FindStringSubmatch(text); m != nil {
		return "Texts cannot carry a link shortener (" + strings.ToLower(m[1]) + "): carriers block it as phishing. Use the full address."
	}
	if m := refusedTopics.FindString(text); m != "" {
		return "Carriers do not allow texts about this (\"" + strings.ToLower(m) + "\")."
	}
	if asksForSecrets.MatchString(text) {
		return "A text cannot ask for a password, a code, a card or a social security number."
	}
	return ""
}

// caribbean are the +1 area codes outside the United States and Canada, where calls cost far more: the usual target of toll fraud. The
// US territories (340, 670, 671, 684, 787, 939) are not among them.
var caribbean = map[string]bool{"242": true, "246": true, "264": true, "268": true, "284": true, "345": true, "441": true, "473": true, "649": true, "658": true, "664": true,
	"721": true, "758": true, "767": true, "784": true, "809": true, "829": true, "849": true, "868": true, "869": true, "876": true}

// premium are +1 area codes that charge the caller.
var premium = map[string]bool{"900": true, "976": true}

// maxPrefix is the longest prefix, with its plus sign; anything longer is a whole number.
const maxPrefix = 8

// numberAllowed is whether a number may be dialled or texted: the prefixes the server allows (the United States and Canada unless
// TELNYX_ALLOWED_PREFIXES (readPrefixes) says otherwise; a longer prefix such as +1876 opens one place). An entry of 8 digits or more is one whole
// number, and opens nothing else.
func numberAllowed(to string, prefixes []string) bool {
	if len(prefixes) == 0 {
		prefixes = []string{"+1"}
	}
	if slices.Contains(prefixes, to) {
		return true
	}
	if strings.HasPrefix(to, "+1") && len(to) >= 5 && (caribbean[to[2:5]] || premium[to[2:5]]) {
		for _, p := range prefixes {
			if p == to[:5] {
				return true
			}
		}
		return false
	}
	for _, p := range prefixes {
		if len(p) <= maxPrefix && strings.HasPrefix(to, p) {
			return true
		}
	}
	return false
}

var prefixEntry = regexp.MustCompile(`^\+[1-9][0-9]{0,14}$`)

// readPrefixes reads TELNYX_ALLOWED_PREFIXES. A number copied from a phone or a chat brings spaces, dashes and marks nobody sees
// (U+200E before the +): they are dropped. An entry that still is not a number stays closed and is named in the log, because a slip in
// one of them must not stop everyone's calls.
func readPrefixes(given string) []string {
	open := []string{}
	for _, entry := range strings.Split(given, ",") {
		p := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) || strings.ContainsRune("-().", r) {
				return -1
			}
			return r
		}, entry)
		if prefixEntry.MatchString(p) {
			open = append(open, p)
		} else if p != "" {
			log.Printf("WARN TELNYX_ALLOWED_PREFIXES: %q is left out; an entry is like +44 or a whole number like +442079460958", entry)
		}
	}
	return open
}
