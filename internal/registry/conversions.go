package registry

// Conversion describes a single source -> target format pair exposed by the
// registry. It is the serializable shape used by the HTTP API and the UI.
type Conversion struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Via      string `json:"via"`
	Category string `json:"category"`
}

// Conversions returns every registered source -> target pair, de-duplicated
// while preserving registration order.
func Conversions() []Conversion {
	seen := make(map[Pair]struct{})
	out := make([]Conversion, 0, Count())
	for _, c := range converters {
		category := category(c.Name())
		for _, p := range pairsOf(c) {
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			out = append(out, Conversion{
				From:     p.From,
				To:       p.To,
				Via:      c.Name(),
				Category: category,
			})
		}
	}
	return out
}

// Category exposes the human readable group for a converter name.
func Category(name string) string {
	return category(name)
}
