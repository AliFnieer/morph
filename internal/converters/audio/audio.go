package audioconv

import (
	"encoding/binary"
	"errors"
	"os"

	"github.com/AliFnieer/morph/internal/registry"
)

type conv struct{}

func init() {
	registry.Register(&conv{})
}

func (c *conv) Name() string   { return "morph-audio" }
func (c *conv) From() []string { return []string{"wav"} }
func (c *conv) To() []string   { return []string{"raw"} }

func (c *conv) Convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	samples, err := wavSamples(data)
	if err != nil {
		return err
	}
	return os.WriteFile(out, samples, 0644)
}

// wavSamples returns the contents of the data chunk, which may come after
// other chunks such as metadata.
func wavSamples(data []byte) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, errors.New("not a valid wav file")
	}
	for rest := data[12:]; len(rest) >= 8; {
		size := uint64(binary.LittleEndian.Uint32(rest[4:8]))
		id, body := string(rest[:4]), rest[8:]
		if id == "data" {
			return body[:min(size, uint64(len(body)))], nil
		}
		size += size % 2 // chunks are padded to an even length
		if size > uint64(len(body)) {
			break
		}
		rest = body[size:]
	}
	return nil, errors.New("not a valid wav file: no audio data")
}

type Conv = conv
