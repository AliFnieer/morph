package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "github.com/AliFnieer/morph/internal/register"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()

	server, err := New(Config{
		Version: "test",
		TempDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return server
}

func TestHealth(t *testing.T) {
	server := newTestServer(t)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" || body.Version != "test" {
		t.Fatalf("body = %+v, want status ok and version test", body)
	}
}

func TestConvertCSVToJSONUsesSpecificConverter(t *testing.T) {
	server := newTestServer(t)

	var payload bytes.Buffer
	form := multipart.NewWriter(&payload)
	file, err := form.CreateFormFile("file", "people.csv")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := file.Write([]byte("name,age\nalice,30\nbob,25\n")); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := form.WriteField("to", "json"); err != nil {
		t.Fatalf("write field: %v", err)
	}
	if err := form.Close(); err != nil {
		t.Fatalf("close form: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/convert", &payload)
	req.Header.Set("Content-Type", form.FormDataContentType())
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}

	var result struct {
		Converter   string `json:"converter"`
		DownloadURL string `json:"downloadUrl"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Converter != "stdlib-text" {
		t.Fatalf("converter = %q, want stdlib-text", result.Converter)
	}
	if result.DownloadURL == "" {
		t.Fatal("downloadUrl is empty")
	}

	download := httptest.NewRecorder()
	server.Handler().ServeHTTP(download, httptest.NewRequest(http.MethodGet, result.DownloadURL, nil))
	if download.Code != http.StatusOK {
		t.Fatalf("download status = %d, want %d", download.Code, http.StatusOK)
	}

	var rows []map[string]string
	if err := json.Unmarshal(download.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode converted JSON: %v", err)
	}
	if len(rows) != 2 || rows[0]["name"] != "alice" {
		t.Fatalf("rows = %+v, want alice and bob", rows)
	}
}
