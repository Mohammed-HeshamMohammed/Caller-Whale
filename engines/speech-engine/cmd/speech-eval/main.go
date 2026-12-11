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
)

var notWord = regexp.MustCompile(`[^a-z' ]`)

func norm(t string) []string {
	t = strings.ReplaceAll(strings.ToLower(t), "4127", "forty one twenty seven")
	return strings.Fields(notWord.ReplaceAllString(strings.ReplaceAll(t, "-", " "), " "))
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
	punct := flag.String("punct", "", "the punctuation model folder")
	refresh := flag.Float64("refresh", 0, "seconds between refreshes of the live words (0: none)")
	flag.Parse()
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
	if m.Live, err = hear.LoadLive(*live, 1); err != nil {
		panic(err)
	}
	if *finish != "" {
		if m.Finish, err = hear.LoadFinish(*finish, 1); err != nil {
			panic(err)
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
		l := hear.NewListener(m, 8000, *refresh)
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
