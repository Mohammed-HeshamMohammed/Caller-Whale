package detect

import (
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

const rate = 8000

// part is a stretch of a call: words said over seconds, a beep at a pitch, or silence.
type part struct {
	seconds float64
	words   string
	pitches []float64
}

func say(words string) part {
	return part{seconds: 0.38 * float64(len(strings.Fields(words))), words: words}
}
func quiet(s float64) part { return part{seconds: s} }
func beep(s float64, hz ...float64) part {
	return part{seconds: s, pitches: hz}
}

type told struct {
	what string
	at   float64
}

// hear plays the parts to a detector whose recogniser hears exactly the words said so far.
func hear(parts ...part) []told {
	rng := rand.New(rand.NewSource(1))
	var audio []float32
	var voice []bool
	type word struct {
		text string
		end  int
	}
	var words []word
	for _, p := range parts {
		n := int(p.seconds * rate)
		said := strings.Fields(p.words)
		for i, w := range said {
			words = append(words, word{w, len(audio) + n*(i+1)/len(said)})
		}
		for i := 0; i < n; i++ {
			s := 0.002 * rng.NormFloat64()
			if p.words != "" {
				s = 0.1 * rng.NormFloat64()
			}
			for _, hz := range p.pitches {
				s += 0.2 * math.Sin(2*math.Pi*hz*float64(i)/rate)
			}
			audio, voice = append(audio, float32(s)), append(voice, p.words != "")
		}
	}
	at := 0
	d := New(rate, func(x []float32) bool { at += len(x); return voice[at-1] }, func(x []float32) string {
		var out []string
		for _, w := range words {
			if w.end <= len(x) {
				out = append(out, w.text)
			}
		}
		return strings.Join(out, " ")
	})
	var out []told
	for k := 0; k+800 <= len(audio); k += 800 {
		for _, a := range d.Hear(audio[k : k+800]) {
			out = append(out, told{a, float64(k+800) / rate})
		}
	}
	return out
}

func TestAVoicemailIsToldFromAPerson(t *testing.T) {
	greeting := "Hi you've reached Dana I can't come to the phone right now please leave a message after the tone and I'll get back to you"
	for name, c := range map[string]struct {
		parts  []part
		want   []string
		within float64 // seconds into the call by which the first answer comes
	}{
		"hello":                  {[]part{quiet(0.5), say("Hello?"), quiet(5)}, []string{Human}, 1.6},
		"a name":                 {[]part{quiet(0.3), say("Hi, this is John."), quiet(5)}, []string{Human}, 2.5},
		"a business":             {[]part{say("Thank you for calling Smith Realty this is Anna how can I help you"), quiet(5)}, []string{NotSure}, 6.1},
		"a business you reached": {[]part{say("You've reached Smith Realty"), quiet(5)}, []string{NotSure}, 3.2},
		"someone else's phone":   {[]part{say("He's not here do you want to leave a message for him?"), quiet(5)}, []string{Human}, 5.5},
		"a person who talks on": {[]part{say("Hello who is this I told you people ten times already that the house is not for sale and I do not want any more of these calls")},
			[]string{NotSure}, 6.1},
		"nobody":                   {[]part{quiet(8)}, []string{NotSure}, 2.6},
		"a voicemail with a beep":  {[]part{quiet(0.5), say(greeting), quiet(1), beep(0.4, 1000), quiet(5)}, []string{Machine, Beep}, 5.2},
		"a voicemail with no beep": {[]part{quiet(0.5), say(greeting), quiet(5)}, []string{Machine, Ended}, 5.2},
		"a voicemail that breathes": {[]part{say("You've reached Dana Wilson"), quiet(0.8), say("I'm not available please leave a message"), quiet(0.5), beep(0.3, 440), quiet(2)},
			[]string{Machine, Beep}, 4.5},
		"only a name and a beep": {[]part{say("Dana Wilson"), quiet(0.3), beep(0.5, 1400), quiet(3)}, []string{Machine, Beep}, 1.6},
		"Spanish":                {[]part{say("En este momento no puedo contestar deje su mensaje después del tono"), quiet(1), beep(0.5, 800), quiet(2)}, []string{Machine, Beep}, 4},
		"a screening assistant":  {[]part{say("Hi if you record your name and reason for calling I'll see if this person is available"), quiet(5)}, []string{NotSure}, 5},
		"a key pressed":          {[]part{say("Hello?"), beep(0.4, 697, 1209), quiet(4)}, []string{Human}, 1.8},
	} {
		got := hear(c.parts...)
		var whats []string
		for _, g := range got {
			whats = append(whats, g.what)
		}
		if !reflect.DeepEqual(whats, c.want) || got[0].at > c.within {
			t.Errorf("%s: %v, want %v within %.1f s", name, got, c.want, c.within)
		}
	}
}

// The beep is told while it sounds or just after, whatever its pitch, and never in talking or noise.
func TestTheBeepIsHeard(t *testing.T) {
	for _, hz := range []float64{440, 613, 850, 1000, 1400, 2100} {
		got := hear(say("leave a message after the tone"), quiet(1), beep(0.3, hz), quiet(2))
		last := got[len(got)-1]
		if last.what != Beep || last.at > 0.38*6+1+0.3+0.11 {
			t.Errorf("%.0f Hz: %v", hz, got)
		}
	}
}

func TestWhatWordsMean(t *testing.T) {
	for text, want := range map[string]string{
		"Your call has been forwarded to an automatic voice message system.":                       Machine,
		"The person you are trying to reach is not available.":                                     Machine,
		"Hey, sorry I missed your call.":                                                           hint,
		"He can't come to the phone right now.":                                                    hint,
		"Hi, it's Mike, sorry I missed your call, leave me a message.":                             Machine,
		"You've reached Mike, I can't come to the phone right now.":                                Machine,
		"Ha llamado a la familia Pérez, deje su mensaje después de la señal.":                      Machine,
		"Hi, if you record your name and reason for calling, I'll see if this person is available": NotSure,
		"Thank you for calling. Para español, oprima dos.":                                         NotSure,
		"I'm driving, can you call me back tomorrow?":                                              "",
		"Would you like to leave a message?":                                                       "",
		"¿Bueno? ¿Quién habla?":                                                                    "",
		"She's not available.":                                                                     hint,
		"She's not available right now, she's at work at the moment.":                              hint,
		"I can't talk right now.":                                                                  "",
		"Leave me alone!":                                                                          "",
		"":                                                                                         "",
	} {
		if got := Kind(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
