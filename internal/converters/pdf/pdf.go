package pdfconv

import (
	"os"
	"strings"
	"unicode"

	"github.com/AliFnieer/morph/internal/pdfwrite"
	"github.com/AliFnieer/morph/internal/registry"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string { return "morph-pdf" }
func (c *conv) From() []string {
	return []string{"txt", "md", "text", "json", "csv", "log", "html", "htm"}
}
func (c *conv) To() []string {
	return []string{"pdf"}
}

func (c *conv) Convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	content := string(data)
	// For HTML, do basic strip
	ext := getExt(in)
	if ext == "html" || ext == "htm" {
		content = stripHTML(content)
	}
	return pdfwrite.WriteText(out, content)
}

func stripHTML(s string) string {
	var res strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag && (r == '\n' || unicode.IsPrint(r)) {
			res.WriteRune(r)
		}
	}
	return res.String()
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
