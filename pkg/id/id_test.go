package id

import (
	"strings"
	"testing"
)

func TestRandomNumeric(t *testing.T) {
	for _, size := range []int{1, 6, 32} {
		got, err := RandomNumeric(size)
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if len(got) != size {
			t.Fatalf("size %d: got length %d", size, len(got))
		}
		for _, r := range got {
			if r < '0' || r > '9' {
				t.Fatalf("size %d: non-digit %q in %q", size, r, got)
			}
		}
	}
}

func TestRandomNumericRejectsNonPositiveSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		if _, err := RandomNumeric(size); err == nil {
			t.Fatalf("size %d: expected an error", size)
		}
	}
}

func TestRandomNumericIsNotTriviallyOrdered(t *testing.T) {
	// Guard against a constant or trivially patterned generator.
	code, err := RandomNumeric(24)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(code, string(code[0])) == len(code) {
		t.Fatalf("suspiciously uniform output %q", code)
	}
}
