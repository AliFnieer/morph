package doctext

import (
	"io"
	"strings"
	"testing"
)

func TestExtract(t *testing.T) {
	cases := []struct {
		name    string
		extract func(io.Reader) (string, error)
		in      string
		want    string
	}{
		{"docx paragraphs and entities", OOXML,
			"<w:body>\n <w:p><w:r><w:t>One &amp; </w:t></w:r><w:r><w:t>only</w:t></w:r></w:p>\n <w:p><w:r><w:t>Two</w:t><w:br/><w:t>Three</w:t><w:tab/><w:t>x</w:t></w:r></w:p></w:body>",
			"One & only\nTwo\nThree\tx\n"},
		{"docx properties, fields and fallbacks", OOXML,
			`<w:p><w:pPr><w:tabs><w:tab w:val="left"/></w:tabs></w:pPr><w:instrText>PAGE</w:instrText><mc:AlternateContent><mc:Choice><w:t>a</w:t></mc:Choice><mc:Fallback><w:t>a</w:t></mc:Fallback></mc:AlternateContent></w:p>`,
			"a\n"},
		{"docx table", OOXML,
			"<w:tbl><w:tr><w:tc><w:p><w:t>a</w:t></w:p></w:tc><w:tc><w:p/></w:tc><w:tc><w:p><w:t>c</w:t></w:p></w:tc></w:tr><w:tr><w:tc><w:p><w:t>d</w:t></w:p></w:tc></w:tr></w:tbl>",
			"a\t\tc\nd\n"},
		{"odt", ODF,
			`<office:text><text:h>Title</text:h><text:p>a<text:s text:c="3"/>b &lt;c&gt;<text:line-break/><text:span>d
   e</text:span></text:p><text:tracked-changes><text:p>gone</text:p></text:tracked-changes></office:text>`,
			"Title\na   b <c>\nd e\n"},
		{"ods repeats", ODF,
			`<table:table><table:table-row table:number-rows-repeated="2"><table:table-cell table:number-columns-repeated="2"><text:p>7</text:p></table:table-cell><table:table-cell table:number-columns-repeated="2"/><table:table-cell><text:p>x</text:p></table:table-cell><table:table-cell table:number-columns-repeated="16000"/></table:table-row><table:table-row table:number-rows-repeated="1048000"><table:table-cell table:number-columns-repeated="16384"/></table:table-row></table:table>`,
			"7\t7\t\t\tx\n7\t7\t\t\tx\n"},
		{"html", HTML,
			"<html><head><title>T</title><style>p{}</style></head><body>\n<h1>Head</h1>\n<p>one\n  <b>two</b>&nbsp;&amp; three</p><p>four<br/>five</p><pre>a\n  b</pre><table><tr><td>1</td><td>2</td></tr></table></body></html>",
			"Head\none two\u00a0& three\nfour\nfive\na\n  b\n1\t2\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.extract(strings.NewReader(c.in))
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestExtractLimitsRepeatedText(t *testing.T) {
	in := `<table:table-row table:number-rows-repeated="200000000"><table:table-cell><text:p>boom</text:p></table:table-cell></table:table-row>`
	if _, err := ODF(strings.NewReader(in)); err != errTooLarge {
		t.Errorf("err = %v, want %v", err, errTooLarge)
	}
}

func TestExtractReportsBrokenXML(t *testing.T) {
	if _, err := OOXML(strings.NewReader("<w:p><w:t>cut o")); err == nil {
		t.Error("expected an error for truncated XML")
	}
}
