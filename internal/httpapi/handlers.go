package httpapi

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AliFnieer/morph/internal/detect"
	"github.com/AliFnieer/morph/internal/registry"
	"github.com/gin-gonic/gin"
)

var errTooLarge = errors.New("uploaded file exceeds the size limit")

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":        "ok",
		"version":       s.version,
		"uptimeSeconds": int64(time.Since(s.startedAt).Seconds()),
	})
}

func (s *Server) handleInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":               "morph",
		"version":            s.version,
		"mode":               "offline",
		"conversionCount":    len(s.conversions),
		"formatCount":        len(s.formats),
		"categoryCount":      len(s.categories),
		"categories":         s.categories,
		"maxUploadBytes":     s.maxUpload,
		"artifactTtlSeconds": int(s.store.ttl.Seconds()),
		"uptimeSeconds":      int64(time.Since(s.startedAt).Seconds()),
	})
}

func (s *Server) handleConversions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"count":       len(s.conversions),
		"conversions": s.conversions,
	})
}

func (s *Server) handleFormats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"count":   len(s.formats),
		"formats": s.formats,
	})
}

func (s *Server) handleConvert(c *gin.Context) {
	target := normalizeFormat(c.PostForm("to"))
	source := normalizeFormat(c.PostForm("from"))

	if target == "" {
		fail(c, http.StatusBadRequest, "missing_target", "A target format is required.")
		return
	}
	if !validFormatToken(target) {
		fail(c, http.StatusBadRequest, "invalid_target", "The target format contains invalid characters.")
		return
	}
	if source != "" && !validFormatToken(source) {
		fail(c, http.StatusBadRequest, "invalid_source", "The source format contains invalid characters.")
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "missing_file", "Attach a file using the \"file\" form field.")
		return
	}
	if fileHeader.Size <= 0 {
		fail(c, http.StatusBadRequest, "empty_file", "The uploaded file is empty.")
		return
	}
	if fileHeader.Size > s.maxUpload {
		failWithSuggestions(c, http.StatusRequestEntityTooLarge, "file_too_large",
			fmt.Sprintf("The uploaded file is larger than the %s limit.", humanBytes(s.maxUpload)), nil)
		return
	}

	workDir, err := os.MkdirTemp(s.tempDir, "job-")
	if err != nil {
		fail(c, http.StatusInternalServerError, "storage_error", "Could not create a workspace for this conversion.")
		return
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	ext := sourceExtension(fileHeader.Filename)
	if ext == "" && source != "" {
		ext = "." + source
	}
	if ext != "" && !validExtension(ext) {
		fail(c, http.StatusBadRequest, "invalid_filename", "The uploaded file extension is not supported.")
		return
	}

	inPath := filepath.Join(workDir, "input"+ext)
	upload, err := fileHeader.Open()
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "The uploaded file could not be read.")
		return
	}
	written, copyErr := copyToFile(inPath, upload, s.maxUpload)
	closeErr := upload.Close()
	if copyErr != nil {
		if errors.Is(copyErr, errTooLarge) {
			failWithSuggestions(c, http.StatusRequestEntityTooLarge, "file_too_large",
				fmt.Sprintf("The uploaded file is larger than the %s limit.", humanBytes(s.maxUpload)), nil)
			return
		}
		fail(c, http.StatusBadRequest, "invalid_file", "The uploaded file could not be stored.")
		return
	}
	if closeErr != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "The uploaded file could not be read.")
		return
	}
	if written == 0 {
		fail(c, http.StatusBadRequest, "empty_file", "The uploaded file is empty.")
		return
	}

	sourceFormat := source
	if sourceFormat == "" {
		detected, detectErr := detect.Detect(inPath)
		if detectErr != nil {
			failWithSuggestions(c, http.StatusUnprocessableEntity, "format_detection_failed",
				"Could not detect the input format. Choose a source format explicitly.", s.suggestions("", target))
			return
		}
		sourceFormat = detected
	}

	converter := registry.Get(sourceFormat, target)
	if converter == nil {
		failWithSuggestions(c, http.StatusUnprocessableEntity, "unsupported_conversion",
			fmt.Sprintf("morph cannot convert %s to %s yet.", strings.ToUpper(sourceFormat), strings.ToUpper(target)),
			s.suggestions(sourceFormat, target))
		return
	}

	outPath := filepath.Join(workDir, "output."+target)
	start := time.Now()
	if err := converter.Convert(inPath, outPath); err != nil {
		fail(c, http.StatusInternalServerError, "conversion_failed", "Conversion failed: "+err.Error())
		return
	}
	elapsed := time.Since(start)

	out, err := os.Open(outPath)
	if err != nil {
		fail(c, http.StatusInternalServerError, "conversion_failed", "The converted file could not be read.")
		return
	}
	defer func() { _ = out.Close() }()

	artifact, err := s.store.Save(outputName(fileHeader.Filename, target), contentTypeFor(target), out)
	if err != nil {
		fail(c, http.StatusInternalServerError, "storage_error", "The converted file could not be stored.")
		return
	}

	noStore(c)
	c.JSON(http.StatusCreated, gin.H{
		"id":          artifact.ID,
		"filename":    artifact.Filename,
		"contentType": artifact.ContentType,
		"size":        artifact.Size,
		"from":        sourceFormat,
		"to":          target,
		"converter":   converter.Name(),
		"durationMs":  elapsed.Milliseconds(),
		"downloadUrl": "/api/v1/download/" + artifact.ID,
		"expiresAt":   artifact.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleDownload(c *gin.Context) {
	id := c.Param("id")
	if !validID(id) {
		fail(c, http.StatusNotFound, "artifact_not_found", "This download link is invalid or has expired.")
		return
	}

	artifact, ok := s.store.Get(id)
	if !ok {
		fail(c, http.StatusNotFound, "artifact_not_found", "This download link is invalid or has expired.")
		return
	}
	if _, err := os.Stat(artifact.Path); err != nil {
		s.store.Delete(id)
		fail(c, http.StatusNotFound, "artifact_not_found", "This download link is invalid or has expired.")
		return
	}

	noStore(c)
	c.Header("Content-Type", artifact.ContentType)
	c.FileAttachment(artifact.Path, artifact.Filename)
}

func copyToFile(path string, r io.Reader, max int64) (int64, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}

	written, copyErr := io.Copy(f, io.LimitReader(r, max+1))
	closeErr := f.Close()
	if copyErr != nil {
		return written, copyErr
	}
	if closeErr != nil {
		return written, closeErr
	}
	if written > max {
		return written, errTooLarge
	}
	return written, nil
}

func (s *Server) suggestions(from, to string) []string {
	out := make([]string, 0, 6)
	seen := make(map[string]struct{})

	add := func(conversion registry.Conversion) {
		label := conversion.From + " -> " + conversion.To
		if _, ok := seen[label]; ok {
			return
		}
		seen[label] = struct{}{}
		out = append(out, label)
	}

	if from != "" {
		for _, conversion := range s.conversions {
			if conversion.From == from && conversion.To != to {
				add(conversion)
				if len(out) == 6 {
					return out
				}
			}
		}
	}
	if to != "" {
		for _, conversion := range s.conversions {
			if conversion.To == to && conversion.From != from {
				add(conversion)
				if len(out) == 6 {
					return out
				}
			}
		}
	}
	return out
}

func normalizeFormat(value string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), ".")
}

