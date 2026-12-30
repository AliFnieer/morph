package rtfconv

import (
	"os"
	"regexp"
	"strings"

	"github.com/AliFnieer/morph/internal/pdfwrite"
	"github.com/AliFnieer/morph/internal/registry"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string   { return "morph-rtf" }
func (c *conv) From() []string { return []string{"rtf"} }
func (c *conv) To() []string   { return []string{"txt", "md", "html", "pdf"} }

func (c *conv) Convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	s := string(data)
	re := regexp.MustCompile(`\\[a-z]+-?\d* ?`)
	s = re.ReplaceAllString(s, " ")
	re2 := regexp.MustCompile(`\\[^a-zA-Z]`)
	s = re2.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "{", "")
	s = strings.ReplaceAll(s, "}", "")
	s = strings.ReplaceAll(s, "\r", "\n")
	outExt := getExt(out)
	if outExt == "pdf" {
		return pdfwrite.WriteText(out, s)
	}
	if outExt == "html" {
		s2 := "<html><body><pre>" + htmlEscape(s) + "</pre></body></html>"
		return os.WriteFile(out, []byte(s2), 0644)
	}
	return os.WriteFile(out, []byte(s), 0644)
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
