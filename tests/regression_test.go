package tests

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func pipeMorph(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("./morph", args...)
	cmd.Dir = ".."
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("morph %v failed: %v\n%s", args, err, stderr.String())
	}
	return stdout.String()
}

func TestStdinUsesSourceFormat(t *testing.T) {
	const config = `{"name":"morph","port":8080}`
	cases := []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"json to yaml", config, []string{"--from", "json", "--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"json to toml", config, []string{"--from", "json", "--to", "toml"}, "name = 'morph'\nport = 8080\n"},
		{"upper-case from", config, []string{"--from", "JSON", "--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"json detected", config, []string{"--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"yaml to toml", "port: 8080\n", []string{"--from", "yaml", "--to", "toml"}, "port = 8080\n"},
		{"plain text", "hello\n", []string{"--to", "txt"}, "hello\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args := append([]string{"--in", "-", "--out", "-"}, c.args...)
			if got := pipeMorph(t, c.stdin, args...); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// Checks the whole CLI, because the bug was in which converter got picked.
func TestMarkdownToHTMLIsRendered(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(in, []byte("# Title\n\nHello **world**\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got := pipeMorph(t, "", "--in", in, "--to", "html", "--out", "-")
	for _, want := range []string{"<h1>Title</h1>", "<strong>world</strong>"} {
		if !strings.Contains(got, want) {
			t.Errorf("output is missing %q:\n%s", want, got)
		}
	}
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for name, content := range files {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

// Every converter that can write a PDF must produce one that readers accept.
func TestDocumentsToPDF(t *testing.T) {
	pdftotext, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not available")
	}
	const text = `Hello (world) café`
	zipped := map[string]map[string]string{
		"a.epub": {"ch1.xhtml": "<p>" + text + "</p>"},
		"a.odt":  {"content.xml": "<text:p>" + text + "</text:p>"},
		"a.ods":  {"content.xml": "<text:p>" + text + "</text:p>"},
		"a.odp":  {"content.xml": "<text:p>" + text + "</text:p>"},
		"a.docx": {"word/document.xml": "<w:p><w:t>" + text + "</w:t></w:p>"},
		"a.pptx": {"ppt/slides/slide1.xml": "<a:p><a:t>" + text + "</a:t></a:p>"},
		"a.xlsx": {"xl/worksheets/sheet1.xml": `<row r="1"><c t="inlineStr"><is><t>` + text + `</t></is></c></row>`},
	}
	dir := t.TempDir()
	names := []string{"a.rtf"}
	if err := os.WriteFile(filepath.Join(dir, "a.rtf"), []byte(`{\rtf1\ansi `+text+`}`), 0644); err != nil {
		t.Fatal(err)
	}
	for name, files := range zipped {
		writeZip(t, filepath.Join(dir, name), files)
		names = append(names, name)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(dir, name+".pdf")
			runMorph(t, "--in", filepath.Join(dir, name), "--to", "pdf", "--out", out)
			var stdout, stderr bytes.Buffer
			cmd := exec.Command(pdftotext, "-enc", "UTF-8", out, "-")
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil || stderr.Len() > 0 {
				t.Fatalf("pdftotext: %v\n%s", err, stderr.String())
			}
			if !strings.Contains(stdout.String(), text) {
				t.Errorf("extracted %q, want it to contain %q", stdout.String(), text)
			}
		})
	}
}

// Long documents used to be cut off after the first read of the zip entry.
func TestLongDocumentsAreReadCompletely(t *testing.T) {
	repeat := func(format string) string {
		var b strings.Builder
		for i := 0; i < 5000; i++ {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	docs := map[string]map[string]string{
		"a.docx": {"word/document.xml": "<w:body>" + repeat("<w:p><w:t>line %d &amp; more</w:t></w:p>") + "</w:body>"},
		"a.pptx": {"ppt/slides/slide1.xml": "<p:sld>" + repeat("<a:p><a:t>line %d &amp; more</a:t></a:p>") + "</p:sld>"},
		"a.odt":  {"content.xml": "<office:text>" + repeat("<text:p>line %d &amp; more</text:p>") + "</office:text>"},
		"a.epub": {"ch1.xhtml": "<body>" + repeat("<p>line %d &amp; more</p>") + "</body>"},
		"a.xlsx": {
			"xl/sharedStrings.xml":     "<sst>" + repeat("<si><t>line %d &amp; more</t></si>") + "</sst>",
			"xl/worksheets/sheet1.xml": "<worksheet>" + repeat(`<row><c t="s"><v>%d</v></c></row>`) + "</worksheet>",
		},
	}
	want := repeat("line %d & more\n")
	for name, files := range docs {
		t.Run(name, func(t *testing.T) {
			in := filepath.Join(t.TempDir(), name)
			writeZip(t, in, files)
			if got := pipeMorph(t, "", "--in", in, "--to", "txt", "--out", "-"); got != want {
				t.Errorf("got %d bytes, want %d; starts with %.60q", len(got), len(want), got)
			}
		})
	}
}

func TestSpreadsheetCells(t *testing.T) {
	in := filepath.Join(t.TempDir(), "a.xlsx")
	writeZip(t, in, map[string]string{
		"xl/sharedStrings.xml": `<sst><si/><si><r><t>Smith, </t></r><r><t>Jo</t></r></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet><cols><col min="1"/></cols><sheetData>` +
			`<row r="1"><c r="A1" t="s"><v>1</v></c><c r="C1"><v>42</v></c></row></sheetData>` +
			`<conditionalFormatting><cfRule/></conditionalFormatting></worksheet>`,
	})
	if got, want := pipeMorph(t, "", "--in", in, "--to", "csv", "--out", "-"), "\"Smith, Jo\",,42\n"; got != want {
		t.Errorf("csv = %q, want %q", got, want)
	}
	var doc struct{ Text string }
	if err := json.Unmarshal([]byte(pipeMorph(t, "", "--in", in, "--to", "json", "--out", "-")), &doc); err != nil {
		t.Errorf("invalid JSON output: %v", err)
	}
}
