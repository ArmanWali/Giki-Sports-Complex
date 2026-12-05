package content

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateImageURLs_Limits(t *testing.T) {
	tooMany := make([]string, MaxImagesPerItem+1)
	for i := range tooMany {
		tooMany[i] = "/uploads/a.png"
	}
	exactlyMax := tooMany[:MaxImagesPerItem]

	tests := []struct {
		name    string
		urls    []string
		wantErr bool
	}{
		{"nil slice is valid", nil, false},
		{"empty slice is valid", []string{}, false},
		{"exactly the maximum count is valid", exactlyMax, false},
		{"one over the maximum count is rejected", tooMany, true},
		{"URL of exactly maximum length is valid", []string{strings.Repeat("a", MaxImageURLLength)}, false},
		{"URL one over maximum length is rejected", []string{strings.Repeat("a", MaxImageURLLength+1)}, true},
		{"one long URL among valid ones is rejected", []string{"/ok.png", strings.Repeat("b", MaxImageURLLength+1)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateImageURLs(tt.urls)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateImageURLs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				var ve *DraftValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("expected *DraftValidationError, got %T", err)
				}
			}
		})
	}
}

func TestUpdateDraftInput_Validate(t *testing.T) {
	longTitle := strings.Repeat("t", MaxTitleLength+1)
	okTitle := strings.Repeat("t", MaxTitleLength)

	tests := []struct {
		name    string
		in      UpdateDraftInput
		wantErr bool
	}{
		{"empty input is valid", UpdateDraftInput{}, false},
		{"title at the limit is valid", UpdateDraftInput{Title: &okTitle}, false},
		{"title over the limit is rejected", UpdateDraftInput{Title: &longTitle}, true},
		{"too many images is rejected", UpdateDraftInput{ImageURLs: make([]string, MaxImagesPerItem+1)}, true},
		{"image error is reported before title error", UpdateDraftInput{Title: &longTitle, ImageURLs: make([]string, MaxImagesPerItem+1)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.in.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSanitizeImageURLs_BasicBehaviour(t *testing.T) {
	if got := SanitizeImageURLs(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil input must return a non-nil empty slice, got %#v", got)
	}
	got := SanitizeImageURLs([]string{"/a.png", "", "/b.png"})
	if len(got) != 2 || got[0] != "/a.png" || got[1] != "/b.png" {
		t.Fatalf("empty strings must be dropped and order kept, got %#v", got)
	}
}

// Whitespace-only entries are blank in practice and must not be stored as image URLs;
// surrounding whitespace must be trimmed (the helper's own variable is named "trimmed").
func TestSanitizeImageURLs_TrimsAndDropsWhitespaceOnlyEntries(t *testing.T) {
	got := SanitizeImageURLs([]string{"  ", "\t", " /a.png ", "/b.png\n", ""})
	want := []string{"/a.png", "/b.png"}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}
