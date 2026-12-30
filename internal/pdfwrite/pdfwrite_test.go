package pdfwrite

import (
	"strings"
	"testing"
)

func TestUnsupportedCharactersAreCounted(t *testing.T) {
	if _, n := buildPDF([]string{"aé", "مر"}); n != 2 {
		t.Errorf("unsupported = %d, want 2", n)
	}
}

func TestWrapTextLimitsWidth(t *testing.T) {
	long := strings.Repeat("é", 30)
	got := wrapText("aa bb "+long+" cc", 10)
	for _, line := range got {
		if len([]rune(line)) > 10 {
			t.Errorf("line %q is wider than 10", line)
		}
	}
	if joined := strings.Join(got, ""); strings.Count(joined, "é") != 30 || !strings.Contains(joined, "cc") {
		t.Errorf("wrapping lost text: %q", got)
	}
}
