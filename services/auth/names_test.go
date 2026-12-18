package main

import "testing"

func TestNamesStartWithACapital(t *testing.T) {
	for in, want := range map[string]string{
		"nadra rashad": "Nadra Rashad", "Mohammed Hesham": "Mohammed Hesham", "joja": "Joja", "mcDonald": "McDonald", "DeShawn lee": "DeShawn Lee",
		"émile zola": "Émile Zola", "نادرة": "نادرة", "": "", "a  b": "A  B", "sam@example.com": "sam@example.com", "3rd floor": "3rd Floor",
	} {
		if got := nameCase(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
