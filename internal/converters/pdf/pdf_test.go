package pdfconv

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func convertToPDF(t *testing.T, name, content string) (path string, data []byte) {
	t.Helper()
	dir := t.TempDir()
	in := filepath.Join(dir, name)
	if err := os.WriteFile(in, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(dir, "out.pdf")
	if err := (&conv{}).Convert(in, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return path, data
}

// checkStructure verifies what the old writer got wrong: balanced
// dictionaries, a complete xref table and correct stream lengths.
func checkStructure(t *testing.T, data []byte) {
	t.Helper()
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(data)
	if m == nil {
		t.Fatal("missing startxref")
	}
	xref, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(data[xref:], []byte("xref\n0 ")) {
		t.Fatal("startxref does not point at the xref table")
	}
	entries := regexp.MustCompile(`(\d{10}) 00000 n \n`).FindAllSubmatch(data[xref:], -1)
	objects := regexp.MustCompile(`(?m)^\d+ 0 obj$`).FindAll(data, -1)
	if len(entries) == 0 || len(entries) != len(objects) {
		t.Fatalf("xref has %d entries for %d objects", len(entries), len(objects))
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if want := fmt.Sprintf("%d 0 obj\n", i+1); !bytes.HasPrefix(data[off:], []byte(want)) {
			t.Errorf("xref entry %d does not point at its object", i+1)
		}
	}
	for _, obj := range bytes.Split(data[:xref], []byte("endobj\n")) {
		dict, stream, isStream := bytes.Cut(obj, []byte("\nstream\n"))
		if bytes.Count(dict, []byte("<<")) != bytes.Count(dict, []byte(">>")) {
			t.Errorf("unbalanced dictionary: %s", dict)
		}
		if isStream {
			body := bytes.TrimSuffix(stream, []byte("\nendstream\n"))
			if want := fmt.Sprintf("/Length %d ", len(body)); !bytes.Contains(dict, []byte(want)) {
				t.Errorf("stream is %d bytes, dictionary says %s", len(body), dict)
			}
		}
	}
}

func pdfText(t *testing.T, path string) string {
	t.Helper()
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not available")
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, "-enc", "UTF-8", path, "-")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("pdftotext: %v\n%s", err, stderr.String())
	}
	if stderr.Len() > 0 {
		t.Fatalf("pdftotext reported: %s", stderr.String())
	}
	return stdout.String()
}

func TestMarkdownToPDF(t *testing.T) {
	path, data := convertToPDF(t, "notes.md", "# Title\n\nHello (world) \\ café – “quoted”\n")
	checkStructure(t, data)

	text := pdfText(t, path)
	for _, want := range []string{"# Title", `Hello (world) \ café – “quoted”`} {
		if !strings.Contains(text, want) {
			t.Errorf("extracted text is missing %q:\n%s", want, text)
		}
	}
}

func TestLongFilePaginates(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 260; i++ {
		fmt.Fprintf(&src, "line-%d\n", i)
	}
	path, data := convertToPDF(t, "long.md", src.String())
	checkStructure(t, data)
	if n := bytes.Count(data, []byte("/Type /Page ")); n != 6 {
		t.Errorf("got %d pages, want 6", n)
	}
	if text := pdfText(t, path); !strings.Contains(text, "line-260") {
		t.Error("last line is missing from the PDF")
	}
}

func TestEmptyFileToPDF(t *testing.T) {
	_, data := convertToPDF(t, "empty.md", "")
	checkStructure(t, data)
}

func TestHTMLToPDFKeepsLinesAndAccents(t *testing.T) {
	path, data := convertToPDF(t, "page.html", "<p>café</p>\n<p>two</p>\n")
	checkStructure(t, data)
	if text := pdfText(t, path); !strings.Contains(text, "café\ntwo") {
		t.Errorf("unexpected text: %q", text)
	}
}

func TestReaderDecodesWrittenAccents(t *testing.T) {
	path, _ := convertToPDF(t, "notes.md", "café")
	out := filepath.Join(t.TempDir(), "back.txt")
	if err := (&pdfReader{}).Convert(path, out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "café\n" {
		t.Errorf("got %q, want café", got)
	}
}
