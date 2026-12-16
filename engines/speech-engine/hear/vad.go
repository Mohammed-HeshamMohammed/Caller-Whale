package hear

import (
	"fmt"
	"os"
	"strings"
	"time"

	sherpa "github.com/k2-fsa/sherpa-onnx-go-linux"

	"callerwhale/speech-engine/pace"
)

// A language with no streaming model of its own is heard this way: Silero VAD (MIT) tells when someone starts and stops talking,
// and the accurate model hears the line so far about once a second for the live words, then the whole line when they stop.
// Spanish uses it with NVIDIA Parakeet TDT 0.6B v3 (CC-BY-4.0), so no model of unknown licence is needed.

const (
	vadRate         = 16000
	vadSilence      = 0.6  // seconds of silence that end a line
	vadPreRoll      = 0.8  // seconds kept from before speech was detected (it is noticed up to half a second late), so the first word is not cut
	vadMaxLine      = 20.0 // seconds: a longer line is finished and a new one begun
	vadFirstRefresh = 0.6  // seconds of speech before the first live words
)

// LoadVAD checks Silero VAD's model file and gives the settings each side's detector is made with.
func LoadVAD(path string) (*sherpa.VadModelConfig, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no voice activity model at %s", path)
	}
	c := &sherpa.VadModelConfig{SampleRate: vadRate, NumThreads: 1, Provider: "cpu"}
	c.SileroVad = sherpa.SileroVadModelConfig{Model: path, Threshold: 0.5, MinSilenceDuration: vadSilence, MinSpeechDuration: 0.25,
		WindowSize: 512, MaxSpeechDuration: vadMaxLine}
	return c, nil
}

// VADListener is one side of one call in a language heard without a streaming model. It is used by one goroutine at a time.
type VADListener struct {
	m       *Models
	rate    int
	vad     *sherpa.VoiceActivityDetector
	pre     []float32
	line    []float32
	in      bool
	refresh int
	upTo    int
	wait    int // samples of new speech the next refresh waits for (nextRefresh)
	shown   string
	pace    pace.Side
}

// NewVADListener starts one side of a call; refreshSeconds is how often the live words are heard again (0: only the finished line).
func NewVADListener(m *Models, rate int, refreshSeconds float64) *VADListener {
	return &VADListener{m: m, rate: rate, vad: sherpa.NewVoiceActivityDetector(m.VAD, 30), refresh: int(refreshSeconds * float64(rate)), pace: m.Pace.Side()}
}

// Behind tells the side how much of its audio waits to be heard.
func (l *VADListener) Behind(d time.Duration) { l.pace.Behind(d) }

// Choose keeps the side at the level picked for the call ("": the one that fits the server).
func (l *VADListener) Choose(level string) { l.pace.Choose(level) }

// Close frees the detector.
func (l *VADListener) Close() {
	if l.vad != nil {
		sherpa.DeleteVoiceActivityDetector(l.vad)
		l.vad = nil
	}
}

// to16k is the audio at the detector's rate (phone audio is 8 kHz).
func to16k(x []float32, rate int) []float32 {
	if rate == vadRate || len(x) == 0 {
		return x
	}
	n := len(x) * vadRate / rate
	out := make([]float32, n)
	step := float64(rate) / vadRate
	for i := range out {
		p := float64(i) * step
		j := int(p)
		if j+1 >= len(x) {
			out[i] = x[len(x)-1]
			continue
		}
		f := float32(p - float64(j))
		out[i] = x[j]*(1-f) + x[j+1]*f
	}
	return out
}

// Hear takes more audio and answers the line's live words when they changed, then the finished line when the speaker stopped.
func (l *VADListener) Hear(samples []float32) []Heard {
	l.vad.AcceptWaveform(to16k(samples, l.rate))
	speech := l.vad.IsSpeech()
	for !l.vad.IsEmpty() {
		l.vad.Pop() // the detector's own copies of the speech are not needed: the line is kept here
	}
	if !l.in {
		l.pre = append(l.pre, samples...)
		if keep := int(vadPreRoll * float64(l.rate)); len(l.pre) > keep {
			l.pre = l.pre[len(l.pre)-keep:]
		}
		if !speech {
			return nil
		}
		l.in, l.line, l.pre = true, append(l.line[:0], l.pre...), nil
	} else {
		l.line = append(l.line, samples...)
	}
	if !speech || len(l.line) >= int(vadMaxLine*float64(l.rate)) {
		return l.end()
	}
	first := int(vadFirstRefresh * float64(l.rate))
	due := (l.upTo == 0 && len(l.line) >= first) || (l.upTo > 0 && l.refresh > 0 && len(l.line)-l.upTo >= max(l.refresh, l.wait))
	if !due || l.pace.Late() || len(l.line) > maxRefreshSeconds*l.rate {
		return nil
	}
	began := time.Now()
	text, _, ok := l.m.again(l.m.pick(l.pace.Level(), false), l.rate, l.line, true)
	if !ok {
		return nil
	}
	l.upTo, l.wait = len(l.line), nextRefresh(l.refresh, l.rate, time.Since(began))
	if text = strings.TrimRight(text, "."); text == "" || text == l.shown {
		return nil
	}
	l.shown = text
	return []Heard{{Text: text}}
}

// end finishes the line being said, if any. When the accurate pass hears nothing in the whole line (it sometimes does on a line
// it heard words in a moment before), the last live words are the finished line.
func (l *VADListener) end() []Heard {
	line, shown := l.line, l.shown
	l.in, l.line, l.upTo, l.wait, l.shown = false, nil, 0, 0, ""
	if len(line) == 0 {
		return nil
	}
	text, conf, _ := l.m.again(l.m.pick(l.pace.Level(), true), l.rate, line, false)
	l.pace.Finished()
	if text == "" {
		if shown == "" {
			return nil
		}
		return []Heard{{Text: shown + ".", Final: true}}
	}
	return []Heard{{Text: text, Final: true, Confidence: conf}}
}

// Finish ends the side: whatever was still being said is a finished line.
func (l *VADListener) Finish() []Heard {
	if !l.in {
		return nil
	}
	return l.end()
}

// Talking says, as one side's audio comes, whether someone is talking, for telling a voicemail from a person (package detect). It notices
// a pause sooner than a caption line ends.
type Talking struct {
	vad  *sherpa.VoiceActivityDetector
	rate int
}

// NewTalking starts one side of a call; vad is LoadVAD's.
func NewTalking(vad *sherpa.VadModelConfig, rate int) *Talking {
	c := *vad
	c.SileroVad.MinSilenceDuration, c.SileroVad.MinSpeechDuration = 0.1, 0.1
	return &Talking{vad: sherpa.NewVoiceActivityDetector(&c, 30), rate: rate}
}

// Hear takes the next audio.
func (t *Talking) Hear(samples []float32) bool {
	t.vad.AcceptWaveform(to16k(samples, t.rate))
	for !t.vad.IsEmpty() {
		t.vad.Pop()
	}
	return t.vad.IsSpeech()
}

// Close frees the detector.
func (t *Talking) Close() {
	if t.vad != nil {
		sherpa.DeleteVoiceActivityDetector(t.vad)
		t.vad = nil
	}
}
