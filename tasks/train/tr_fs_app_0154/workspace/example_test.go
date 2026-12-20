package main

import (
	"slices"
	"testing"
)

func TestExamplereadWoodSamples(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"oak ash\noak oak ash\nash", []string{"1", "oak=0", "ash=1"}},
	}
	for _, check := range table {
		got := readWoodSamples(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
