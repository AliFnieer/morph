package registry

// Conversion describes a single source -> target format pair exposed by the
// registry. It is the serializable shape used by the HTTP API and the UI.
type Conversion struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Via      string `json:"via"`
	Category string `json:"category"`
}

type conversionKey struct {
	from string
	to   string
}

// Conversions returns every registered source -> target pair, de-duplicated
// while preserving registration order.
func Conversions() []Conversion {
	seen := make(map[conversionKey]struct{})
	out := make([]Conversion, 0, Count())
	for _, c := range converters {
		category := category(c.Name())
		for _, from := range c.From() {
			for _, to := range c.To() {
				key := conversionKey{from: from, to: to}
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				out = append(out, Conversion{
					From:     from,
					To:       to,
					Via:      c.Name(),
					Category: category,
				})
			}
		}
	}
	return out
}

// Category exposes the human readable group for a converter name.
func Category(name string) string {
	return category(name)
}
