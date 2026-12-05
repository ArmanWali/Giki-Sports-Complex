package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RF-03 (M3 refactoring): the domain-error -> HTTP-status chain that was
// duplicated in CreateDraft, GetDraftByID, UpdateDraft and PublishDraft is now
// one ordered table. These cases pin the mapping every handler relied on.
func TestRespondDraftError_Mapping(t *testing.T) {
	id := uuid.New()
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string // "" = take err.Error()
	}{
		{"incomplete draft (checked before invalid input)", &IncompleteDraftError{ID: id, Reason: "missing title"}, 422, ""},
		{"typed not found", &DraftNotFoundError{ID: id}, 404, "draft not found"},
		{"sentinel not found", ErrDraftNotFound, 404, "draft not found"},
		{"wrapped not found", fmt.Errorf("repo: %w", ErrDraftNotFound), 404, "draft not found"},
		{"not a draft", &NotADraftError{ID: id, Status: "published"}, 409, "content item is not a draft"},
		{"validation", &DraftValidationError{Message: "title too long"}, 400, ""},
		{"invalid kind", &InvalidKindError{}, 400, ""},
		{"deadline", context.DeadlineExceeded, 503, "service unavailable: request timed out"},
		{"unexpected", errors.New("pq: connection refused"), 500, "internal server error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c *fiber.Ctx) error {
				return respondDraftError(c, tc.err, "test op", id, time.Second)
			})
			resp, err := app.Test(httptest.NewRequest("GET", "/", nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			raw, _ := io.ReadAll(resp.Body)
			var body ErrorResponse
			_ = json.Unmarshal(raw, &body)
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			want := tc.wantMsg
			if want == "" {
				want = tc.err.Error()
			}
			if body.Error != want {
				t.Fatalf("message = %q, want %q", body.Error, want)
			}
		})
	}
}

func TestRespondDraftError_DoesNotLeakInternalDetails(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return respondDraftError(c, errors.New("password=hunter2 host=10.0.0.5"), "test op", uuid.Nil, time.Second)
	})
	resp, _ := app.Test(httptest.NewRequest("GET", "/", nil))
	raw, _ := io.ReadAll(resp.Body)
	if string(raw) != `{"error":"internal server error"}` {
		t.Fatalf("internal error leaked to client: %s", raw)
	}
}
