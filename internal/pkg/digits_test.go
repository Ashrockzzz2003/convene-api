package pkg

import (
	"testing"
	"unicode"
)

func TestGenerateDigits(t *testing.T) {
	code, err := GenerateDigits(6)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 6 {
		t.Fatalf("len %d", len(code))
	}
	for _, r := range code {
		if !unicode.IsDigit(r) {
			t.Fatalf("not digits %q", code)
		}
	}
}
