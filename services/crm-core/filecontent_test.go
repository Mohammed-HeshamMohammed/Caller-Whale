package crm

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

const (
	docxType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	xlsxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// office is a Word or Excel file with these parts, name then content.
func office(t *testing.T, parts ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := 0; i < len(parts); i += 2 {
		p, err := w.Create(parts[i])
		if err == nil {
			_, err = p.Write([]byte(parts[i+1]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Only documents and photos that are what they say, and that run nothing by themselves, are kept on a lead.
func TestWhatALeadsFileMayBe(t *testing.T) {
	types := "[Content_Types].xml"
	template := func(target string) string {
		return `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/attachedTemplate" Target="` + target + `" TargetMode="External"/></Relationships>`
	}
	settings := "word/_rels/settings.xml.rels"
	ole := "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"
	for name, c := range map[string]struct {
		kind string
		body []byte
		ok   bool
	}{
		"a Word file":                         {docxType, office(t, types, "<Types/>", "word/document.xml", "<x/>"), true},
		"an Excel file":                       {xlsxType, office(t, types, "<Types/>", "xl/workbook.xml", "<x/>"), true},
		"a Word file from an office template": {docxType, office(t, types, "<Types/>", "word/document.xml", "", settings, template("file:///C:/Templates/agency.dotx")), true},
		"an old Word file":                    {"application/msword", []byte(ole + "text"), true},
		"a PDF":                               {"application/pdf", []byte("%PDF-1.4"), true},
		"an Excel file called Word":           {docxType, office(t, types, "<Types/>", "xl/workbook.xml", ""), false},
		"any zip":                             {xlsxType, office(t, "run.exe", "MZ"), false},
		"half a zip":                          {xlsxType, []byte("PK\x03\x04 and nothing"), false},
		"macros":                              {xlsxType, office(t, types, "<Types/>", "xl/workbook.xml", "", "xl/vbaProject.bin", "x"), false},
		"macros under another name": {docxType, office(t, types, `<Types><Override PartName="/word/a.bin" ContentType="application/vnd.ms-office.vbaProject"/></Types>`,
			"word/document.xml", "", "word/a.bin", "x"), false},
		"old Excel macros":               {xlsxType, office(t, types, "<Types/>", "xl/workbook.xml", "", "xl/macrosheets/sheet1.xml", ""), false},
		"a data query":                   {xlsxType, office(t, types, "<Types/>", "xl/workbook.xml", "", "xl/connections.xml", "<connections/>"), false},
		"a template from elsewhere":      {docxType, office(t, types, "<Types/>", "word/document.xml", "", settings, template("https://evil.example/t.dotm")), false},
		"a template on another computer": {docxType, office(t, types, "<Types/>", "word/document.xml", "", settings, template(`\\evil.example\t.dotm`)), false},
		"macros in an old Word file":     {"application/msword", append([]byte(ole), wide("_VBA_PROJECT")...), false},
		"a program called a PDF":         {"application/pdf", []byte("MZ\x90"), false},
		"a page called a photo":          {"image/png", []byte("<script>alert(1)</script>"), false},
	} {
		if why := kindOf(c.kind).refuse(c.body); (why == "") != c.ok {
			t.Errorf("%s: %q", name, why)
		}
	}
	for _, kind := range []string{"text/html", "image/svg+xml", "application/zip", "application/x-msdownload", "application/vnd.ms-excel.sheet.macroenabled.12", ""} {
		if kindOf(kind) != nil {
			t.Errorf("%s is kept", kind)
		}
	}
	for given, kept := range map[string]string{"contract.pdf": "contract.pdf", "Contract.PDF": "Contract.PDF", "invoice.exe": "invoice.exe.pdf", "Contract v1.2": "Contract v1.2.pdf",
		"invoice.pdf.exe. ": "invoice.pdf.exe.pdf", "invoice\u202efdp.exe": "invoicefdp.exe.pdf", "عقد.pdf": "عقد.pdf", "...": ""} {
		if got := kindOf("application/pdf").named(given); got != kept {
			t.Errorf("%q is kept as %q", given, got)
		}
	}
}

func TestARenamedProgramIsNotServedAsOne(t *testing.T) {
	e := newEnv(t)
	e.seed()
	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Docs lead", "assignee_id": alice}, newID(t)), "applied")
	add := func(name, kind string, body []byte) (int, map[string]any) {
		status, raw := e.raw(alice, orgA, "POST", "/api/v1/leads/"+lead+"/files?name="+url.QueryEscape(name), body, http.Header{"Content-Type": {kind}})
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return status, out
	}
	if status, out := add("invoice.hta", "application/pdf", []byte("%PDF-1.4 <script>")); status != 201 || out["name"] != "invoice.hta.pdf" {
		t.Fatalf("kept as: %d %v", status, out)
	}
	if status, out := add("prices.xlsx", xlsxType, office(t, "[Content_Types].xml", "", "xl/workbook.xml", "", "xl/vbaProject.bin", "")); status != 400 {
		t.Fatalf("macros: %d %v", status, out)
	}
}
