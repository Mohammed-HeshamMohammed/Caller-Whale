// speech-engine is Caller Whale's own speech engine: live captions of both sides of a call, a more accurate second pass, and
// translation, all on our own server (Go around sherpa-onnx's and CTranslate2's C++). See ../../README.md.
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"callerwhale/speech-engine/detect"
	"callerwhale/speech-engine/hear"
	"callerwhale/speech-engine/pace"
	"callerwhale/speech-engine/server"
	"callerwhale/speech-engine/translate"
)

type settings struct {
	token, dialer, models   string
	port, maxCalls, threads int
	refresh                 float64
}

func fromEnv(env func(string) string) (settings, error) {
	s := settings{token: strings.TrimSpace(env("CAPTIONS_TOKEN")), dialer: strings.TrimRight(strings.TrimSpace(env("DIALER_URL")), "/"),
		models: "/models", port: 8130, maxCalls: 40, threads: 2, refresh: 1.0}
	if len(s.token) < 32 || s.dialer == "" {
		return s, errors.New("set CAPTIONS_TOKEN (at least 32 characters, the dialer's too) and DIALER_URL (the dialer's phone webhooks address)")
	}
	if v := strings.TrimSpace(env("SPEECH_MODELS")); v != "" {
		s.models = v
	}
	for name, p := range map[string]*int{"PORT": &s.port, "CAPTIONS_MAX_CALLS": &s.maxCalls, "CAPTIONS_THREADS": &s.threads} {
		if v := strings.TrimSpace(env(name)); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return s, fmt.Errorf("%s is a whole number above 0", name)
			}
			*p = n
		}
	}
	if v := strings.TrimSpace(env("CAPTIONS_REFRESH_SECONDS")); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 10 {
			return s, errors.New("CAPTIONS_REFRESH_SECONDS is seconds from 0 (no refresh) to 10")
		}
		s.refresh = f
	}
	return s, nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// withQuick loads the language's small recogniser (<lang>-quick) when the image has it.
func withQuick(m *hear.Models, models, lang, about string) (string, error) {
	dir := filepath.Join(models, lang+"-quick")
	if !exists(dir) {
		return about, nil
	}
	var err error
	m.Quick, err = hear.LoadFinish(dir, 1)
	return about + " and the quick one", err
}

// detector tells a voicemail from a person on one call: the voice activity detector, and the accurate model for the words.
type detector struct {
	*detect.Detector
	talking *hear.Talking
}

func (d detector) Close() { d.talking.Close() }

func newDetector(m *hear.Models) func(int) server.Detector {
	return func(rate int) server.Detector {
		t := hear.NewTalking(m.VAD, rate)
		return detector{detect.New(rate, t.Hear, func(x []float32) string { return m.Words(rate, x) }), t}
	}
}

func main() {
	log.SetFlags(0)
	// "speech-engine -check" opens every model and leaves. The image's build runs it as the user the engine runs as, so models that
	// cannot be opened stop the build and never reach the server. It needs no settings.
	check := len(os.Args) == 2 && os.Args[1] == "-check"
	s, err := fromEnv(os.Getenv)
	if err != nil && !check {
		log.Fatal(err)
	}
	work := make(chan struct{}, s.threads)
	paced := pace.New(pace.Host("/proc"))
	langs := map[string]func(int) server.Listener{}
	var loaded []string
	var tells func(int) server.Detector
	for lang := range server.Languages {
		dir, final, vad := filepath.Join(s.models, lang), filepath.Join(s.models, lang+"-final"), filepath.Join(s.models, "vad", "silero_vad.onnx")
		if !exists(dir) {
			// A language with no streaming model is heard with the voice activity detector and its accurate model alone.
			if !exists(final) || !exists(vad) {
				continue
			}
			m := &hear.Models{Work: work, Pace: paced}
			if m.VAD, err = hear.LoadVAD(vad); err != nil {
				log.Fatal(err)
			}
			if m.Finish, err = hear.LoadFinish(final, 1); err != nil {
				log.Fatal(err)
			}
			about := lang + " with the voice activity detector and the accurate model"
			if about, err = withQuick(m, s.models, lang, about); err != nil {
				log.Fatal(err)
			}
			// Its accurate model (Parakeet v3) knows English and 24 other languages too, so whoever answers is understood, whatever the
			// agency's language.
			tells = newDetector(m)
			refresh := s.refresh
			langs[lang] = func(rate int) server.Listener { return hear.NewVADListener(m, rate, refresh) }
			loaded = append(loaded, about)
			continue
		}
		m := &hear.Models{Work: work, Pace: paced}
		if m.Live, err = hear.LoadLive(dir, 1); err != nil {
			log.Fatal(err)
		}
		about := lang
		if d := final; exists(d) {
			if m.Finish, err = hear.LoadFinish(d, 1); err != nil {
				log.Fatal(err)
			}
			about += " with the second pass"
		} else if d := filepath.Join(s.models, "punct-"+lang); exists(d) {
			if m.Punct, err = hear.LoadPunct(d); err != nil {
				log.Fatal(err)
			}
			about += " with punctuation"
		}
		if about, err = withQuick(m, s.models, lang, about); err != nil {
			log.Fatal(err)
		}
		refresh := s.refresh
		langs[lang] = func(rate int) server.Listener { return hear.NewListener(m, rate, refresh) }
		loaded = append(loaded, about)
	}
	if len(langs) == 0 {
		log.Fatalf("no language model under %s (en, es)", s.models)
	}
	pairs := map[string]server.Translator{}
	if d := filepath.Join(s.models, "translate"); exists(d) {
		found, err := translate.LoadPairs(d, 1)
		if err != nil {
			log.Fatal(err)
		}
		for p, t := range found {
			pairs[p] = t
		}
	}
	e := &server.Engine{Token: s.token, DialerURL: s.dialer, MaxCalls: s.maxCalls, Languages: langs, Translators: pairs, Detect: tells,
		Client: &http.Client{Timeout: 5 * time.Second}, Now: time.Now, Level: func() string { return paced.Level().Name }}
	names := []string{}
	for p := range pairs {
		names = append(names, p)
	}
	translations := strings.Join(append(names, "none")[:max(1, len(names))], ", ")
	if check {
		log.Printf("every model opens: captions in %s; translations %s", strings.Join(loaded, ", "), translations)
		return
	}
	log.Printf("speech engine on :%d: captions in %s; translations %s; live words refreshed every %.1f s", s.port,
		strings.Join(loaded, ", "), translations, s.refresh)
	srv := &http.Server{Addr: ":" + strconv.Itoa(s.port), Handler: e, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
