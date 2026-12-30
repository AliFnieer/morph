package registry

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
)

type Converter interface {
	Convert(in, out string) error
	Name() string
	From() []string
	To() []string
}

// Selective is implemented by converters that cannot handle every combination
// of their From and To formats.
type Selective interface {
	Supports(from, to string) bool
}

var converters []Converter

func Register(c Converter) {
	converters = append(converters, c)
}

func supports(c Converter, from, to string) bool {
	if !slices.Contains(c.From(), from) || !slices.Contains(c.To(), to) {
		return false
	}
	selective, ok := c.(Selective)
	return !ok || selective.Supports(from, to)
}

// pairsOf returns the conversions a converter performs. Writing a format back
// to itself is allowed but is not a conversion, so it is left out.
func pairsOf(c Converter) []Pair {
	var out []Pair
	for _, f := range c.From() {
		for _, t := range c.To() {
			if f != t && supports(c, f, t) {
				out = append(out, Pair{From: f, To: t})
			}
		}
	}
	return out
}

func Get(from, to string) Converter {
	var best Converter
	bestScope := 0

	for _, c := range converters {
		if !supports(c, from, to) {
			continue
		}

		// Prefer the most specific converter so narrow implementations (for
		// example the text or OOXML writers) are not shadowed by broad
		// pass-through converters that happen to claim the same pair.
		scope := len(pairsOf(c))
		if best == nil || scope < bestScope {
			best = c
			bestScope = scope
		}
	}

	return best
}

func List() {
	fmt.Print("Supported conversions (registered):\n\n")
	groups := map[string]map[string]bool{}
	for _, c := range converters {
		cat := category(c.Name())
		if groups[cat] == nil {
			groups[cat] = map[string]bool{}
		}
		for _, p := range pairsOf(c) {
			groups[cat][fmt.Sprintf("%s -> %s", p.From, p.To)] = true
		}
	}
	var cats []string
	for k := range groups {
		cats = append(cats, k)
	}
	sort.Strings(cats)
	for _, cat := range cats {
		fmt.Printf("[%s]\n", cat)
		var items []string
		for k := range groups[cat] {
			items = append(items, k)
		}
		sort.Strings(items)
		for _, it := range items {
			fmt.Printf("  %s\n", it)
		}
		fmt.Println()
	}
}

func ListJSON() {
	type pair struct {
		From     string `json:"from"`
		To       string `json:"to"`
		Via      string `json:"via"`
		Category string `json:"category"`
	}
	var out []pair
	seen := map[Pair]bool{}
	for _, c := range converters {
		cat := category(c.Name())
		for _, p := range pairsOf(c) {
			if seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, pair{From: p.From, To: p.To, Via: c.Name(), Category: cat})
		}
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
}

func category(name string) string {
	switch name {
	case "stdlib-image", "x/image", "x/image-tiff":
		return "Images"
	case "oksvg":
		return "Vector"
	case "morph-data":
		return "Data/Config"
	case "stdlib-text", "morph-html":
		return "Text/Markup"
	case "morph-pdf", "morph-pdf-reader":
		return "Documents"
	case "morph-ooxml", "morph-ooxml-writer", "morph-ooxml-xlsx-writer":
		return "Office (OOXML)"
	case "morph-odf":
		return "Office (ODF)"
	case "morph-epub":
		return "Ebooks"
	case "morph-rtf":
		return "Documents"
	case "morph-archive":
		return "Archives"
	case "morph-audio":
		return "Audio"
	default:
		return "Other"
	}
}

type Pair struct {
	From string
	To   string
}

func AllPairs() []Pair {
	seen := map[Pair]bool{}
	var out []Pair
	for _, c := range converters {
		for _, p := range pairsOf(c) {
			if seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
