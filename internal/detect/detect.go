package detect

import (
	"errors"
	"os"
	"strings"
)

func Detect(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Read magic bytes
	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	buf = buf[:n]

	ext := strings.ToLower(strings.TrimPrefix(getExt(path), "."))

	// Try magic first for common types
	if m := Magic(buf); m != "" {
		// ZIP could be zip or an office/epub container; prefer the extension
		if m == "zip" && ext != "" {
			return ext, nil
		}
		return m, nil
	}

	if ext == "" {
		return "", errors.New("could not detect format (no extension/magic match)")
	}
	return ext, nil
}

// Magic identifies a format from leading bytes alone, returning "" when the
// content has no known signature.
func Magic(buf []byte) string {
	if len(buf) < 4 {
		return ""
	}
	switch {
	case string(buf[:4]) == "\x89PNG":
		return "png"
	case buf[0] == 0xFF && buf[1] == 0xD8:
		return "jpg"
	case string(buf[:3]) == "GIF":
		return "gif"
	case string(buf[:4]) == "%PDF":
		return "pdf"
	case string(buf[:2]) == "PK":
		return "zip"
	}
	return ""
}

func getExt(path string) string {
	lower := strings.ToLower(path)
	for _, ext := range []string{".tar.gz", ".tar.xz", ".tar.bz2"} {
		if strings.HasSuffix(lower, ext) {
			return ext
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' {
			break
		}
	}
	return ""
}
