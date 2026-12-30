package ooxmlconv

import (
	"archive/zip"
	"encoding/json"
	"os"
	"strings"

	"github.com/AliFnieer/morph/internal/doctext"
	"github.com/AliFnieer/morph/internal/pdfwrite"
	"github.com/AliFnieer/morph/internal/registry"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string   { return "morph-ooxml" }
func (c *conv) From() []string { return []string{"docx", "pptx", "xlsx"} }
func (c *conv) To() []string   { return []string{"txt", "md", "html", "csv", "json", "pdf"} }

// Supports allows csv only for spreadsheets.
func (c *conv) Supports(from, to string) bool {
	return to != "csv" || from == "xlsx"
}

func (c *conv) Convert(in, out string) error {
	inExt := getExt(in)
	outExt := getExt(out)
	r, err := zip.OpenReader(in)
	if err != nil {
		return err
	}
	defer r.Close()

	var all string
	switch inExt {
	case "docx":
		all, err = extractDocx(r)
	case "xlsx":
		all, err = extractXlsx(r)
	case "pptx":
		all, err = extractPptx(r)
	}
	if err != nil {
		return err
	}

	if outExt == "pdf" {
		return pdfwrite.WriteText(out, all)
	}
	if outExt == "html" {
		s := "<html><body><pre>" + htmlEscape(all) + "</pre></body></html>"
		return os.WriteFile(out, []byte(s), 0644)
	}
	if outExt == "csv" && inExt == "xlsx" {
		return os.WriteFile(out, []byte(all), 0644)
	}
	if outExt == "json" {
		enc, err := json.Marshal(map[string]string{"text": all})
		if err != nil {
			return err
		}
		return os.WriteFile(out, enc, 0644)
	}
	return os.WriteFile(out, []byte(all), 0644)
}

func extractDocx(r *zip.ReadCloser) (string, error) {
	return doctext.ReadPart(&r.Reader, "word/document.xml", doctext.OOXML)
}

func extractPptx(r *zip.ReadCloser) (string, error) {
	var parts []string
	for _, f := range r.File {
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			text, err := doctext.ReadFile(f, doctext.OOXML)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n"), nil
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
func getExt(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return strings.ToLower(path[i+1:])
		}
		if path[i] == '/' || path[i] == '\\' {
			break
		}
	}
	return ""
}
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var b [32]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}

type Conv = conv
