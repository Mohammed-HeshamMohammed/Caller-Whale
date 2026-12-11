// Package translate runs a caption line through an open translation model in-process: CTranslate2 and SentencePiece (C++)
// behind a small C bridge (bridge.cc). The include and library paths come from CGO_CXXFLAGS and CGO_LDFLAGS, set by the
// Dockerfile (or by tools/dev-env.sh for a local build).
package translate

/*
#cgo CXXFLAGS: -std=c++17 -O2
#cgo LDFLAGS: -lctranslate2 -lsentencepiece -lstdc++
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"unsafe"
)

// Translator is one language pair, like es-en. It is safe to use from many calls at once.
type Translator struct {
	mu sync.Mutex
	t  *C.cw_translator
}

// Open loads a converted pair folder.
func Open(dir string, threads int) (*Translator, error) {
	cdir := C.CString(dir)
	defer C.free(unsafe.Pointer(cdir))
	var cerr *C.char
	t := C.cw_open(cdir, C.int(threads), &cerr)
	if t == nil {
		return nil, fmt.Errorf("translation model %s: %s", dir, takeError(cerr))
	}
	return &Translator{t: t}, nil
}

// Translate returns one line in the pair's other language.
func (tr *Translator) Translate(text string, beam int) (string, error) {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if tr.t == nil {
		return "", errors.New("translator closed")
	}
	var cerr *C.char
	out := C.cw_translate(tr.t, ctext, C.int(beam), &cerr)
	if out == nil {
		return "", errors.New(takeError(cerr))
	}
	defer C.cw_free(out)
	return C.GoString(out), nil
}

// Close frees the model.
func (tr *Translator) Close() {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if tr.t != nil {
		C.cw_close(tr.t)
		tr.t = nil
	}
}

func takeError(e *C.char) string {
	if e == nil {
		return "unknown error"
	}
	defer C.cw_free(e)
	return C.GoString(e)
}

var pairName = regexp.MustCompile(`^[a-z]{2}-[a-z]{2}$`)

// LoadPairs opens every pair folder (like es-en) under dir that holds a model.
func LoadPairs(dir string, threads int) (map[string]*Translator, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pairs := map[string]*Translator{}
	for _, e := range entries {
		if !pairName.MatchString(e.Name()) {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, e.Name())); err != nil || !info.IsDir() { // a folder, or a link to one
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "model.bin")); err != nil {
			continue
		}
		t, err := Open(filepath.Join(dir, e.Name()), threads)
		if err != nil {
			return nil, err
		}
		pairs[e.Name()] = t
	}
	return pairs, nil
}
