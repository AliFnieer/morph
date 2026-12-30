package dataconv

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/AliFnieer/morph/internal/registry"
	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string { return "morph-data" }
func (c *conv) From() []string {
	return []string{"yaml", "yml", "toml", "json", "jsonl", "ndjson", "ini", "env"}
}
func (c *conv) To() []string {
	return []string{"yaml", "yml", "toml", "json", "jsonl", "ndjson", "ini", "txt"}
}

// Supports leaves out lists of records as a source for formats that need a
// single set of keys.
func (c *conv) Supports(from, to string) bool {
	records := from == "jsonl" || from == "ndjson"
	return !records || (to != "toml" && to != "ini")
}

func (c *conv) Convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	inExt := getExt(in)
	outExt := getExt(out)

	var v interface{}

	if inExt == "yaml" || inExt == "yml" {
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
	} else if inExt == "toml" {
		if err := toml.Unmarshal(data, &v); err != nil {
			return err
		}
	} else if inExt == "json" {
		if err := unmarshalJSON(data, &v); err != nil {
			return err
		}
	} else if inExt == "jsonl" || inExt == "ndjson" {
		lines := strings.Split(string(data), "\n")
		var arr []interface{}
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if l == "" {
				continue
			}
			var item interface{}
			if err := unmarshalJSON([]byte(l), &item); err != nil {
				return err
			}
			arr = append(arr, item)
		}
		v = arr
		if outExt == "jsonl" || outExt == "ndjson" {
			var b strings.Builder
			for _, item := range arr {
				jb, _ := json.Marshal(item)
				b.Write(jb)
				b.WriteString("\n")
			}
			return os.WriteFile(out, []byte(b.String()), 0644)
		}
	} else if inExt == "ini" || inExt == "env" {
		m := map[string]string{}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				m[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
		v = m
		if outExt == "json" {
			b, _ := json.MarshalIndent(v, "", "  ")
			return os.WriteFile(out, b, 0644)
		}
	} else {
		// try as text
		v = string(data)
	}

	if outExt == "json" {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			b = data
		}
		return os.WriteFile(out, b, 0644)
	}
	if outExt == "yaml" || outExt == "yml" {
		b, err := yaml.Marshal(v)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0644)
	}
	if outExt == "toml" {
		b, err := toml.Marshal(v)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0644)
	}
	if outExt == "jsonl" || outExt == "ndjson" {
		if arr, ok := v.([]interface{}); ok {
			var b strings.Builder
			for _, item := range arr {
				jb, _ := json.Marshal(item)
				b.Write(jb)
				b.WriteString("\n")
			}
			return os.WriteFile(out, []byte(b.String()), 0644)
		}
		jb, _ := json.Marshal(v)
		return os.WriteFile(out, append(jb, '\n'), 0644)
	}
	if outExt == "ini" || outExt == "env" {
		if m, ok := v.(map[string]interface{}); ok {
			var b strings.Builder
			for k, val := range m {
				b.WriteString(k)
				b.WriteString("=")
				b.WriteString(toStr(val))
				b.WriteString("\n")
			}
			return os.WriteFile(out, []byte(b.String()), 0644)
		}
		if m, ok := v.(map[string]string); ok {
			var b strings.Builder
			for k, val := range m {
				b.WriteString(k)
				b.WriteString("=")
				b.WriteString(val)
				b.WriteString("\n")
			}
			return os.WriteFile(out, []byte(b.String()), 0644)
		}
	}
	if outExt == "ini" || outExt == "env" {
		return errors.New("ini output needs a single set of keys, not a list")
	}
	if outExt == "txt" {
		if s, ok := v.(string); ok {
			return os.WriteFile(out, []byte(s), 0644)
		}
		jb, _ := json.MarshalIndent(v, "", "  ")
		return os.WriteFile(out, jb, 0644)
	}

	return os.WriteFile(out, data, 0644)
}

// unmarshalJSON decodes data like json.Unmarshal, but keeps integers as
// integers instead of turning every number into a float64.
func unmarshalJSON(data []byte, v *interface{}) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw interface{}
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("invalid JSON: unexpected data after top-level value")
	}
	val, err := convertNumbers(raw)
	if err != nil {
		return err
	}
	*v = val
	return nil
}

// convertNumbers replaces each json.Number with an int64 when it fits and a
// float64 otherwise.
func convertNumbers(v interface{}) (interface{}, error) {
	var err error
	switch t := v.(type) {
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i, nil
		}
		return t.Float64()
	case map[string]interface{}:
		for k, item := range t {
			if t[k], err = convertNumbers(item); err != nil {
				return nil, err
			}
		}
	case []interface{}:
		for i, item := range t {
			if t[i], err = convertNumbers(item); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}

func toStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func getExt(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return strings.ToLower(path[i+1:])
		}
		if path[i] == '/' || path[i] == '\\' {
			break
		}
	}
	return ""
}

type Conv = conv
