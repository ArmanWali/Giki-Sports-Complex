package content_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"giki-sports-backend/internal/content"
)

// uploadFile describes one multipart part for the upload tests.
type uploadFile struct {
	field, name string
	body        []byte
}

// newUploadApp raises Fiber's body limit above the handler's own 10 MB per-file rule so
// the handler check is what gets exercised. The production server in backend/main.go
// uses Fiber's default 4 MB body limit, which rejects such requests before the handler runs
// (recorded as finding CON-F1 in docs/m3-se423-construction-report.md).
func newUploadApp() *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: 32 * 1024 * 1024})
	h := content.NewHandler(&fakeContentRepo{}, 0)
	app.Post("/upload", h.UploadImages)
	return app
}

func postUpload(t *testing.T, app *fiber.App, files []uploadFile) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range files {
		part, err := w.CreateFormFile(f.field, f.name)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(f.body); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest("POST", "/upload", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestUploadImages_Success_SavesFilesAndReturnsURLs(t *testing.T) {
	t.Chdir(t.TempDir()) // handler writes to ./uploads relative to the working directory
	app := newUploadApp()

	status, body := postUpload(t, app, []uploadFile{
		{"images", "Trophy.PNG", []byte("png-bytes")},
		{"image", "team.jpg", []byte("jpg-bytes")},
	})
	if status != 200 {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	urls, _ := body["urls"].([]any)
	if len(urls) != 2 {
		t.Fatalf("expected 2 urls, got %v", body["urls"])
	}
	for _, u := range urls {
		s := u.(string)
		if !strings.HasPrefix(s, "/uploads/") {
			t.Fatalf("unexpected url %q", s)
		}
		if _, err := os.Stat(filepath.Join("uploads", filepath.Base(s))); err != nil {
			t.Fatalf("saved file missing for %q: %v", s, err)
		}
	}
	if !strings.HasSuffix(urls[0].(string), ".png") {
		t.Fatalf("extension must be lower-cased, got %q", urls[0])
	}
}

func TestUploadImages_Rejections(t *testing.T) {
	tooMany := make([]uploadFile, content.MaxImagesPerItem+1)
	for i := range tooMany {
		tooMany[i] = uploadFile{"images", fmt.Sprintf("p%d.png", i), []byte("x")}
	}
	tests := []struct {
		name  string
		files []uploadFile
	}{
		{"no files in a valid multipart body", nil},
		{"file under an unexpected field name", []uploadFile{{"photo", "a.png", []byte("x")}}},
		{"unsupported extension", []uploadFile{{"images", "run.exe", []byte("x")}}},
		{"no extension", []uploadFile{{"images", "README", []byte("x")}}},
		{"more files than allowed", tooMany},
		{"file over 10 MB", []uploadFile{{"images", "big.png", bytes.Repeat([]byte("a"), 10*1024*1024+1)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			status, body := postUpload(t, newUploadApp(), tt.files)
			if status != 400 {
				t.Fatalf("status = %d, want 400 (body %v)", status, body)
			}
			if msg, _ := body["error"].(string); msg == "" {
				t.Fatalf("expected an error message, got %v", body)
			}
			if entries, _ := os.ReadDir("uploads"); len(entries) != 0 && tt.name != "file over 10 MB" {
				// a rejected request must not leave files behind (first-file rejections only)
				t.Fatalf("unexpected files saved: %v", entries)
			}
		})
	}
}

func TestUploadImages_NotMultipart_Returns400(t *testing.T) {
	t.Chdir(t.TempDir())
	req := httptest.NewRequest("POST", "/upload", strings.NewReader(`{"a":1}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := newUploadApp().Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}
