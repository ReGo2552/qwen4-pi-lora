package main

import (
	"slices"
	"testing"
)

func TestExamplereadPairedHands(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A B C\nD E", []string{"A/B", "C/D", "E/bye"}},
	}
	for _, check := range table {
		got := readPairedHands(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
