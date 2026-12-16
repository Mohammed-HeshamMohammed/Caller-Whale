// Package hear turns one side of a call into caption lines, on our own server: sherpa-onnx's C++ recognisers through its Go
// binding.
//
//   - Live words: a streaming recogniser hears the audio as it comes and answers the words of the line still being said.
//   - Refreshed live words: about once a second, the line so far is heard again by the accurate model (the second pass), and the
//     shown words become its words plus whatever the streaming recogniser heard since. The words people read while someone is
//     still talking are then nearly as good as the finished line, instead of about one word in four wrong.
//   - Finished lines: when the speaker pauses, the whole line is heard again by the accurate model (NVIDIA's Parakeet TDT for
//     English, which also writes punctuation and capitals). Without one, an English line gets punctuation from sherpa-onnx's
//     punctuation model.
package hear

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	sherpa "github.com/k2-fsa/sherpa-onnx-go-linux"

	"callerwhale/speech-engine/pace"
)

// Heard is a line: the words still being said (Final false) or a finished line.
type Heard struct {
	Text       string
	Final      bool
	Confidence *float64
}

// Models are one language's recognisers, shared by every call in that language.
type Models struct {
	Live   *sherpa.OnlineRecognizer
	Finish *sherpa.OfflineRecognizer // the accurate pass; nil when the language has none
	Quick  *sherpa.OfflineRecognizer // a small one that costs a fraction of it; nil: the accurate pass does its work
	Punct  *sherpa.OnlinePunctuation // punctuation for lines the accurate pass did not write; nil when none
	Work   chan struct{}             // limits how many model passes run at once, across all calls
	VAD    *sherpa.VadModelConfig    // for a language heard without a streaming model (VADListener); nil otherwise
	Pace   *pace.Pace                // which of the two hears what on this server now; nil: the accurate one hears everything
	mu     sync.Mutex
}

func modelFile(dir, part string, preferInt8 bool) (string, error) {
	found, _ := filepath.Glob(filepath.Join(dir, part+"*.onnx"))
	sort.Strings(found)
	var small, full []string
	for _, f := range found {
		if strings.HasSuffix(f, ".int8.onnx") {
			small = append(small, f)
		} else {
			full = append(full, f)
		}
	}
	switch {
	case preferInt8 && len(small) > 0:
		return small[0], nil
	case len(full) > 0:
		return full[0], nil
	case len(small) > 0:
		return small[0], nil
	}
	return "", fmt.Errorf("no %s*.onnx in %s", part, dir)
}

// LoadLive loads a streaming transducer folder (tokens.txt, encoder, decoder, joiner).
func LoadLive(dir string, threads int) (*sherpa.OnlineRecognizer, error) {
	enc, err := modelFile(dir, "encoder", true)
	if err != nil {
		return nil, err
	}
	dec, err := modelFile(dir, "decoder", false)
	if err != nil {
		return nil, err
	}
	join, err := modelFile(dir, "joiner", true)
	if err != nil {
		return nil, err
	}
	c := sherpa.OnlineRecognizerConfig{}
	c.FeatConfig = sherpa.FeatureConfig{SampleRate: 16000, FeatureDim: 80}
	c.ModelConfig.Transducer = sherpa.OnlineTransducerModelConfig{Encoder: enc, Decoder: dec, Joiner: join}
	c.ModelConfig.Tokens = filepath.Join(dir, "tokens.txt")
	c.ModelConfig.NumThreads = threads
	c.ModelConfig.Provider = "cpu"
	c.DecodingMethod = "greedy_search"
	// A line ends after 0.8 s of quiet once something was said, 2 s of quiet before anything, or 20 s of speech.
	c.EnableEndpoint = 1
	c.Rule1MinTrailingSilence, c.Rule2MinTrailingSilence, c.Rule3MinUtteranceLength = 2.0, 0.8, 20.0
	r := sherpa.NewOnlineRecognizer(&c)
	if r == nil {
		return nil, fmt.Errorf("could not load the live model in %s", dir)
	}
	return r, nil
}

// LoadFinish loads the accurate pass: an offline NeMo transducer folder such as Parakeet TDT 0.6B.
// A hotwords.txt beside the model (and its bpe.vocab) is listened for at hotwordsScore: for English, the real-estate words that
// Parakeet mishears without it (README.md).
func LoadFinish(dir string, threads int) (*sherpa.OfflineRecognizer, error) {
	words := filepath.Join(dir, "hotwords.txt")
	if _, err := os.Stat(words); err != nil {
		words = ""
	} else if _, err := os.Stat(filepath.Join(dir, "bpe.vocab")); err != nil {
		words = ""
	}
	return LoadFinishWith(dir, threads, words, hotwordsScore)
}

