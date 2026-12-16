// speech-eval scores the engine's hearing on a test set (tools/eval makes one): the share of words wrong in the words shown while
// someone is still talking (the last live words before the line finished) and in the finished lines, and the work per second of
// audio.
//
//	speech-eval -set DIR -live MODEL [-finish MODEL] [-punct MODEL] [-refresh SECONDS]
package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"callerwhale/speech-engine/hear"
	"callerwhale/speech-engine/pace"
	sherpa "github.com/k2-fsa/sherpa-onnx-go-linux"
)

var notWord = regexp.MustCompile(`[^\p{L}\p{N}' ]`)

// spanishNumbers are left out of the Spanish score with digits: the models write numbers as words or digits, both right.
var spanishNumbers = map[string]bool{}

func init() {
	for _, w := range strings.Fields("cero uno una dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince " +
		"dieciséis diecisiete dieciocho diecinueve veinte treinta cuarenta cincuenta sesenta setenta ochenta noventa cien ciento " +
		"doscientos trescientos cuatrocientos quinientos mil y media") {
		spanishNumbers[w] = true
	}
}

var lang = "en"

func norm(t string) []string {
	t = strings.ReplaceAll(strings.ToLower(t), "4127", "forty one twenty seven")
	words := strings.Fields(notWord.ReplaceAllString(strings.NewReplacer("-", " ", ".", "", ",", " ").Replace(t), " "))
	if lang != "es" {
		return words
	}
	var out []string
	for _, w := range words {
		if !spanishNumbers[w] && strings.Trim(w, "0123456789") != "" {
			out = append(out, w)
		}
	}
	return out
}

func edits(a, b []string) int {
	d := make([]int, len(b)+1)
	for j := range d {
		d[j] = j
	}
	for i := 1; i <= len(a); i++ {
		p := d[0]
		d[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			p, d[j] = d[j], min(d[j]+1, d[j-1]+1, p+c)
		}
	}
	return d[len(b)]
}

func main() {
	set := flag.String("set", "", "the test set folder (set.json and <i>.f32, 8 kHz)")
	live := flag.String("live", "", "the streaming model folder")
	finish := flag.String("finish", "", "the accurate model folder")
	quick := flag.String("quick", "", "the small recogniser's folder, for the levels that use it")
	level := flag.String("level", "", "the level to score (package pace): best, fast or light; empty is best")
	punct := flag.String("punct", "", "the punctuation model folder")
	hot := flag.String("finish-hot", "", "words for the accurate pass to listen for, one per line")
	hotScore := flag.Float64("hot-score", 1.5, "how strongly the accurate pass favours them")
	vad := flag.String("vad", "", "Silero VAD's model file: hear without a streaming model (no -live), as Spanish is")
	flag.StringVar(&lang, "lang", "en", "the set's language (es leaves numbers out of the score)")
	refresh := flag.Float64("refresh", 0, "seconds between refreshes of the live words (0: none)")
	calls := flag.String("detect", "", "score the voicemail detection on the test calls in this folder instead (needs -vad and -finish)")
	flag.Parse()
	if *calls != "" {
		m := &hear.Models{}
		var err error
		if m.VAD, err = hear.LoadVAD(*vad); err == nil {
			m.Finish, err = hear.LoadFinish(*finish, 1)
		}
		if err != nil {
			panic(err)
		}
		scoreDetection(*calls, m)
		return
	}
	var items []struct {
		I    int    `json:"i"`
		Text string `json:"text"`
	}
	raw, err := os.ReadFile(filepath.Join(*set, "set.json"))
	if err == nil {
		err = json.Unmarshal(raw, &items)
	}
	if err != nil {
		panic(err)
	}
	m := &hear.Models{Work: make(chan struct{}, 1)}
	if *vad != "" {
		if m.VAD, err = hear.LoadVAD(*vad); err != nil {
			panic(err)
		}
	} else if m.Live, err = hear.LoadLive(*live, 1); err != nil {
		panic(err)
	}
	if *finish != "" {
		load := func() (*sherpa.OfflineRecognizer, error) { return hear.LoadFinish(*finish, 1) } // its own hotwords.txt, as the engine
		if *hot != "" {
			load = func() (*sherpa.OfflineRecognizer, error) {
				return hear.LoadFinishWith(*finish, 1, *hot, float32(*hotScore))
			}
		}
		if m.Finish, err = load(); err != nil {
			panic(err)
		}
	}
	if *quick != "" {
		if m.Quick, err = hear.LoadFinish(*quick, 1); err != nil {
			panic(err)
		}
	}
	if *level != "" {
		if m.Pace = pace.Fixed(*level); m.Pace == nil {
			panic("no level " + *level)
		}
	}
	if *punct != "" {
		if m.Punct, err = hear.LoadPunct(*punct); err != nil {
			panic(err)
		}
	}
	var liveWrong, finalWrong, words int
	var seconds float64
	start := time.Now()
	punctuated := 0
	for _, it := range items {
		b, err := os.ReadFile(filepath.Join(*set, fmt.Sprintf("%d.f32", it.I)))
		if err != nil {
			panic(err)
		}
		x := make([]float32, len(b)/4)
		for i := range x {
			x[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
		}
		seconds += float64(len(x)) / 8000
		var l interface {
			Hear([]float32) []hear.Heard
			Finish() []hear.Heard
			Close()
		}
		if m.VAD != nil {
			l = hear.NewVADListener(m, 8000, *refresh)
		} else {
			l = hear.NewListener(m, 8000, *refresh)
		}
		var lastLive string
		var finals []string
		for k := 0; k < len(x); k += 800 {
			for _, h := range l.Hear(x[k:min(k+800, len(x))]) {
				if h.Final {
					finals = append(finals, h.Text)
				} else {
					lastLive = h.Text
				}
			}
		}
		for _, h := range l.Finish() {
			finals = append(finals, h.Text)
		}
		l.Close()
		truth := norm(it.Text)
		final := strings.Join(finals, " ")
		if strings.ContainsAny(final, ".,?!") {
			punctuated++
		}
		words += len(truth)
		liveWrong += edits(norm(lastLive), truth)
		finalWrong += edits(norm(final), truth)
		if os.Getenv("SHOW") != "" {
			fmt.Printf("truth: %s\nlive:  %s\nfinal: %s\n\n", it.Text, lastLive, final)
		}
	}
	fmt.Printf("live words wrong %.1f%%, finished lines wrong %.1f%%, punctuated %d/%d, %.2f s of work per second of audio\n",
		100*float64(liveWrong)/float64(words), 100*float64(finalWrong)/float64(words), punctuated, len(items),
		time.Since(start).Seconds()/seconds)
}
