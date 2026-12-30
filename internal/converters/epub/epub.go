package epubconv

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

func (c *conv) Name() string   { return "morph-epub" }
func (c *conv) From() []string { return []string{"epub"} }
func (c *conv) To() []string   { return []string{"txt", "html", "md", "pdf"} }

func (c *conv) Convert(in, out string) error {
	r, err := zip.OpenReader(in)
	if err != nil {
		return err
	}
	defer r.Close()

	var parts []string
	for _, f := range r.File {
		if strings.HasSuffix(f.Name, ".html") || strings.HasSuffix(f.Name, ".xhtml") || strings.HasSuffix(f.Name, ".htm") {
			rc, err := f.Open()
			if err == nil {
				buf := make([]byte, 5*1024*1024)
				n, _ := rc.Read(buf)
				rc.Close()
				parts = append(parts, stripHTML(string(buf[:n])))
			}
		}
	}
	all := strings.Join(parts, "\n\n")
	outExt := getExt(out)
	if outExt == "html" {
		s := "<html><body><pre>" + htmlEscape(all) + "</pre></body></html>"
		return os.WriteFile(out, []byte(s), 0644)
	}
	if outExt == "pdf" {
		return pdfwrite.WriteText(out, all)
	}
	return os.WriteFile(out, []byte(all), 0644)
}

func stripHTML(s string) string {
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
	s = strings.ReplaceAll(res.String(), "  ", " ")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return s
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
