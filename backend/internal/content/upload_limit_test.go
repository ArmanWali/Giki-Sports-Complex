package content_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"giki-sports-backend/internal/content"
)

// newServerLikeApp mirrors the production Fiber configuration in backend/main.go, which sets
// BodyLimit from content.UploadBodyLimit. Unlike newUploadApp it does NOT raise the limit.
func newServerLikeApp() *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: content.UploadBodyLimit})
	app.Post("/upload", content.NewHandler(&fakeContentRepo{}, 0).UploadImages)
	return app
}

// CON-F1: the handler documents a 10 MB per-file rule, so a 9 MB image must be accepted by
// the real server configuration, and an 11 MB image must be refused by the handler's own check
// (HTTP 400 with the size message), not by the transport layer.
func TestUploadImages_ServerBodyLimit_MatchesPerFileRule(t *testing.T) {
	t.Run("9 MB image is accepted", func(t *testing.T) {
		t.Chdir(t.TempDir())
		status, body := postUpload(t, newServerLikeApp(), []uploadFile{
			{"images", "photo.png", bytes.Repeat([]byte("a"), 9*1024*1024)},
		})
		if status != 200 {
			t.Fatalf("status = %d, want 200 (body %v)", status, body)
		}
	})

	t.Run("11 MB image is refused by the handler rule", func(t *testing.T) {
		t.Chdir(t.TempDir())
		status, body := postUpload(t, newServerLikeApp(), []uploadFile{
			{"images", "huge.png", bytes.Repeat([]byte("a"), 11*1024*1024)},
		})
		if status != 400 {
			t.Fatalf("status = %d, want 400 (body %v)", status, body)
		}
		if msg, _ := body["error"].(string); !strings.Contains(msg, "10MB") {
			t.Fatalf("expected the handler's 10MB message, got %q", msg)
		}
	})
}
