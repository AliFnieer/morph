package ooxmlconv

import (
	"archive/zip"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/AliFnieer/morph/internal/doctext"
)

// maxColumns is the widest sheet Excel supports.
const maxColumns = 16384

// richText is a string that is either plain or split into formatted runs.
type richText struct {
	T string `xml:"t"`
	R []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (r richText) String() string {
	s := r.T
	for _, run := range r.R {
		s += run.T
	}
	return s
}

type xlsxRow struct {
	Cells []struct {
		Ref    string   `xml:"r,attr"`
		Type   string   `xml:"t,attr"`
		Value  string   `xml:"v"`
		Inline richText `xml:"is"`
	} `xml:"c"`
}

// extractXlsx returns the first worksheet as CSV.
func extractXlsx(r *zip.ReadCloser) (string, error) {
	var shared []string
	for _, f := range r.File {
		if f.Name == "xl/sharedStrings.xml" {
			_, err := doctext.ReadFile(f, func(part io.Reader) (string, error) {
				return "", eachElement(part, "si", func(d *xml.Decoder, start xml.StartElement) error {
					var s richText
					if err := d.DecodeElement(&s, &start); err != nil {
						return err
					}
					shared = append(shared, s.String())
					return nil
				})
			})
			if err != nil {
				return "", err
			}
		}
	}
	for _, f := range r.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
			return doctext.ReadFile(f, func(part io.Reader) (string, error) {
				return sheetToCSV(part, shared)
			})
		}
	}
	return "", errors.New("not a valid document: no worksheet found")
}

func sheetToCSV(part io.Reader, shared []string) (string, error) {
	var out strings.Builder
	w := csv.NewWriter(&out)
	err := eachElement(part, "row", func(d *xml.Decoder, start xml.StartElement) error {
		var row xlsxRow
		if err := d.DecodeElement(&row, &start); err != nil {
			return err
		}
		var cells []string
		for _, c := range row.Cells {
			// Empty cells are usually left out of the file, so go by the
			// reference to keep columns aligned.
			if col := columnIndex(c.Ref); col > len(cells) {
				cells = append(cells, make([]string, col-len(cells))...)
			}
			value := c.Value
			switch c.Type {
			case "s":
				if i, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && i >= 0 && i < len(shared) {
					value = shared[i]
				}
			case "inlineStr":
				value = c.Inline.String()
			}
			cells = append(cells, value)
		}
		if len(cells) == 0 {
			return nil
		}
		return w.Write(cells)
	})
	if err != nil {
		return "", err
	}
	w.Flush()
	return out.String(), w.Error()
}

// columnIndex returns the zero-based column of a cell reference such as "AB12",
// or -1 when there is none.
func columnIndex(ref string) int {
	col := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		if col = col*26 + int(r-'A') + 1; col > maxColumns {
			return -1
		}
	}
	return col - 1
}

// eachElement calls fn for every element with the given local name.
func eachElement(r io.Reader, name string, fn func(*xml.Decoder, xml.StartElement) error) error {
	d := doctext.NewDecoder(r)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == name {
			if err := fn(d, start); err != nil {
				return err
			}
		}
	}
}
