package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"callerwhale/speech-engine/detect"
	"callerwhale/speech-engine/hear"
)

// scoreDetection plays test calls (tools/eval/make_greetings.py) to the voicemail detection: what each kind of call was taken for, how far
// into the call it was decided, whether the beep was heard, and the work a call takes. SHOW=1 prints the ones taken wrong.
func scoreDetection(dir string, m *hear.Models) {
	var items []struct {
		I    int      `json:"i"`
		Who  string   `json:"who"`
		Lang string   `json:"lang"`
		Text string   `json:"text"`
		Beep *float64 `json:"beep"`
	}
	raw, err := os.ReadFile(filepath.Join(dir, "set.json"))
	if err == nil {
		err = json.Unmarshal(raw, &items)
	}
	if err != nil {
		panic(err)
	}
	type tally struct {
		n, beeps, beepsHeard, early int
		taken                       map[string]int
		at                          []float64
	}
	kinds := map[string]*tally{}
	var names []string
	var work time.Duration
	for _, it := range items {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d.f32", it.I)))
		if err != nil {
			panic(err)
		}
		x := make([]float32, len(b)/4)
		for i := range x {
			x[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
		}
		kind := it.Who + " " + it.Lang
		k := kinds[kind]
		if k == nil {
			k = &tally{taken: map[string]int{}}
			kinds[kind] = k
			names = append(names, kind)
		}
		k.n++
		talking, heard := hear.NewTalking(m.VAD, 8000), ""
		d := detect.New(8000, talking.Hear, func(x []float32) string { heard = m.Words(8000, x); return heard })
		answer := ""
		began := time.Now()
		for i := 0; i+800 <= len(x); i += 800 {
			for _, a := range d.Hear(x[i : i+800]) {
				at := float64(i+800) / 8000
				switch {
				case answer == "":
					answer = a
					k.taken[a]++
					k.at = append(k.at, at)
				case a == detect.Beep && it.Beep != nil && at >= *it.Beep:
					k.beepsHeard++
				default:
					k.early++ // a beep or an end told while the greeting was still going
					if it.Beep == nil {
						k.early--
					}
				}
			}
		}
		work += time.Since(began)
		talking.Close()
		if answer == detect.Machine && it.Beep != nil {
			k.beeps++
		}
		if os.Getenv("SHOW") != "" && (it.Who == "machine") != (answer == detect.Machine) {
			fmt.Printf("  %s taken for %s: %q heard %q\n", kind, answer, it.Text, heard)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		k := kinds[n]
		sort.Float64s(k.at)
		at := func(q float64) float64 { return k.at[int(q*float64(len(k.at)-1))] }
		fmt.Printf("%-12s %3d calls: %v; decided after %.1f s (half), %.1f s (9 in 10), %.1f s (all); beep heard %d of %d, told too early %d\n",
			n, k.n, k.taken, at(0.5), at(0.9), at(1), k.beepsHeard, k.beeps, k.early)
	}
	fmt.Printf("%.2f s of work a call\n", work.Seconds()/float64(len(items)))
}
