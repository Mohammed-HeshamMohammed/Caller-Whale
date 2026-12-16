// Package detect tells a voicemail from a person in the first seconds after a call is answered, from the lead's side of the call: when
// someone talks and pauses, what they say, and the beep.
//
//   - Only words or a beep make a voicemail ("leave a message", "after the tone"). Talking for long never does: hanging up on a person
//     is the worst mistake, and one the caller cannot undo.
//   - A person is someone who says something else and then waits.
//   - Anything it is not sure of goes to the caller: nobody talking, a phone menu, an assistant that screens calls, or no answer in time.
//   - After a voicemail it goes on listening for the beep, so a recorded message starts when the recording does.
package detect

import (
	"math"
	"strings"
)

// What the detector answers. Each comes once: first one of the first three, then, after Machine, one of the last two.
const (
	Human   = "human"
	Machine = "machine"
	NotSure = "not_sure"
	Beep    = "beep_detected" // the voicemail's beep: a message can start
	Ended   = "ended"         // the greeting is over and no beep was heard
)

// Seconds of the call's audio.
const (
	noVoice      = 2.5 // nobody has said anything by now: a person may have said hello before the audio came
	noAnswer     = 6.0 // the caller is put through by now, whatever is heard
	firstLook    = 1.5 // of talking, before its words are first read
	lookEvery    = 1.0 // of more talking, before they are read again
	pause        = 0.5 // someone who said something short and waits
	longPause    = 0.9 // after more than longTalk: a greeting may only be taking a breath
	longTalk     = 2.5
	hintPause    = 1.5 // after words a voicemail often starts with ("you've reached …")
	greetingOver = 3.0 // of quiet after a voicemail's words, with no beep
	greetingMost = 60.0
)

// Detector hears the lead's side of one call. It is used by one goroutine at a time.
type Detector struct {
	rate    int
	talking func([]float32) bool   // takes the next audio and says whether someone is talking
	words   func([]float32) string // the words in audio

	audio  []float32 // from the start of the call until it is decided
	t      float64   // seconds heard
	said   float64   // seconds of talking
	quiet  float64   // seconds since the last talking
	looked float64   // how much talking the last reading covered
	hint   bool      // the last reading found words a voicemail often starts with
	answer string
	over   bool // the greeting's end was told
	tone   tone
}

// New listens at rate. talking and words are the engine's voice activity detector and recogniser.
func New(rate int, talking func([]float32) bool, words func([]float32) string) *Detector {
	return &Detector{rate: rate, talking: talking, words: words, tone: tone{rate: rate}}
}

// Hear takes the next audio (about 0.1 s) and answers what it has just found, usually nothing.
func (d *Detector) Hear(samples []float32) []string {
	if d.answer != "" && (d.answer != Machine || d.over) {
		return nil
	}
	dt := float64(len(samples)) / float64(d.rate)
	d.t += dt
	beep := d.tone.heard(samples)
	if d.talking(samples) && !d.tone.on() {
		d.said += dt
		d.quiet = 0
	} else {
		d.quiet += dt
	}
	if d.answer == Machine {
		switch {
		case beep:
			d.over = true
			return []string{Beep}
		case d.quiet >= greetingOver || d.t >= greetingMost:
			d.over = true
			return []string{Ended}
		}
		return nil
	}
	d.audio = append(d.audio, samples...)
	// A beep after talking is a voicemail's. One before anybody talked may be the phone network's.
	if beep && d.said > 0 {
		d.decide(Machine)
		d.over = true
		return []string{Machine, Beep}
	}
	if d.tone.on() && d.t < noAnswer {
		return nil // it may be the beep: wait for the rest of it
	}
	if a := d.look(); a != "" {
		d.decide(a)
		return []string{a}
	}
	return nil
}

func (d *Detector) decide(a string) { d.answer, d.audio = a, nil }

