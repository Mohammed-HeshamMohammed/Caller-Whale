package crm

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"slices"
	"strings"
)

// What a lead's file may be: a document or a photo that is what it says, and never one that runs something when it is opened. The scanner
// (filescan.go) looks for known viruses after this; a macro nobody has reported yet is one it does not know.

// fileKind is a type a lead's file may have, and the endings its name may have.
type fileKind struct {
	mime    string
	endings []string
}

var fileKinds = []fileKind{
	{"application/pdf", []string{".pdf"}},
	{"image/png", []string{".png"}},
	{"image/jpeg", []string{".jpg", ".jpeg", ".jfif"}},
	{"image/webp", []string{".webp"}},
	{"image/gif", []string{".gif"}},
	{"image/heic", []string{".heic", ".heif"}},
	{"application/msword", []string{".doc"}},
	{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", []string{".docx"}},
	{"application/vnd.ms-excel", []string{".xls"}},
	{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", []string{".xlsx"}},
}

func kindOf(mime string) *fileKind {
	if i := slices.IndexFunc(fileKinds, func(k fileKind) bool { return k.mime == mime }); i >= 0 {
		return &fileKinds[i]
	}
	return nil
}

// named is the file's name with an ending of its kind: the computer that opens it goes by the ending, so a document called "invoice.exe"
// is kept as "invoice.exe.pdf". Marks that turn the reading direction round, which hide an ending, are left out.
func (k *fileKind) named(name string) string {
	name = strings.Map(func(r rune) rune {
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) || r == 0x200E || r == 0x200F {
			return -1
		}
		return r
	}, name)
	name = strings.TrimRight(name, " .")
	if name != "" && !slices.Contains(k.endings, strings.ToLower(path.Ext(name))) {
		name += k.endings[0]
	}
	return name
}

const (
	notItsKind  = "That file is not the kind it says it is."
	runsThings  = "This file runs macros or fetches data by itself when it is opened. Save it as a plain PDF, .docx or .xlsx and add it again."
	brokenFile  = "That document can't be opened. Save it again in Word or Excel, then add it."
	maxDocParts = 10000
)

// refuse says why a file cannot be kept, or "" when it can.
func (k *fileKind) refuse(b []byte) string {
	if !looksLike(k.mime, b) {
		return notItsKind
	}
	switch k.endings[0] {
	case ".doc", ".xls": // a macro project's name, as these files write names
		if bytes.Contains(b, wide("_VBA_PROJECT")) {
			return runsThings
		}
	case ".docx":
		return refuseOffice(b, "word/")
	case ".xlsx":
		return refuseOffice(b, "xl/")
	}
	return ""
}

func wide(s string) []byte {
	out := make([]byte, 0, len(s)*2)
	for i := range len(s) {
		out = append(out, s[i], 0)
	}
	return out
}

// refuseOffice looks inside a Word or Excel file: it holds the parts of its own kind, no macros, no template or data that is fetched from
// somewhere when it is opened.
func refuseOffice(b []byte, folder string) string {
	archive, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(archive.File) > maxDocParts {
		return brokenFile
	}
	types, main := false, false
	for _, part := range archive.File {
		name := strings.ToLower(strings.ReplaceAll(part.Name, "\\", "/"))
		switch {
		case name == "[content_types].xml":
			types = true
			if text, ok := smallPart(part); !ok || strings.Contains(strings.ToLower(text), "macroenabled") || strings.Contains(strings.ToLower(text), "vbaproject") {
				return runsThings
			}
		case strings.HasPrefix(name, folder):
			main = true
		}
		switch {
		case strings.HasSuffix(name, "vbaproject.bin"), strings.HasPrefix(name, "xl/macrosheets/"), name == "xl/connections.xml":
			return runsThings
		case strings.HasSuffix(name, ".rels"):
			if text, ok := smallPart(part); !ok || fetchesTemplate(text) {
				return runsThings
			}
		}
	}
	if !types || !main {
		return notItsKind
	}
	return ""
}

// smallPart is one of the document's own lists of parts, which are never big.
func smallPart(part *zip.File) (string, bool) {
	r, err := part.Open()
	if err != nil {
		return "", false
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, 4<<20+1))
	return string(b), err == nil && len(b) <= 4<<20
}

// fetchesTemplate is whether a Word file loads its template from another computer, which brings that template's macros with it.
func fetchesTemplate(rels string) bool {
	var list struct {
		Links []struct {
			Type   string `xml:"Type,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := xml.Unmarshal([]byte(rels), &list); err != nil {
		return false // one Office cannot read either
	}
	for _, link := range list.Links {
		target := strings.ToLower(strings.TrimSpace(link.Target))
		if strings.HasSuffix(link.Type, "/attachedTemplate") && (strings.HasPrefix(target, "http") || strings.HasPrefix(target, `\\`) || strings.HasPrefix(target, "file://") && !strings.HasPrefix(target, "file:///")) {
			return true
		}
	}
	return false
}
