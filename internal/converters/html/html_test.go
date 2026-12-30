package htmlconv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownToHTML(t *testing.T) {
	src := "# Title\n\nHello **world** & `a<b`.\n\n- one\n- two\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n<b>raw</b>\n"
	dir := t.TempDir()
	in := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(in, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{"html", "htm"} {
		out := filepath.Join(dir, "notes."+ext)
		if err := (&conv{}).Convert(in, out); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		got := string(data)
		for _, want := range []string{
			"<!DOCTYPE html>", `<meta charset="utf-8">`, "<h1>Title</h1>",
			"<strong>world</strong>", "&amp;", "<code>a&lt;b</code>",
			"<li>one</li>", "<td>1</td>", "<b>raw</b>",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("%s output is missing %q:\n%s", ext, want, got)
			}
		}
	}
}