func (d *Detector) look() string {
	if d.said == 0 {
		if d.t >= noVoice {
			return NotSure
		}
		return ""
	}
	wait := pause
	if d.said > longTalk {
		wait = longPause
	}
	waiting := d.quiet >= wait
	if d.said > d.looked && (waiting || d.said >= max(firstLook, d.looked+lookEvery)) || d.t >= noAnswer {
		d.looked = d.said
		switch kind := Kind(d.words(d.audio)); kind {
		case Machine, NotSure:
			return kind
		default:
			d.hint = kind == hint
		}
	}
	switch {
	case d.t >= noAnswer:
		return NotSure
	case d.hint && d.quiet >= hintPause:
		return NotSure
	case !d.hint && waiting:
		return Human
	}
	return ""
}

const hint = "hint"

// What voicemails say and people who answer do not, in English and Spanish, without accents or punctuation.
var voicemail = []string{
	"leave a message", "leave me a message", "leave your message", "leave us a message", "leave a brief message", "leave a detailed message",
	"leave a short message", "leave a voicemail", "leave me a voicemail", "leave your name", "leave a name", "leave your number", "leave your phone number",
	"leave the message", "leave message", "record your message", "record a message", "recording your message",
	"after the tone", "at the tone", "after the beep", "at the beep", "sound of the tone", "sound of the beep", "hear the tone", "hear the beep",
	"voicemail box", "voice mailbox", "mailbox is full", "mailbox of", "mailbox belonging", "mailbox has not", "mailbox that has not", "mailbox for", "voice mail box",
	"reached the voicemail", "reached the voice mail", "reached my voicemail", "voicemail of", "voicemail for", "voice mail of", "automated voice messag", "automatic voice messag",
	"voice messaging system", "voice message system", "has been forwarded to", "been forwarded to voice", "is being forwarded",
	"get to my phone", "answer your call",
	"person you are trying to reach", "person you're trying to reach", "person you are calling", "person you have called", "party you are trying to reach",
	"subscriber you have", "customer you are", "customer you have", "wireless customer", "get back to you as soon", "call you back as soon", "return your call as soon",
	"number you have dialed", "number you have reached", "number you dialed", "has been disconnected", "no longer in service", "not in service",
	"deje su mensaje", "deja tu mensaje", "deje un mensaje", "deja un mensaje", "dejar un mensaje", "deje su nombre", "deja tu nombre", "dejame un mensaje", "dejeme un mensaje", "dejenos un mensaje",
	"dejanos un mensaje", "deje su recado", "grabe su mensaje", "graba tu mensaje", "despues del tono", "despues de la senal", "despues del bip", "al escuchar el tono", "al oir el tono", "oir la senal", "escuchar la senal",
	"buzon de voz", "buzon de mensajes", "correo de voz", "contestador automatico", "sistema de mensajes", "sera transferida", "ha sido transferida", "no puedo contestar", "no puedo atender",
	"no podemos atender", "no podemos contestar", "persona a la que llama", "persona que usted llama", "persona que llama no", "numero que usted marco", "numero que usted ha marcado", "numero que marco",
}

// Words that often start a voicemail's greeting but that a person, at a business or answering for someone else, says too ("he can't
// come to the phone"; "right now" is left out, as it goes with the others in what people say). Two of them
// are a voicemail; one waits a little longer for the rest.
var hints = []string{
	"you've reached", "you have reached", "youve reached", "you reached", "not available", "unavailable", "come to the phone", "get to the phone", "take your call", "missed your call", "out of the office", "office is closed",
	"currently closed", "our office hours", "business hours", "return your call", "get back to you", "voicemail", "voice mail", "mailbox", "leave a", "your call has been", "your call is",
	"se ha comunicado con", "te has comunicado con", "ha llamado a", "no esta disponible", "no estoy disponible", "no se encuentra disponible", "no puede contestar", "le devolvere", "te devolvere", "le regresare", "lo antes posible", "horario de atencion",
}

