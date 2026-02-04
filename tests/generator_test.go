package tests

import (
	"testing"

	"github.com/zannns/go-url-shortener/internal/shortener"
)

func TestGenerateShortCode(t *testing.T) {
	code, err := shortener.GenerateShortCode(7)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(code) != 7 {
		t.Errorf("expected code length 7, got %d", len(code))
	}

	// Verify all characters are base62
	for _, c := range code {
		if !isBase62Char(c) {
			t.Errorf("invalid character in code: %c", c)
		}
	}
}

func TestGenerateShortCode_Uniqueness(t *testing.T) {
	codes := make(map[string]bool)

	for i := 0; i < 1000; i++ {
		code, err := shortener.GenerateShortCode(7)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if codes[code] {
			t.Errorf("duplicate code generated: %s", code)
		}
		codes[code] = true
	}
}

func TestGenerateShortCode_DefaultLength(t *testing.T) {
	code, err := shortener.GenerateShortCode(0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(code) != shortener.DefaultCodeLength {
		t.Errorf("expected default code length %d, got %d", shortener.DefaultCodeLength, len(code))
	}
}

func TestHashAndEncode(t *testing.T) {
	code := shortener.HashAndEncode("test-input", 7)

	if len(code) != 7 {
		t.Errorf("expected code length 7, got %d", len(code))
	}

	// Same input should produce same output
	code2 := shortener.HashAndEncode("test-input", 7)
	if code != code2 {
		t.Errorf("expected same code for same input, got %s and %s", code, code2)
	}

	// Different input should produce different output
	code3 := shortener.HashAndEncode("different-input", 7)
	if code == code3 {
		t.Errorf("expected different codes for different inputs")
	}
}

func TestGenerateID(t *testing.T) {
	id, err := shortener.GenerateID()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if id == "" {
		t.Error("expected ID to be generated")
	}

	// Generate multiple IDs and check uniqueness
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id, err := shortener.GenerateID()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if ids[id] {
			t.Errorf("duplicate ID generated: %s", id)
		}
		ids[id] = true
	}
}

func isBase62Char(c rune) bool {
	return (c >= '0' && c <= '9') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z')
}
