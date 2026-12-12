package token

import (
	"testing"
	"time"
)

func BenchmarkSign(b *testing.B) {
	tk, err := New(testKey, identity, time.Hour)
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		if _, err := tk.Sign("alice"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	tk, err := New(testKey, identity, time.Hour)
	if err != nil {
		b.Fatal(err)
	}
	signed, err := tk.Sign("alice")
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		if _, err := tk.Parse(signed); err != nil {
			b.Fatal(err)
		}
	}
}