// Assistants that screen calls and phone menus: the caller talks to them or hangs up, so they are put through.
var screening = []string{
	"screening", "reason for calling", "reason for your call", "stay on the line", "who is calling", "who's calling", "if this person is available", "state your name", "say your name",
	"press one", "press 1", "press two", "press 2", "press zero", "press 0", "press star", "press pound", "dial by name", "main menu", "listen carefully", "menu options", "para espanol", "the following options",
	"motivo de su llamada", "motivo de tu llamada", "permanezca en la linea", "quien llama", "diga su nombre", "oprima", "presione", "marque uno", "marque 1", "menu principal",
}

// Someone who answers for another person offers to take the message.
var offers = []string{"do you want to", "you want to leave", "would you like", "can i take", "can i have him", "can i have her", "may i take", "want me to", "quiere dejar", "quieres dejar", "gusta dejar", "desea dejar"}

var plain = strings.NewReplacer("’", "'", "á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "-", " ", ".", " ", ",", " ", "?", " ", "!", " ", "¿", " ", "¡", " ", ";", " ", ":", " ")

// Kind is what words heard at the start of a call are: Machine, NotSure for a menu or a screening assistant, hint when a voicemail may
// be starting, or "" for anything else.
func Kind(text string) string {
	text = " " + strings.Join(strings.Fields(plain.Replace(strings.ToLower(text))), " ")
	has := func(list []string) (n int) {
		for _, p := range list {
			if strings.Contains(text, " "+p) {
				n++
			}
		}
		return n
	}
	switch {
	case has(screening) > 0:
		return NotSure
	case has(offers) > 0:
		return ""
	case has(voicemail) > 0, has(hints) > 1:
		return Machine
	case has(hints) > 0:
		return hint
	}
	return ""
}

// tone finds a beep: one steady pitch and nothing else for a fifth of a second. A key's or the network's two pitches at once are not one.
type tone struct {
	rate   int
	left   []float32
	pitch  float64
	run    int
	raised bool
}

const (
	toneWindow = 0.05 // seconds looked at at a time
	toneRuns   = 4    // windows in a row
	toneLow    = 420.0
	toneHigh   = 2600.0
	toneStep   = 7.0  // Hz between the pitches tried
	toneShare  = 0.85 // of the window's energy in the one pitch
	toneDrift  = 15.0 // Hz it may move
	toneLevel  = 0.01 // quieter than this is not a beep
)

// on says whether a steady pitch is sounding.
func (b *tone) on() bool { return b.run >= 2 }

// heard says whether a beep has just been recognised.
func (b *tone) heard(samples []float32) (now bool) {
	b.left = append(b.left, samples...)
	n := int(toneWindow * float64(b.rate))
	for len(b.left) >= n {
		pitch, pure := b.look(b.left[:n])
		b.left = b.left[n:]
		switch {
		case !pure:
			b.run, b.raised = 0, false
		case b.run > 0 && math.Abs(pitch-b.pitch) > toneDrift:
			b.run, b.pitch, b.raised = 1, pitch, false
		default:
			b.run++
			b.pitch = pitch
		}
		if b.run >= toneRuns && !b.raised {
			b.raised, now = true, true
		}
	}
	return now
}

func (b *tone) look(x []float32) (pitch float64, pure bool) {
	var energy float64
	for _, s := range x {
		energy += float64(s) * float64(s)
	}
	if energy/float64(len(x)) < toneLevel*toneLevel {
		return 0, false
	}
	best := 0.0
	for f := toneLow; f <= toneHigh; f += toneStep {
		c := 2 * math.Cos(2*math.Pi*f/float64(b.rate))
		var s1, s2 float64
		for _, s := range x {
			s1, s2 = float64(s)+c*s1-s2, s1
		}
		if p := s1*s1 + s2*s2 - c*s1*s2; p > best {
			best, pitch = p, f
		}
	}
	return pitch, 2*best/(float64(len(x))*energy) >= toneShare
}
