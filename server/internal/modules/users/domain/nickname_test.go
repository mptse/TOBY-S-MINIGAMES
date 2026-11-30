package domain

import "testing"

func TestNormalizePlayerName_Success(t *testing.T) {
	tests := []struct {
		name              string
		raw               string
		expectedDisplay   string
		expectedCanonical string
	}{
		{
			name:              "preserves casing and accents in display",
			raw:               "  Tóbý_Pro  ",
			expectedDisplay:   "Tóbý_Pro",
			expectedCanonical: "toby_pro",
		},
		{
			name:              "nfkc fullwidth and collapses spaces",
			raw:               "Ｔｏｂｙ   Ｇａｍｅ",
			expectedDisplay:   "Toby Game",
			expectedCanonical: "toby_game",
		},
		{
			name:              "strips invisible zero-width characters",
			raw:               "To\u200Bby\uFEFF",
			expectedDisplay:   "Toby",
			expectedCanonical: "toby",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			display, canonical, err := NormalizePlayerName(tc.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if display != tc.expectedDisplay {
				t.Errorf("expected display %q, got %q", tc.expectedDisplay, display)
			}
			if canonical != tc.expectedCanonical {
				t.Errorf("expected canonical %q, got %q", tc.expectedCanonical, canonical)
			}
		})
	}
}

func TestNormalizePlayerName_Errors(t *testing.T) {
	invalidInputs := []string{
		"",
		"ab",
		"Juan#1234",
		"Toby✨",
		"Τoby", // Greek Tau homoglyph
		"---",
		"aaaaaaaaaaaaaaaaaaaaaaaaa", // 25 chars
	}

	for _, raw := range invalidInputs {
		if _, _, err := NormalizePlayerName(raw); err == nil {
			t.Errorf("expected error for input %q", raw)
		}
	}
}

func TestValidateRegisteredCanonical(t *testing.T) {
	if err := ValidateRegisteredCanonical("invitado_juan"); err == nil {
		t.Error("expected error for reserved invitado_ prefix")
	}
	if err := ValidateRegisteredCanonical("guest_1234"); err == nil {
		t.Error("expected error for reserved guest_ prefix")
	}
	if err := ValidateRegisteredCanonical("toby_pro"); err != nil {
		t.Errorf("unexpected error for valid canonical name: %v", err)
	}
}
