package facility

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Request body limits for admin write endpoints.
const (
	maxFacilityBodyBytes = 8192 // facility create/update (name, description, status fields)
	maxScheduleBodyBytes = 4096 // schedule create/update (day, times, audience)
)

// requestError is an HTTP-level rejection of a malformed request, produced by the
// shared request helpers below and written by the handler with send().
type requestError struct {
	status  int
	message string
}

func (e *requestError) Error() string { return e.message }

func (e *requestError) send(c *fiber.Ctx) error {
	return c.Status(e.status).JSON(ErrorResponse{Error: e.message})
}

// slugParam extracts and normalises the :slug route parameter.
// An empty slug is reported as 404, matching the behaviour of an unknown facility.
func slugParam(c *fiber.Ctx) (string, *requestError) {
	raw := c.Params("slug")
	slug, err := url.PathUnescape(raw)
	if err != nil {
		slug = raw
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return "", &requestError{fiber.StatusNotFound, "facility not found"}
	}
	return slug, nil
}

// decodeStrictJSON enforces the defensive input contract for every facility write
// endpoint: Content-Type must be application/json, the body must be non-empty and
// at most maxBytes, unknown fields are rejected, and exactly one JSON object is allowed.
//
// Extracted in M3 (refactoring RF-01) from four copy-pasted ~35-line blocks in
// CreateFacility, UpdateFacility, CreateSchedule and UpdateSchedule.
func decodeStrictJSON(c *fiber.Ctx, maxBytes int, dst any) *requestError {
	mediaType, _, _ := mime.ParseMediaType(c.Get("Content-Type"))
	if mediaType != "application/json" {
		return &requestError{fiber.StatusUnsupportedMediaType, "unsupported media type: Content-Type must be application/json"}
	}

	body := c.Body()
	if len(body) == 0 {
		return &requestError{fiber.StatusBadRequest, "request body cannot be empty"}
	}
	if len(body) > maxBytes {
		return &requestError{fiber.StatusRequestEntityTooLarge, "request body too large"}
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &requestError{fiber.StatusBadRequest, fmt.Sprintf("malformed request payload: %v", err)}
	}
	if dec.More() {
		return &requestError{fiber.StatusBadRequest, "malformed request payload: unexpected extra tokens after JSON object"}
	}
	return nil
}

// acceptedTimestampLayouts lists, in order of preference, the formats accepted for
// statusUntil: full RFC 3339, and the zone-less forms an HTML datetime-local input sends.
var acceptedTimestampLayouts = []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02T15:04:05"}

// parseFlexibleTimestamp replaces a three-level nested if/else "arrow" of time.Parse
// calls (RF-01). It returns the error from the last layout tried, as before.
func parseFlexibleTimestamp(raw string) (time.Time, error) {
	var lastErr error
	for _, layout := range acceptedTimestampLayouts {
		t, err := time.Parse(layout, raw)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

// optionalClearable interprets an optional PATCH-style string field:
// nil = leave unchanged, blank = clear the stored value, otherwise the trimmed value.
// Replaces three copies of the same trim/clear logic in UpdateFacility (RF-01).
func optionalClearable(field *string) (value *string, clear bool) {
	if field == nil {
		return nil, false
	}
	trimmed := strings.TrimSpace(*field)
	if trimmed == "" {
		return nil, true
	}
	return &trimmed, false
}
