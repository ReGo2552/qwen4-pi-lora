package main

import (
	"slices"
	"testing"
)

func TestExamplereadLedgerDitto(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a\tb\nx\n=\t=", []string{"a|b", "x", "x|-"}},
	}
	for _, check := range table {
		got := readLedgerDitto(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
