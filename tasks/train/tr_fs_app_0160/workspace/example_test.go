package main

import (
	"slices"
	"testing"
)

func TestExamplereadCartonPanels(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"4 4\n4 4 4", []string{"3"}},
	}
	for _, check := range table {
		got := readCartonPanels(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
