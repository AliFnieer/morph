// Package pdfwrite creates simple text-only PDF files.
package pdfwrite

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

const (
	linesPerPage = 50
	lineWidth    = 80
	tabSpaces    = "    "
)

// WriteText wraps text and saves it as a PDF at path. Characters the PDF font
// cannot show are replaced, with a warning on stderr.
func WriteText(path, text string) error {
	pdf, unsupported := buildPDF(wrapText(text, lineWidth))
	if unsupported > 0 {
		fmt.Fprintf(os.Stderr, "warning: %d character(s) not supported by the PDF font were replaced with \"?\"\n", unsupported)
	}
	return os.WriteFile(path, pdf, 0644)
}

// buildPDF lays the lines out over as many pages as needed. It also reports
// how many characters the built-in PDF fonts cannot show; those become "?".
func buildPDF(lines []string) (pdf []byte, unsupported int) {
	var pages [][]string
	for len(lines) > linesPerPage {
		pages = append(pages, lines[:linesPerPage])
		lines = lines[linesPerPage:]
	}
	pages = append(pages, lines)

	var buf bytes.Buffer
	var offsets []int
	object := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	buf.WriteString("%PDF-1.4\n")

	// Objects 1-3 are the catalog, page tree and font. Each page then takes
	// two objects: the page itself and its content stream.
	const firstPage = 4
	var kids strings.Builder
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", firstPage+2*i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), len(pages)))
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")

	for i, page := range pages {
		var stream bytes.Buffer
		stream.WriteString("BT /F1 10 Tf 50 750 Td 14 TL\n")
		for _, line := range page {
			encoded, missing := encodeWinAnsi(line)
			unsupported += missing
			stream.WriteString("(" + escapePDF(encoded) + ") Tj T*\n")
		}
		stream.WriteString("ET")

		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] "+
			"/Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", firstPage+2*i+1))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", stream.Len(), stream.String()))
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buf.Bytes(), unsupported
}

// encodeWinAnsi converts UTF-8 text to the single-byte encoding used by the
// PDF font, counting the characters it has to replace.
func encodeWinAnsi(s string) (string, int) {
	var b strings.Builder
	missing := 0
	for _, r := range strings.ReplaceAll(s, "\t", tabSpaces) {
		if r < ' ' || r == 0x7F || r == '\uFEFF' {
			continue
		}
		c, ok := charmap.Windows1252.EncodeRune(r)
		if !ok {
			c = '?'
			missing++
		}
		b.WriteByte(c)
	}
	return b.String(), missing
}

func escapePDF(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `(`, `\(`)
	s = strings.ReplaceAll(s, `)`, `\)`)
	return s
}

func wrapText(s string, width int) []string {
	// simple word wrap
	var result []string
	for _, line := range strings.Split(s, "\n") {
		if utf8.RuneCountInString(line) <= width {
			result = append(result, line)
			continue
		}
		var current []rune
		for _, field := range strings.Fields(line) {
			word := []rune(field)
			if len(current) > 0 && len(current)+1+len(word) > width {
				result = append(result, string(current))
				current = nil
			}
			if len(current) > 0 {
				current = append(current, ' ')
			}
			current = append(current, word...)
			// break words that are longer than a whole line
			for len(current) > width {
				result = append(result, string(current[:width]))
				current = current[width:]
			}
		}
		if len(current) > 0 {
			result = append(result, string(current))
		}
	}
	return result
}