// hotwordsScore is how strongly the word list counts: at 1.0 the real-estate set's finished lines went from 14.9% to 13.6% of words
// wrong and the general set stayed at 7.4%; at 1.5 the general set got worse (8.1%), at 3 the words took over whole lines.
const hotwordsScore = 1.0

// LoadFinishWith is LoadFinish with a list of words to listen for (one per line, in capitals) and how strongly: the pass then
// searches several paths (modified beam search) and favours those words. It needs the model's bpe.vocab beside tokens.txt.
func LoadFinishWith(dir string, threads int, hotwords string, score float32) (*sherpa.OfflineRecognizer, error) {
	var files [3]string
	for i, part := range []string{"encoder", "decoder", "joiner"} {
		f, err := modelFile(dir, part, true)
		if err != nil {
			return nil, err
		}
		files[i] = f
	}
	c := sherpa.OfflineRecognizerConfig{}
	c.FeatConfig = sherpa.FeatureConfig{SampleRate: 16000, FeatureDim: 80}
	c.ModelConfig.Transducer = sherpa.OfflineTransducerModelConfig{Encoder: files[0], Decoder: files[1], Joiner: files[2]}
	c.ModelConfig.Tokens = filepath.Join(dir, "tokens.txt")
	c.ModelConfig.NumThreads = threads
	c.ModelConfig.Provider = "cpu"
	c.ModelConfig.ModelType = "nemo_transducer"
	c.DecodingMethod = "greedy_search"
	if hotwords != "" {
		c.DecodingMethod, c.MaxActivePaths, c.HotwordsFile, c.HotwordsScore = "modified_beam_search", 4, hotwords, score
		c.ModelConfig.ModelingUnit, c.ModelConfig.BpeVocab = "bpe", filepath.Join(dir, "bpe.vocab")
	}
	r := sherpa.NewOfflineRecognizer(&c)
	if r == nil {
		return nil, fmt.Errorf("could not load the accurate model in %s", dir)
	}
	return r, nil
}

// LoadPunct loads sherpa-onnx's online English punctuation model folder.
func LoadPunct(dir string) (*sherpa.OnlinePunctuation, error) {
	model, err := modelFile(dir, "model", true)
	if err != nil {
		return nil, err
	}
	c := sherpa.OnlinePunctuationConfig{}
	c.Model = sherpa.OnlinePunctuationModelConfig{CnnBilstm: model, BpeVocab: filepath.Join(dir, "bpe.vocab"), NumThreads: 1, Provider: "cpu"}
	if _, err := os.Stat(c.Model.BpeVocab); err != nil {
		return nil, fmt.Errorf("no bpe.vocab in %s", dir)
	}
	p := sherpa.NewOnlinePunctuation(&c)
	if p == nil {
		return nil, fmt.Errorf("could not load the punctuation model in %s", dir)
	}
	return p, nil
}

// tryWork runs f only when a model pass is free now: the live words' refresh is a nicety, skipped while the server is busy so
// finished lines never wait for it.
func (m *Models) tryWork(f func()) bool {
	if m.Work == nil {
		f()
		return true
	}
	select {
	case m.Work <- struct{}{}:
		defer func() { <-m.Work }()
		f()
		return true
	default:
		return false
	}
}

func (m *Models) work(f func()) {
	if m.Work != nil {
		m.Work <- struct{}{}
		defer func() { <-m.Work }()
	}
	f()
}

// pick is the recogniser for a line still being said, or for a finished one, at a level.
func (m *Models) pick(level pace.Level, final bool) *sherpa.OfflineRecognizer {
	if m.Quick != nil && (final && level.QuickFinal || !final && level.QuickLive) {
		return m.Quick
	}
	return m.Finish
}

// again hears samples (at rate) once more with a recogniser (pick): its words and how sure it was, or "" when it heard nothing. With
// onlyIfFree, it hears nothing (ok false) while every model pass is taken.
func (m *Models) again(r *sherpa.OfflineRecognizer, rate int, samples []float32, onlyIfFree bool) (text string, conf *float64, ok bool) {
	if r == nil {
		return "", nil, true
	}
	run := m.work
	if onlyIfFree {
		run = func(f func()) { ok = m.tryWork(f) }
	} else {
		ok = true
	}
	run(func() {
		s := sherpa.NewOfflineStream(r)
		defer sherpa.DeleteOfflineStream(s)
		s.AcceptWaveform(rate, samples)
		r.Decode(s)
		got := s.GetResult()
		text = Tidy(got.Text)
		if len(got.YsLogProbs) > 0 {
			sum := 0.0
			for _, p := range got.YsLogProbs {
				sum += float64(p)
			}
			c := math.Round(math.Min(1, math.Max(0, math.Exp(sum/float64(len(got.YsLogProbs)))))*1000) / 1000
			conf = &c
		}
	})
	return text, conf, ok
}

