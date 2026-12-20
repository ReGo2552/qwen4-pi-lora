package main

import (
	"slices"
	"testing"
)

func TestExamplereadRailLedgers(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"p A\np A\np B", []string{"A>B=1"}},
	}
	for _, check := range table {
		got := readRailLedgers(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
