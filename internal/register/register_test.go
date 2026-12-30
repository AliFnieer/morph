package register

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AliFnieer/morph/internal/registry"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/ulikunitz/xz"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"gopkg.in/yaml.v3"
)

// needle is the text every converted document has to contain.
const needle = "needle"

// The standard library reads bzip2 and webp but cannot write them.
const tarBz2 = "QlpoOTFBWSZTWaCM8ggAAG37gMmQAAhAAV2AAAhmBR5ACAggAFRCATAGkZM0ElNTJpkAMQH3cxkIIvQhGXWmBtjKKBDgqxTV4rnCOWEEuKGGMupQEUso1o7cM+HGYiIB0XckU4UJCgjPIIA="
const webp = "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"

// TestEveryConversion runs each advertised conversion and checks that the
// result really is in the target format, so that nothing is listed which only
// copies the file or always fails.
func TestEveryConversion(t *testing.T) {
	samples := buildSamples(t)
	for _, p := range registry.AllPairs() {
		t.Run(p.From+"->"+p.To, func(t *testing.T) {
			sample, ok := samples[p.From]
			if !ok {
				t.Fatalf("add a %s sample to buildSamples", p.From)
			}
			if p.From == "json" && (p.To == "toml" || p.To == "ini") {
				sample = samples["json object"]
			}
			dir := t.TempDir()
			in, out := filepath.Join(dir, "in."+p.From), filepath.Join(dir, "out."+p.To)
			if err := os.WriteFile(in, sample, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := registry.Get(p.From, p.To).Convert(in, out); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			checkFormat(t, p.To, got)
		})
	}
}

func checkFormat(t *testing.T, format string, data []byte) {
	t.Helper()
	contains := func(s string) {
		t.Helper()
		if !strings.Contains(s, needle) {
			t.Fatalf("%q is missing from the output:\n%.300s", needle, s)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("output is not valid %s: %v\n%.300s", format, err, data)
		}
	}
	var v any
	switch format {
	case "txt", "md":
		contains(string(data))
	case "html", "htm":
		if !strings.Contains(string(data), "<html>") {
			t.Fatalf("output is not html:\n%.300s", data)
		}
		contains(string(data))
	case "json":
		must(json.Unmarshal(data, &v))
		contains(string(data))
	case "jsonl", "ndjson":
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			must(json.Unmarshal([]byte(line), &v))
		}
		contains(string(data))
	case "yaml", "yml":
		must(yaml.Unmarshal(data, &v))
		if _, ok := v.(string); ok {
			t.Fatalf("output is a plain string, not structured yaml:\n%.300s", data)
		}
		contains(string(data))
	case "toml":
		var m map[string]any
		must(toml.Unmarshal(data, &m))
		contains(string(data))
	case "ini":
		if !strings.Contains(string(data), "name="+needle) {
			t.Fatalf("output is not ini:\n%.300s", data)
		}
	case "csv":
		rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
		must(err)
		if len(rows) != 2 || len(rows[0]) != 2 {
			t.Fatalf("got %v, want 2 rows of 2 columns", rows)
		}
		contains(string(data))
	case "pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("%%EOF")) {
			t.Fatal("output is not a pdf")
		}
		contains(string(data))
	case "docx", "xlsx":
		r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		must(err)
		part := map[string]string{"docx": "word/document.xml", "xlsx": "xl/worksheets/sheet1.xml"}[format]
		f, err := r.Open(part)
		must(err)
		b, err := io.ReadAll(f)
		must(err)
		contains(string(b))
	case "png", "jpg", "jpeg", "gif", "tif", "tiff":
		_, got, err := image.Decode(bytes.NewReader(data))
		must(err)
		want := map[string]string{"jpg": "jpeg", "tif": "tiff"}[format]
		if want == "" {
			want = format
		}
		if got != want {
			t.Fatalf("output is %s, want %s", got, want)
		}
	case "tar":
		contains(untar(t, bytes.NewReader(data)))
	case "tgz", "tar.gz":
		r, err := gzip.NewReader(bytes.NewReader(data))
		must(err)
		contains(untar(t, r))
	case "tar.xz":
		r, err := xz.NewReader(bytes.NewReader(data))
		must(err)
		contains(untar(t, r))
	case "raw":
		if string(data) != "\x01\x02\x03\x04" {
			t.Fatalf("samples = %v", data)
		}
	default:
		t.Fatalf("add a check for %s to checkFormat", format)
	}
}

