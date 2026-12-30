package pdfconv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The files in testdata were made by the programs they are named after.
func TestExtractText(t *testing.T) {
	cases := map[string]string{
		"chrome.pdf": `Quarterly report
Hello real pdf, with café & “quotes” and a fairly long paragraph that should wrap over more than one line when
it is printed on an ordinary page by the browser.
Name Qty
Milk 2
مرحبا بالعالم

Second page text
`,
		"cairo.pdf": "Hello real pdf from cairo\nSecond line: café\n",
		"ghostscript.pdf": `Groff title
Hello real pdf from groff. It has a paragraph that is long enough to wrap over several lines when it is set on a normal
page of paper.
Second paragraph.
`,
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			data := readTestdata(t, name)
			got, err := extractText(data)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}

			got, err = extractText(append(data, make([]byte, 2000)...))
			if err != nil || got != want {
				t.Errorf("data after the end marker: got %q, %v", got, err)
			}
		})
	}
}

func TestExtractTextErrors(t *testing.T) {
	cases := map[string]string{
		"password.pdf": "password",
		"no-text.pdf":  "no text",
	}
	for name, want := range cases {
		if _, err := extractText(readTestdata(t, name)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v, want one about %q", name, err, want)
		}
	}
}

// Damaged files must give an error or some text, but never crash or hang.
func TestExtractTextDamaged(t *testing.T) {
	data := readTestdata(t, "ghostscript.pdf")
	for i := 0; i < len(data); i += 7 {
		damaged := append([]byte(nil), data...)
		damaged[i] ^= 0x55
		_, _ = extractText(damaged)
		_, _ = extractText(data[:i])
	}
}

func TestLogicalOrder(t *testing.T) {
	cases := map[string]string{
		"plain text (2)": "plain text (2)",
		"olleh ابحرم":    "olleh مرحبا",
		"םולש 42":        "שלום 42",
	}
	for in, want := range cases {
		if got := logicalOrder(in); got != want {
			t.Errorf("logicalOrder(%q) = %q, want %q", in, got, want)
		}
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}
