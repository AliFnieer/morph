package pdfconv

import (
	"math"
	"strings"
	"unicode"

	"github.com/ledongthuc/pdf"
)

const (
	// wordGap is the gap between two glyphs, relative to the font size, that
	// counts as a space.
	wordGap = 0.15
	// defaultWidth is used when a font does not say how wide a glyph is.
	defaultWidth = 500
	// maxForms limits how many embedded forms are followed on one page, as
	// forms can include each other.
	maxForms     = 500
	maxFormDepth = 8
)

// glyph is a piece of text and its place on the page, measured in the
// direction the text runs so that rotated text works the same way.
type glyph struct {
	text          string
	along, across float64
	width, size   float64
	angle         float64
}

func (g glyph) sameLine(prev glyph) bool {
	return math.Abs(g.angle-prev.angle) < 0.01 &&
		math.Abs(g.across-prev.across) <= max(g.size, prev.size)*0.4
}

// matrix is a pdf transformation [a b c d e f].
type matrix [6]float64

var identity = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4], m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

type font struct {
	enc       pdf.TextEncoding
	composite bool // codes are two bytes long
	widths    map[int]float64
	fallback  float64
	decoded   map[string]string
}

func newFont(v pdf.Value) *font {
	pf := pdf.Font{V: v}
	f := &font{
		enc:      pf.Encoder(),
		widths:   map[int]float64{},
		fallback: defaultWidth,
		decoded:  map[string]string{},
	}
	if v.Key("Subtype").Name() == "Type0" {
		f.composite = true
		f.readCompositeWidths(v.Key("DescendantFonts").Index(0))
		return f
	}
	if w := v.Key("FontDescriptor").Key("MissingWidth").Float64(); w > 0 {
		f.fallback = w
	}
	first, widths := int(v.Key("FirstChar").Int64()), v.Key("Widths")
	scale := 1.0
	if m := v.Key("FontMatrix"); v.Key("Subtype").Name() == "Type3" && m.Len() == 6 {
		scale = m.Index(0).Float64() * 1000
	}
	for i := 0; i < widths.Len(); i++ {
		f.widths[first+i] = widths.Index(i).Float64() * scale
	}
	return f
}

// readCompositeWidths reads the W array, which mixes "first [w1 w2 ...]" and
// "first last w" entries.
func (f *font) readCompositeWidths(v pdf.Value) {
	f.fallback = 1000
	if dw := v.Key("DW"); dw.Kind() != pdf.Null {
		f.fallback = dw.Float64()
	}
	w := v.Key("W")
	for i := 0; i+1 < w.Len(); {
		first, next := int(w.Index(i).Int64()), w.Index(i+1)
		if next.Kind() == pdf.Array {
			for j := 0; j < next.Len(); j++ {
				f.widths[first+j] = next.Index(j).Float64()
			}
			i += 2
			continue
		}
		last, width := min(int(next.Int64()), 0xFFFF), w.Index(i+2).Float64()
		for code := first; code <= last; code++ {
			f.widths[code] = width
		}
		i += 3
	}
}

func (f *font) decode(code string) string {
	s, ok := f.decoded[code]
	if !ok {
		s = strings.Map(func(r rune) rune {
			if r == unicode.ReplacementChar || (unicode.IsControl(r) && r != '\t') {
				return -1
			}
			return r
		}, f.enc.Decode(code))
		f.decoded[code] = s
	}
	return s
}

type textState struct {
	ctm                         matrix
	font                        *font
	size, charSpace, wordSpace  float64
	horizontal, leading, raised float64
}

type reader struct {
	glyphs []glyph
	forms  int
}

func pageGlyphs(p pdf.Page) []glyph {
	contents := p.V.Key("Contents")
	if contents.Kind() == pdf.Null {
		return nil
	}
	r := &reader{}
	r.read(contents, p.Resources(), textState{ctm: identity, horizontal: 1}, 0)
	return r.glyphs
}

