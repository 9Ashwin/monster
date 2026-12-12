package id

import "testing"

func BenchmarkRandomNumeric6(b *testing.B) {
	for b.Loop() {
		if _, err := RandomNumeric(6); err != nil {
			b.Fatal(err)
		}
	}
}
