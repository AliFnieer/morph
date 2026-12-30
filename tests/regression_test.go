package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func pipeMorph(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("./morph", args...)
	cmd.Dir = ".."
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("morph %v failed: %v\n%s", args, err, stderr.String())
	}
	return stdout.String()
}

func TestStdinUsesSourceFormat(t *testing.T) {
	const config = `{"name":"morph","port":8080}`
	cases := []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"json to yaml", config, []string{"--from", "json", "--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"json to toml", config, []string{"--from", "json", "--to", "toml"}, "name = 'morph'\nport = 8080\n"},
		{"upper-case from", config, []string{"--from", "JSON", "--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"json detected", config, []string{"--to", "yaml"}, "name: morph\nport: 8080\n"},
		{"yaml to toml", "port: 8080\n", []string{"--from", "yaml", "--to", "toml"}, "port = 8080\n"},
		{"plain text", "hello\n", []string{"--to", "txt"}, "hello\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args := append([]string{"--in", "-", "--out", "-"}, c.args...)
			if got := pipeMorph(t, c.stdin, args...); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// Checks the whole CLI, because the bug was in which converter got picked.
func TestMarkdownToHTMLIsRendered(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(in, []byte("# Title\n\nHello **world**\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got := pipeMorph(t, "", "--in", in, "--to", "html", "--out", "-")
	for _, want := range []string{"<h1>Title</h1>", "<strong>world</strong>"} {
		if !strings.Contains(got, want) {
			t.Errorf("output is missing %q:\n%s", want, got)
		}
	}
}