func untar(t *testing.T, r io.Reader) string {
	t.Helper()
	tr := tar.NewReader(r)
	if _, err := tr.Next(); err != nil {
		t.Fatalf("output is not a tar archive: %v", err)
	}
	b, err := io.ReadAll(tr)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func buildSamples(t *testing.T) map[string][]byte {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	zipped := func(name, content string) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		f, err := w.Create(name)
		must(err)
		_, err = f.Write([]byte(content))
		must(err)
		must(w.Close())
		return b.Bytes()
	}
	decode := func(s string) []byte {
		b, err := base64.StdEncoding.DecodeString(s)
		must(err)
		return b
	}
	// via builds a sample with one of the converters, each of which is itself
	// checked by this test.
	via := func(from, to string, data []byte) []byte {
		dir := t.TempDir()
		in, out := filepath.Join(dir, "in."+from), filepath.Join(dir, "out."+to)
		must(os.WriteFile(in, data, 0o600))
		must(registry.Get(from, to).Convert(in, out))
		b, err := os.ReadFile(out)
		must(err)
		return b
	}

	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var bmpData, tiffData bytes.Buffer
	must(bmp.Encode(&bmpData, img))
	must(tiff.Encode(&tiffData, img, nil))
	png := via("bmp", "png", bmpData.Bytes())
	jpg := via("bmp", "jpg", bmpData.Bytes())

	const (
		text    = "a needle here\n"
		page    = "<html><body><p>needle</p></body></html>"
		table   = "name,qty\nneedle,2\n"
		record  = `{"name":"needle","qty":2}`
		records = record + "\n" + record + "\n"
		pairs   = "name=needle\nqty=2\n"
		word    = `<w:document xmlns:w="w"><w:p><w:t>needle</w:t></w:p></w:document>`
		slide   = `<p:sld xmlns:p="p" xmlns:a="a"><a:p><a:t>needle</a:t></a:p></p:sld>`
		odf     = `<office:document-content xmlns:office="o" xmlns:text="t"><text:p>needle</text:p></office:document-content>`
		wav     = "RIFF\x34\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x40\x1f\x00\x00\x01\x00\x08\x00LIST\x04\x00\x00\x00INFOdata\x04\x00\x00\x00\x01\x02\x03\x04"
	)
	archive := zipped("a.txt", needle)
	targz := via("zip", "tar.gz", archive)

	return map[string][]byte{
		"txt": []byte(text), "text": []byte(text), "log": []byte(text), "md": []byte("# needle\n"),
		"html": []byte(page), "htm": []byte(page), "csv": []byte(table),
		"json": []byte("[" + record + "]"), "json object": []byte(record), "jsonl": []byte(records), "ndjson": []byte(records),
		"yaml": []byte("name: needle\nqty: 2\n"), "yml": []byte("name: needle\nqty: 2\n"),
		"toml": []byte("name = 'needle'\nqty = 2\n"), "ini": []byte(pairs), "env": []byte(pairs),
		"docx": zipped("word/document.xml", word), "pptx": zipped("ppt/slides/slide1.xml", slide),
		"xlsx": via("csv", "xlsx", []byte(table)),
		"odt":  zipped("content.xml", odf), "ods": zipped("content.xml", odf), "odp": zipped("content.xml", odf),
		"epub": zipped("a.xhtml", page), "rtf": []byte(`{\rtf1 needle}`), "pdf": via("txt", "pdf", []byte(text)),
		"bmp": bmpData.Bytes(), "tiff": tiffData.Bytes(), "tif": tiffData.Bytes(), "webp": decode(webp),
		"png": png, "jpg": jpg, "jpeg": jpg, "gif": via("bmp", "gif", bmpData.Bytes()),
		"svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 4"><rect width="4" height="4" fill="blue"/></svg>`),
		"zip": archive, "tgz": targz, "tar.gz": targz, "tar.xz": via("tar.gz", "tar.xz", targz),
		"tar.bz2": decode(tarBz2), "tbz2": decode(tarBz2),
		"wav": []byte(wav),
	}
}
