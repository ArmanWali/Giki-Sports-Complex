package facility

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// RF-01 (M3 refactoring): the strict JSON decoding and slug extraction that were
// copy-pasted into CreateFacility, UpdateFacility, CreateSchedule and
// UpdateSchedule are now single helpers. These tests pin their behaviour.

type probePayload struct {
	Name string `json:"name"`
}

func runDecode(t *testing.T, contentType, body string, max int) (int, string, probePayload) {
	t.Helper()
	app := fiber.New()
	var got probePayload
	app.Post("/probe", func(c *fiber.Ctx) error {
		if rerr := decodeStrictJSON(c, max, &got); rerr != nil {
			return rerr.send(c)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
	req := httptest.NewRequest("POST", "/probe", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	var er ErrorResponse
	_ = json.Unmarshal(raw, &er)
	return resp.StatusCode, er.Error, got
}

func TestDecodeStrictJSON(t *testing.T) {
	cases := []struct {
		name, ct, body string
		max            int
		wantStatus     int
		wantErrPrefix  string
	}{
		{"valid", "application/json", `{"name":"Gym"}`, 64, 204, ""},
		{"valid with charset", "application/json; charset=utf-8", `{"name":"Gym"}`, 64, 204, ""},
		{"wrong content type", "text/plain", `{"name":"Gym"}`, 64, 415, "unsupported media type"},
		{"missing content type", "", `{"name":"Gym"}`, 64, 415, "unsupported media type"},
		{"empty body", "application/json", ``, 64, 400, "request body cannot be empty"},
		{"exactly at limit", "application/json", `{"name":"` + strings.Repeat("a", 64-11) + `"}`, 64, 204, ""},
		{"one byte over limit", "application/json", `{"name":"` + strings.Repeat("a", 64-10) + `"}`, 64, 413, "request body too large"},
		{"unknown field", "application/json", `{"name":"Gym","x":1}`, 64, 400, "malformed request payload"},
		{"malformed json", "application/json", `{"name":`, 64, 400, "malformed request payload"},
		{"trailing tokens", "application/json", `{"name":"a"}{"name":"b"}`, 64, 400, "malformed request payload: unexpected extra tokens"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, msg, got := runDecode(t, tc.ct, tc.body, tc.max)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, want %d (msg %q)", status, tc.wantStatus, msg)
			}
			if tc.wantErrPrefix != "" && !strings.HasPrefix(msg, tc.wantErrPrefix) {
				t.Fatalf("error = %q, want prefix %q", msg, tc.wantErrPrefix)
			}
			if tc.wantStatus == 204 && got.Name == "" {
				t.Fatalf("payload was not decoded")
			}
		})
	}
}

func TestSlugParam(t *testing.T) {
	app := fiber.New()
	app.Get("/f/:slug", func(c *fiber.Ctx) error {
		slug, rerr := slugParam(c)
		if rerr != nil {
			return rerr.send(c)
		}
		return c.SendString(slug)
	})
	cases := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{"/f/squash-court", 200, "squash-court"},
		{"/f/gym%20hall", 200, "gym hall"},
		{"/f/%20%20", 404, ""},
	}
	for _, tc := range cases {
		resp, err := app.Test(httptest.NewRequest("GET", tc.path, nil))
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != tc.wantStatus {
			t.Fatalf("%s: status = %d, want %d", tc.path, resp.StatusCode, tc.wantStatus)
		}
		if tc.wantStatus == 200 && string(body) != tc.wantBody {
			t.Fatalf("%s: body = %q, want %q", tc.path, body, tc.wantBody)
		}
	}
}

func TestParseFlexibleTimestamp(t *testing.T) {
	ok := []string{"2026-12-03T10:00:00Z", "2026-12-03T10:00:00+05:00", "2026-12-03T10:00", "2026-12-03T10:00:00"}
	for _, in := range ok {
		if _, err := parseFlexibleTimestamp(in); err != nil {
			t.Errorf("parseFlexibleTimestamp(%q) unexpected error: %v", in, err)
		}
	}
	for _, in := range []string{"03/12/2026", "2026-12-03", "tomorrow"} {
		if _, err := parseFlexibleTimestamp(in); err == nil {
			t.Errorf("parseFlexibleTimestamp(%q) expected error", in)
		}
	}
}

func TestOptionalClearable(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		name      string
		in        *string
		wantVal   *string
		wantClear bool
	}{
		{"absent field leaves value untouched", nil, nil, false},
		{"blank string clears", str("   "), nil, true},
		{"value is trimmed", str("  Varsity trials "), str("Varsity trials"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			val, clear := optionalClearable(tc.in)
			if clear != tc.wantClear {
				t.Fatalf("clear = %v, want %v", clear, tc.wantClear)
			}
			if (val == nil) != (tc.wantVal == nil) || (val != nil && *val != *tc.wantVal) {
				t.Fatalf("value = %v, want %v", val, tc.wantVal)
			}
		})
	}
}
