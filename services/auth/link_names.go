package main

// Link names: a management invitation's link can carry a name its sender chose, callerwhale.com/dashboard?invitation=rana-the-smartest,
// instead of the random id and key. The name is the link's key (only its hash is kept with the key's), so the link works exactly as a
// keyed one, with two differences a guessable link needs:
//   - an open link (no address) gets ten random characters after its name (rana-the-smartest.k7q2mxa8fh), so it cannot be guessed:
//     31^10, about 8 * 10^14. Six were enough against one address (600 tries a minute for the day the link lasts), but a thousand
//     addresses would very likely find one, and an open link gives management access to whoever opens it first;
//   - its preview shows the invited address masked (r•••••@example.com), since anyone may guess a name like "sam";
//   - signing up inside a named link does not count as confirming the address: the confirmation email still goes out.

import (
	"crypto/rand"
	"math/big"
	"strings"

	"github.com/google/uuid"
)

const linkNameChars = "abcdefghjkmnpqrstuvwxyz23456789" // no 0/o, 1/l/i: read aloud or typed, they are not mixed up

// linkNameOf turns what the sender typed ("Rana the smartest") into a link name (rana-the-smartest): letters and digits, words
// joined by dashes, 3 to 40 characters.
func linkNameOf(raw string) (string, error) {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	name := strings.TrimRight(b.String(), "-")
	if len(name) < 3 || len(name) > 40 {
		return "", bad("Choose a link name of 3 to 40 letters or digits, for example rana-the-smartest.")
	}
	if _, err := uuid.Parse(name); err == nil {
		return "", bad("Choose a link name made of words.")
	}
	return name, nil
}

// openLinkSuffixLength is how many random characters an open link's name ends with.
const openLinkSuffixLength = 10

// openLinkSuffix is the random characters an open link's name ends with.
func openLinkSuffix() string {
	out := make([]byte, openLinkSuffixLength)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(linkNameChars))))
		if err != nil {
			panic(err) // the system's randomness failing is not something to carry on through
		}
		out[i] = linkNameChars[n.Int64()]
	}
	return string(out)
}
