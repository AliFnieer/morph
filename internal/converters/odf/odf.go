package odfconv

import (
	"archive/zip"
	"os"
	"strings"

	"github.com/AliFnieer/morph/internal/pdfwrite"
	"github.com/AliFnieer/morph/internal/registry"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string   { return "morph-odf" }
func (c *conv) From() []string { return []string{"odt", "ods", "odp"} }
func (c *conv) To() []string   { return []string{"txt", "md", "html", "pdf"} }

func (c *conv) Convert(in, out string) error {
	r, err := zip.OpenReader(in)
	if err != nil {
		return err
	}
	defer r.Close()

	var all string
	for _, f := range r.File {
		if f.Name == "content.xml" {
			rc, err := f.Open()
			if err == nil {
				buf := make([]byte, 10*1024*1024)
				n, _ := rc.Read(buf)
				rc.Close()
				all = extractText(string(buf[:n]))
				break
			}
		}
	}
	outExt := getExt(out)
	if outExt == "pdf" {
		return pdfwrite.WriteText(out, all)
	}
	if outExt == "html" {
		s := "<html><body><pre>" + htmlEscape(all) + "</pre></body></html>"
		return os.WriteFile(out, []byte(s), 0644)
	}
	return os.WriteFile(out, []byte(all), 0644)
}

func extractText(s string) string {
	var res strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' {
			inTag = true
			continue
		}
		if s[i] == '>' {
			inTag = false
			continue
		}
		if !inTag {
			res.WriteByte(s[i])
		}
	}
	return strings.ReplaceAll(res.String(), "  ", " ")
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

type Conv = conv
