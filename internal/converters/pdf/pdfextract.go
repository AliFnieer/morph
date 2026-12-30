package pdfconv

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/AliFnieer/morph/internal/registry"
	"github.com/ledongthuc/pdf"
	"golang.org/x/text/unicode/norm"
)

type pdfReader struct{}

func init() {
	registry.Register(&pdfReader{})
}

func (c *pdfReader) Name() string   { return "morph-pdf-reader" }
func (c *pdfReader) From() []string { return []string{"pdf"} }
func (c *pdfReader) To() []string   { return []string{"txt", "html", "md"} }

func (c *pdfReader) Convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	text, err := extractText(data)
	if err != nil {
		return err
	}
	if getExt(out) == "html" {
		text = "<html><head><meta charset=\"utf-8\"></head><body><pre>" + htmlEscape(text) + "</pre></body></html>"
	}
	return os.WriteFile(out, []byte(text), 0644)
}

// extractText returns the text of every page, one line per printed line.
func extractText(data []byte) (text string, err error) {
	// The pdf package panics on some damaged files.
	defer func() {
		if r := recover(); r != nil {
			text, err = "", fmt.Errorf("could not read the pdf: %v", r)
		}
	}()

	// Some programs add data after the end marker, which the package rejects.
	if i := bytes.LastIndex(data, []byte("%%EOF")); i >= 0 {
		data = data[:i+len("%%EOF")]
	}
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if errors.Is(err, pdf.ErrInvalidPassword) {
		return "", errors.New("the pdf is protected with a password")
	}
	if err != nil {
		return "", fmt.Errorf("could not read the pdf: %w", err)
	}

	var pages []string
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		if s := pageText(pageGlyphs(page)); s != "" {
			pages = append(pages, s)
		}
	}
	if len(pages) == 0 {
		return "", errors.New("the pdf has no text to extract, it may be a scanned image")
	}
	return strings.Join(pages, "\n\n") + "\n", nil
}

// pageText puts positioned glyphs back together as lines. A pdf stores where
// each glyph goes, and often leaves out spaces and line breaks.
func pageText(glyphs []glyph) string {
	var lines []string
	start := 0
	for i := 1; i <= len(glyphs); i++ {
		if i < len(glyphs) && glyphs[i].sameLine(glyphs[i-1]) {
			continue
		}
		if s := lineText(glyphs[start:i]); s != "" {
			lines = append(lines, s)
		}
		start = i
	}
	return strings.Join(lines, "\n")
}

func lineText(line []glyph) string {
	slices.SortStableFunc(line, func(a, b glyph) int { return cmp.Compare(a.along, b.along) })
	var b strings.Builder
	end := math.Inf(1)
	for i, g := range line {
		// Some programs draw a space and then the next letter on top of it.
		if strings.TrimSpace(g.text) == "" && i+1 < len(line) && line[i+1].along < g.along+g.width/2 {
			continue
		}
		if g.along-end > g.size*wordGap {
			b.WriteByte(' ')
		}
		b.WriteString(g.text)
		end = g.along + g.width
	}
	return strings.Join(strings.Fields(logicalOrder(b.String())), " ")
}

// logicalOrder turns right-to-left text, which is laid out here from left to
// right, back into the order it is read and typed in.
func logicalOrder(s string) string {
	runes := []rune(s)
	if !slices.ContainsFunc(runes, isRTL) {
		return s
	}
	for i := 0; i < len(runes); i++ {
		if !isRTL(runes[i]) {
			continue
		}
		end := i + 1
		for j := end; j < len(runes); j++ {
			if isRTL(runes[j]) {
				end = j + 1
			} else if !unicode.IsSpace(runes[j]) && !unicode.IsPunct(runes[j]) {
				break
			}
		}
		slices.Reverse(runes[i:end])
		// Shaped letters have their own code points; go back to plain ones.
		plain := []rune(norm.NFKC.String(string(runes[i:end])))
		runes = slices.Concat(runes[:i], plain, runes[end:])
		i += len(plain) - 1
	}
	return string(runes)
}

func isRTL(r rune) bool {
	return unicode.In(r, unicode.Arabic, unicode.Hebrew)
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
