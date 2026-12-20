package main

import (
	"slices"
	"testing"
)

func TestExamplereadMarketTiles(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"B A\nA=cat B=", []string{"|cat"}},
	}
	for _, check := range table {
		got := readMarketTiles(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
