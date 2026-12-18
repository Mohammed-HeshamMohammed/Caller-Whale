package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameCase starts every word of a person's name with a capital letter, as it is shown everywhere in Caller Whale: "nadra rashad"
// becomes "Nadra Rashad". The rest of each word stays as typed, so "McDonald" and "DeShawn" keep their capitals. An email address
// used in place of a name is left alone.
func nameCase(name string) string {
	if strings.Contains(name, "@") {
		return name
	}
	words := strings.Split(name, " ")
	for i, w := range words {
		if r, size := utf8.DecodeRuneInString(w); size > 0 && unicode.IsLower(r) {
			words[i] = string(unicode.ToUpper(r)) + w[size:]
		}
	}
	return strings.Join(words, " ")
}
