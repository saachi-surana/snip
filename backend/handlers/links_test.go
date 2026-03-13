package handlers

import (
	"regexp"
	"testing"
)

func TestGenerateShortCode_Length(t *testing.T) {
	code, err := GenerateShortCode()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != 6 {
		t.Errorf("expected length 6, got %d", len(code))
	}
}

func TestGenerateShortCode_Charset(t *testing.T) {
	re := regexp.MustCompile(`^[a-zA-Z0-9]{6}$`)
	for i := 0; i < 100; i++ {
		code, err := GenerateShortCode()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !re.MatchString(code) {
			t.Errorf("code %q contains invalid characters", code)
		}
	}
}

func TestGenerateShortCode_Uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		code, err := GenerateShortCode()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		seen[code] = true
	}
	// With 62^6 = 56 billion possibilities, 1000 codes should all be unique
	if len(seen) < 990 {
		t.Errorf("too many collisions: only %d unique codes out of 1000", len(seen))
	}
}
