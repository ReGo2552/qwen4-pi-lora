package main

import (
	"slices"
	"testing"
)

func TestExamplereadReelOverlaps(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"ABC\nBCD\nCD", []string{"ABC", "ABCD", "ABCD"}},
	}
	for _, check := range table {
		got := readReelOverlaps(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