// Words are the words in samples (at rate), by the accurate model, or the quick one of a language without it.
func (m *Models) Words(rate int, samples []float32) string {
	r := m.Finish
	if r == nil {
		r = m.Quick
	}
	text, _, _ := m.again(r, rate, samples, false)
	return text
}

func (m *Models) punctuate(text string) string {
	if m.Punct == nil || text == "" {
		return text
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Punct.AddPunct(strings.ToLower(text))
}

// Tidy writes a line in sentence case when a model wrote it in capitals (which reads as shouting), and trims its spaces.
func Tidy(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	text = stuckDollar.ReplaceAllString(text, "$1 $$") // Parakeet writes "are$200": a space goes before the amount
	if text == "" || text != strings.ToUpper(text) || !strings.ContainsFunc(text, unicode.IsLetter) {
		return text
	}
	words := strings.Split(strings.ToLower(text), " ")
	for i, w := range words {
		if w == "i" || strings.HasPrefix(w, "i'") {
			words[i] = "I" + w[1:]
		}
	}
	out := strings.Join(words, " ")
	r := []rune(out)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

var stuckDollar = regexp.MustCompile(`(\pL)\$`)

// maxRefreshSeconds: lines longer than this keep the live words without refreshes (rare: a line ends after 20 s of speech).
const maxRefreshSeconds = 12

// refreshBackoff: after a refresh that took d, the line must grow by this many times d of speech before the next one. A refresh
// hears the whole line so far, so on a busy or slow server each one takes longer than the last; spacing them by their own cost keeps
// a side from falling behind its own audio, which would hold up its finished line. On a fast server the interval set wins. Twice
// d caught up as well but made Spanish live words worse (5.9% of words wrong against 3.4%) on the test set.
const refreshBackoff = 1

// nextRefresh is how many samples of new speech the next refresh waits for, after one that took took.
func nextRefresh(refresh, rate int, took time.Duration) int {
	if w := int(refreshBackoff * took.Seconds() * float64(rate)); w > refresh {
		return w
	}
	return refresh
}

// Listener is one side of one call. It is used by one goroutine at a time.
type Listener struct {
	m       *Models
	rate    int
	stream  *sherpa.OnlineStream
	line    []float32 // the audio of the line being said
	shown   string
	refresh int                       // samples of new speech between refreshes of the live words; 0: no refresh
	upTo    int                       // samples of the line the last refresh heard
	wait    int                       // samples of new speech the next refresh waits for (nextRefresh)
	better  string                    // what the last refresh heard
	betterS float32                   // where the last refresh ended, in seconds into the line
	by      *sherpa.OfflineRecognizer // which recogniser the last refresh used
	conf    *float64                  // and how sure it was
	pace    pace.Side
}

// NewListener starts one side of a call. refreshSeconds is how often the live words are heard again by the accurate pass (0:
// never).
func NewListener(m *Models, rate int, refreshSeconds float64) *Listener {
	l := &Listener{m: m, rate: rate, stream: sherpa.NewOnlineStream(m.Live), pace: m.Pace.Side()}
	if (m.Finish != nil || m.Quick != nil) && refreshSeconds > 0 {
		l.refresh = int(refreshSeconds * float64(rate))
	}
	return l
}

// Behind tells the side how much of its audio waits to be heard.
func (l *Listener) Behind(d time.Duration) { l.pace.Behind(d) }

// Choose keeps the side at the level picked for the call ("": the one that fits the server).
func (l *Listener) Choose(level string) { l.pace.Choose(level) }

// Close frees the listener's stream.
func (l *Listener) Close() {
	if l.stream != nil {
		sherpa.DeleteOnlineStream(l.stream)
		l.stream = nil
	}
}

// liveWords is the streaming recogniser's words of the line, each with the second it started, from its tokens.
func liveWords(r *sherpa.OnlineRecognizerResult) ([]string, []float32) {
	var words []string
	var starts []float32
	for i, tok := range r.Tokens {
		at := float32(0)
		if i < len(r.Timestamps) {
			at = r.Timestamps[i]
		}
		if strings.HasPrefix(tok, "▁") || len(words) == 0 {
			words = append(words, strings.TrimPrefix(tok, "▁"))
			starts = append(starts, at)
		} else {
			words[len(words)-1] += tok
		}
	}
	return words, starts
}

// Hear takes more audio and answers the line still being said when its words changed, then a finished line when the speaker
// paused.
func (l *Listener) Hear(samples []float32) []Heard {
	l.stream.AcceptWaveform(l.rate, samples)
	l.line = append(l.line, samples...)
	l.m.work(func() {
		for l.m.Live.IsReady(l.stream) {
			l.m.Live.Decode(l.stream)
		}
	})
	r := l.m.Live.GetResult(l.stream)
	if l.m.Live.IsEndpoint(l.stream) {
		var out []Heard
		if text := Tidy(r.Text); text != "" {
			out = append(out, l.finished(text, r))
			l.pace.Finished()
		}
		l.m.Live.Reset(l.stream)
		l.restart()
		return out
	}
	text := Tidy(r.Text)
	if text == "" {
		return nil
	}
	// A refresh hears the whole line so far, so it is skipped past maxRefreshSeconds (the work would grow with the line) and while
	// the server is busy or this side is late.
	if l.refresh > 0 && !l.pace.Late() && len(l.line)-l.upTo >= max(l.refresh, l.wait) && len(l.line) <= maxRefreshSeconds*l.rate {
		began := time.Now()
		by := l.m.pick(l.pace.Level(), false)
		if better, conf, ok := l.m.again(by, l.rate, l.line, true); ok {
			l.upTo, l.better, l.betterS = len(l.line), better, float32(len(l.line))/float32(l.rate)
			l.by, l.conf, l.wait = by, conf, nextRefresh(l.refresh, l.rate, time.Since(began))
		}
	}
	if l.better != "" {
		// The accurate words for the line so far, then the live words heard after it (a word that began before the refresh
		// ended is already in its words).
		words, starts := liveWords(r)
		tail := []string{}
		for i, w := range words {
			if starts[i] >= l.betterS-0.05 {
				tail = append(tail, w)
			}
		}
		text = strings.TrimSpace(strings.TrimRight(l.better, ".?!") + " " + strings.ToLower(strings.Join(overlap(l.better, tail), " ")))
	}
	if text == l.shown {
		return nil
	}
	l.shown = text
	return []Heard{{Text: text}}
}

func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// overlap drops the first live words that repeat the refreshed words' last word: a word said across the refresh is in both,
// sometimes split differently ("tomorrow" and "to morrow").
func overlap(better string, tail []string) []string {
	f := strings.Fields(better)
	if len(f) == 0 {
		return tail
	}
	last := letters(f[len(f)-1])
	for k := min(3, len(tail)); k >= 1; k-- {
		if joined := letters(strings.Join(tail[:k], "")); joined != "" && joined == last {
			return tail[k:]
		}
	}
	return tail
}

// wordEnd: the live recogniser says when a word begins; this many seconds later it has surely been said.
const wordEnd = 0.6

// finished is the line once the speaker paused, heard once more. When the last refresh already heard all of it, with the recogniser
// that would hear it now, its words are the finished line and no work is done twice.
func (l *Listener) finished(text string, r *sherpa.OnlineRecognizerResult) Heard {
	by := l.m.pick(l.pace.Level(), true)
	if _, starts := liveWords(r); l.better != "" && l.by == by && len(starts) > 0 && starts[len(starts)-1]+wordEnd <= l.betterS {
		return Heard{Text: l.better, Final: true, Confidence: l.conf}
	}
	if by != nil && len(l.line) > 0 {
		if better, conf, _ := l.m.again(by, l.rate, l.line, false); better != "" {
			return Heard{Text: better, Final: true, Confidence: conf}
		}
	}
	return Heard{Text: l.m.punctuate(text), Final: true}
}

func (l *Listener) restart() {
	l.line, l.shown, l.upTo, l.wait, l.better, l.betterS, l.by, l.conf = l.line[:0], "", 0, 0, "", 0, nil, nil
}

// Finish ends the side: whatever was still being said is a finished line.
func (l *Listener) Finish() []Heard {
	l.stream.AcceptWaveform(l.rate, make([]float32, l.rate/2))
	l.stream.InputFinished()
	l.m.work(func() {
		for l.m.Live.IsReady(l.stream) {
			l.m.Live.Decode(l.stream)
		}
	})
	r := l.m.Live.GetResult(l.stream)
	text := Tidy(r.Text)
	defer l.restart()
	if text == "" {
		return nil
	}
	return []Heard{l.finished(text, r)}
}
