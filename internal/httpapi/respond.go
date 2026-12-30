package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type apiError struct {
	Code        string   `json:"code"`
	Message     string   `json:"message"`
	Suggestions []string `json:"suggestions,omitempty"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorEnvelope{Error: apiError{Code: code, Message: message}})
}

func failWithSuggestions(c *gin.Context, status int, code, message string, suggestions []string) {
	c.AbortWithStatusJSON(status, errorEnvelope{
		Error: apiError{Code: code, Message: message, Suggestions: suggestions},
	})
}

func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
}

var contentTypeByFormat = map[string]string{
	"avif":    "image/avif",
	"bin":     "application/octet-stream",
	"bmp":     "image/bmp",
	"bz2":     "application/x-bzip2",
	"csv":     "text/csv; charset=utf-8",
	"dat":     "application/octet-stream",
	"docx":    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"env":     "text/plain; charset=utf-8",
	"epub":    "application/epub+zip",
	"flv":     "video/x-flv",
	"gif":     "image/gif",
	"gz":      "application/gzip",
	"heic":    "image/heic",
	"heif":    "image/heif",
	"htm":     "text/html; charset=utf-8",
	"html":    "text/html; charset=utf-8",
	"ico":     "image/x-icon",
	"ini":     "text/plain; charset=utf-8",
	"jpeg":    "image/jpeg",
	"jpg":     "image/jpeg",
	"json":    "application/json; charset=utf-8",
	"jsonl":   "application/x-ndjson; charset=utf-8",
	"log":     "text/plain; charset=utf-8",
	"md":      "text/markdown; charset=utf-8",
	"mkv":     "video/x-matroska",
	"mov":     "video/quicktime",
	"mp4":     "video/mp4",
	"ndjson":  "application/x-ndjson; charset=utf-8",
	"odp":     "application/vnd.oasis.opendocument.presentation",
	"ods":     "application/vnd.oasis.opendocument.spreadsheet",
	"odt":     "application/vnd.oasis.opendocument.text",
	"pcm":     "audio/L16",
	"pdf":     "application/pdf",
	"png":     "image/png",
	"pptx":    "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"raw":     "application/octet-stream",
	"rtf":     "application/rtf",
	"svg":     "image/svg+xml",
	"tar":     "application/x-tar",
	"tar.bz2": "application/x-bzip2",
	"tar.gz":  "application/gzip",
	"tar.xz":  "application/x-xz",
	"tbz2":    "application/x-bzip2",
	"tgz":     "application/gzip",
	"tif":     "image/tiff",
	"tiff":    "image/tiff",
	"toml":    "application/toml; charset=utf-8",
	"tsv":     "text/tab-separated-values; charset=utf-8",
	"txt":     "text/plain; charset=utf-8",
	"wav":     "audio/wav",
	"webm":    "video/webm",
	"webp":    "image/webp",
	"xlsx":    "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"xml":     "application/xml; charset=utf-8",
	"xz":      "application/x-xz",
	"yaml":    "application/yaml; charset=utf-8",
	"yml":     "application/yaml; charset=utf-8",
	"zip":     "application/zip",
}

func contentTypeFor(format string) string {
	if ct, ok := contentTypeByFormat[format]; ok {
		return ct
	}
	return "application/octet-stream"
}

func statusText(status int) string {
	return http.StatusText(status)
}