// read follows the text operators of a content stream.
func (r *reader) read(content, resources pdf.Value, st textState, depth int) {
	fonts := map[string]*font{}
	var saved []textState
	tm, line := identity, identity

	nextLine := func(x, y float64) {
		line = matrix{1, 0, 0, 1, x, y}.mul(line)
		tm = line
	}
	show := func(s string) {
		if st.font == nil {
			return
		}
		n := 1
		if st.font.composite {
			n = 2
		}
		for ; len(s) >= n; s = s[n:] {
			code := int(s[0])
			if n == 2 {
				code = code<<8 | int(s[1])
			}
			w, ok := st.font.widths[code]
			if !ok {
				w = st.font.fallback
			}
			w = w / 1000 * st.size
			r.add(st.font.decode(s[:n]), w*st.horizontal, st.size,
				matrix{1, 0, 0, 1, 0, st.raised}.mul(tm).mul(st.ctm))

			w += st.charSpace
			if n == 1 && code == ' ' {
				w += st.wordSpace
			}
			tm = matrix{1, 0, 0, 1, w * st.horizontal, 0}.mul(tm)
		}
	}

	pdf.Interpret(content, func(stk *pdf.Stack, op string) {
		args := make([]pdf.Value, stk.Len())
		for i := len(args) - 1; i >= 0; i-- {
			args[i] = stk.Pop()
		}
		// Missing operands read as zero, so damaged files do not stop here.
		arg := func(i int) pdf.Value {
			if i < len(args) {
				return args[i]
			}
			return pdf.Value{}
		}
		num := func(i int) float64 { return arg(i).Float64() }
		full := func() matrix { return matrix{num(0), num(1), num(2), num(3), num(4), num(5)} }

		switch op {
		case "q":
			saved = append(saved, st)
		case "Q":
			if n := len(saved) - 1; n >= 0 {
				st, saved = saved[n], saved[:n]
			}
		case "cm":
			st.ctm = full().mul(st.ctm)
		case "BT":
			tm, line = identity, identity
		case "Tf":
			name := arg(0).Name()
			if fonts[name] == nil {
				fonts[name] = newFont(resources.Key("Font").Key(name))
			}
			st.font, st.size = fonts[name], num(1)
		case "Tc":
			st.charSpace = num(0)
		case "Tw":
			st.wordSpace = num(0)
		case "Tz":
			st.horizontal = num(0) / 100
		case "TL":
			st.leading = num(0)
		case "Ts":
			st.raised = num(0)
		case "Td":
			nextLine(num(0), num(1))
		case "TD":
			st.leading = -num(1)
			nextLine(num(0), num(1))
		case "Tm":
			line = full()
			tm = line
		case "T*":
			nextLine(0, -st.leading)
		case "Tj":
			show(arg(0).RawString())
		case "'":
			nextLine(0, -st.leading)
			show(arg(0).RawString())
		case "\"":
			st.wordSpace, st.charSpace = num(0), num(1)
			nextLine(0, -st.leading)
			show(arg(2).RawString())
		case "TJ":
			for i := 0; i < arg(0).Len(); i++ {
				if v := arg(0).Index(i); v.Kind() == pdf.String {
					show(v.RawString())
				} else {
					tm = matrix{1, 0, 0, 1, -v.Float64() / 1000 * st.size * st.horizontal, 0}.mul(tm)
				}
			}
		case "Do":
			form := resources.Key("XObject").Key(arg(0).Name())
			if form.Key("Subtype").Name() != "Form" || depth >= maxFormDepth || r.forms >= maxForms {
				return
			}
			r.forms++
			inner := st
			if m := form.Key("Matrix"); m.Len() == 6 {
				var fm matrix
				for i := range fm {
					fm[i] = m.Index(i).Float64()
				}
				inner.ctm = fm.mul(st.ctm)
			}
			res := form.Key("Resources")
			if res.Kind() == pdf.Null {
				res = resources
			}
			r.read(form, res, inner, depth+1)
		}
	})
}

// add records a glyph drawn with the given transformation.
func (r *reader) add(text string, width, size float64, m matrix) {
	scale := math.Hypot(m[0], m[1])
	if text == "" || scale == 0 {
		return
	}
	cos, sin := m[0]/scale, m[1]/scale
	r.glyphs = append(r.glyphs, glyph{
		text:   text,
		along:  m[4]*cos + m[5]*sin,
		across: m[5]*cos - m[4]*sin,
		width:  width * scale,
		size:   math.Abs(size) * math.Hypot(m[2], m[3]),
		angle:  math.Atan2(sin, cos),
	})
}
