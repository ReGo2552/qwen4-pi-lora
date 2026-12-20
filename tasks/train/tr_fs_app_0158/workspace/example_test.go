package main

import (
	"slices"
	"testing"
)

func TestExamplereadCanvasPanels(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"5\nA B C D E x y z", []string{"A E B D C", "x y z"}},
	}
	for _, check := range table {
		got := readCanvasPanels(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
