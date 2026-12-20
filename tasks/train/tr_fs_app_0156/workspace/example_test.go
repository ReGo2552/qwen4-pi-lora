package main

import (
	"slices"
	"testing"
)

func TestExamplereadLoungeLetters(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"ABC\nBCD\nCDЖ", []string{"D", "Ж"}},
	}
	for _, check := range table {
		got := readLoungeLetters(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