func validFormatToken(value string) bool {
	if value == "" || len(value) > 16 {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' {
			continue
		}
		return false
	}
	return true
}

func sourceExtension(name string) string {
	name = strings.ToLower(filepath.Base(name))
	for _, compound := range []string{".tar.gz", ".tar.xz", ".tar.bz2"} {
		if strings.HasSuffix(name, compound) {
			return compound
		}
	}
	ext := filepath.Ext(name)
	if ext == "" || !validExtension(ext) {
		return ""
	}
	return ext
}

func validExtension(ext string) bool {
	if len(ext) < 2 || len(ext) > 20 || !strings.HasPrefix(ext, ".") {
		return false
	}
	for _, r := range ext[1:] {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' {
			continue
		}
		return false
	}
	return true
}

func outputName(original, target string) string {
	base := trimKnownExtension(filepath.Base(original))
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		base = "converted"
	}
	return base + "." + target
}

func trimKnownExtension(name string) string {
	lower := strings.ToLower(name)
	for _, compound := range []string{".tar.gz", ".tar.xz", ".tar.bz2"} {
		if strings.HasSuffix(lower, compound) {
			return name[:len(name)-len(compound)]
		}
	}
	if ext := filepath.Ext(name); ext != "" {
		name = strings.TrimSuffix(name, ext)
	}
	if strings.HasSuffix(strings.ToLower(name), ".tar") {
		name = name[:len(name)-len(".tar")]
	}
	return name
}

func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	decoded, err := hex.DecodeString(id)
	return err == nil && len(decoded) == 16
}

func humanBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.0f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
