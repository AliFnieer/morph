// Package doctext extracts plain text from the XML and HTML parts of document
// formats, keeping paragraphs, line breaks and table cells apart.
package doctext

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// maxText bounds the extracted text, so that a tiny malicious file cannot
// expand until memory runs out.
const maxText = 256 << 20

var errTooLarge = errors.New("document text is too large")

// ReadPart runs extract on the named file inside a zip-based document.
func ReadPart(r *zip.Reader, name string, extract func(io.Reader) (string, error)) (string, error) {
	for _, f := range r.File {
		if f.Name == name {
			return ReadFile(f, extract)
		}
	}
	return "", fmt.Errorf("not a valid document: %s is missing", name)
}

// ReadFile runs extract on one file of a zip archive.
func ReadFile(f *zip.File, extract func(io.Reader) (string, error)) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()
	text, err := extract(rc)
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	return text, nil
}

// NewDecoder returns an XML decoder that also accepts non-UTF-8 documents.
func NewDecoder(r io.Reader) *xml.Decoder {
	d := xml.NewDecoder(r)
	d.CharsetReader = charset.NewReaderLabel
	return d
}

// format names the elements (without namespace) that matter in a format.
type format struct {
	text     map[string]bool   // elements whose character data is document text
	breaks   map[string]string // text written when an element ends
	cell     map[string]bool
	row      map[string]bool
	skip     map[string]bool // elements ignored along with their content
	collapse bool            // white space in the source is not significant
}

var ooxml = format{
	text: set("t"),
	breaks: map[string]string{
		"p": "\n", "br": "\n", "cr": "\n", "tab": "\t", "noBreakHyphen": "-",
	},
	cell: set("tc"),
	row:  set("tr"),
	// Properties hold tab stops, Fallback repeats the text of Choice, and
	// moveFrom is text that was moved elsewhere.
	skip: set("pPr", "rPr", "Fallback", "moveFrom"),
}

var odf = format{
	text:     set("p", "h"),
	breaks:   map[string]string{"p": "\n", "h": "\n", "line-break": "\n", "tab": "\t"},
	cell:     set("table-cell", "covered-table-cell"),
	row:      set("table-row"),
	skip:     set("tracked-changes", "annotation"),
	collapse: true,
}

// OOXML extracts text from a WordprocessingML or DrawingML part.
func OOXML(r io.Reader) (string, error) { return ooxml.extract(r) }

// ODF extracts text from an OpenDocument content.xml.
func ODF(r io.Reader) (string, error) { return odf.extract(r) }

// block collects the text of the document, a table row or a table cell.
type block struct {
	strings.Builder
	repeat int
	tabs   int // cell separators not written yet; dropped at the end of a row
}

func (f format) extract(r io.Reader) (string, error) {
	d := NewDecoder(r)
	blocks := []*block{{}}
	textDepth, total := 0, 0

	write := func(b *block, s string, times int) error {
		if s == "" {
			return nil
		}
		if times > maxText/len(s) || total+len(s)*times > maxText {
			return errTooLarge
		}
		total += len(s) * times
		for ; times > 0; times-- {
			b.WriteString(s)
		}
		return nil
	}

	for {
		tok, err := d.Token()
		if err == io.EOF {
			return blocks[0].String(), nil
		}
		if err != nil {
			return "", err
		}
		top := blocks[len(blocks)-1]

		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			switch {
			case f.skip[name]:
				if err := d.Skip(); err != nil {
					return "", err
				}
			case f.row[name]:
				blocks = append(blocks, &block{repeat: count(t, "number-rows-repeated")})
			case f.cell[name]:
				blocks = append(blocks, &block{repeat: count(t, "number-columns-repeated")})
			case f.text[name]:
				textDepth++
			case f.collapse && name == "s": // ODF run of spaces
				if err := write(top, " ", count(t, "c")); err != nil {
					return "", err
				}
			}

		case xml.CharData:
			if textDepth > 0 {
				s := string(t)
				if f.collapse {
					s = collapseSpace(s)
				}
				if err := write(top, s, 1); err != nil {
					return "", err
				}
			}

		case xml.EndElement:
			name := t.Name.Local
			if f.text[name] {
				textDepth--
			}
			if err := write(top, f.breaks[name], 1); err != nil {
				return "", err
			}
			if !f.cell[name] && !f.row[name] || len(blocks) == 1 {
				continue
			}
			blocks = blocks[:len(blocks)-1]
			parent := blocks[len(blocks)-1]
			text := strings.TrimRight(top.String(), "\n")
			if f.row[name] {
				if text != "" {
					err = write(parent, text+"\n", top.repeat)
				}
			} else if text == "" {
				parent.tabs += top.repeat
			} else {
				if err = write(parent, "\t", parent.tabs); err == nil {
					err = write(parent, text, 1)
				}
				if err == nil {
					err = write(parent, "\t"+text, top.repeat-1)
				}
				parent.tabs = 1
			}
			if err != nil {
				return "", err
			}
		}
	}
}

// count reads a repeat attribute, which defaults to 1.
func count(e xml.StartElement, name string) int {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			if n, err := strconv.Atoi(a.Value); err == nil && n > 0 && n <= maxText {
				return n
			}
		}
	}
	return 1
}

// collapseSpace turns each run of white space into one space.
func collapseSpace(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	if space {
		b.WriteByte(' ')
	}
	return b.String()
}

var (
	htmlSkip  = set("head", "script", "style")
	htmlBlock = set("address", "article", "aside", "blockquote", "br", "dd", "div",
		"dl", "dt", "figcaption", "figure", "footer", "h1", "h2", "h3", "h4", "h5",
		"h6", "header", "hr", "li", "main", "nav", "ol", "p", "pre", "section",
		"table", "tr", "ul")
)

// HTML extracts the visible text of an HTML or XHTML page.
func HTML(r io.Reader) (string, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	atLineStart := func() bool { return b.Len() == 0 || strings.HasSuffix(b.String(), "\n") }

	var walk func(n *html.Node, pre bool)
	walk = func(n *html.Node, pre bool) {
		switch n.Type {
		case html.TextNode:
			s := n.Data
			if !pre {
				s = collapseSpace(s)
				if atLineStart() || strings.HasSuffix(b.String(), " ") {
					s = strings.TrimPrefix(s, " ")
				}
			}
			b.WriteString(s)
			return
		case html.ElementNode:
			if htmlSkip[n.Data] {
				return
			}
			pre = pre || n.Data == "pre"
		}
		isBlock := n.Type == html.ElementNode && htmlBlock[n.Data]
		if isBlock && n.Data != "br" && !atLineStart() {
			b.WriteByte('\n')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, pre)
		}
		if n.Type == html.ElementNode && (n.Data == "td" || n.Data == "th") && n.NextSibling != nil {
			b.WriteByte('\t')
		}
		if isBlock && (n.Data == "br" || !atLineStart()) {
			b.WriteByte('\n')
		}
	}
	walk(doc, false)
	return b.String(), nil
}

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}
