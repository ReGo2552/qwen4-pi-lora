package main

import (
	"slices"
	"testing"
)

func TestExamplereadGlassCutter(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"10 2\n4 4", []string{"cut:4", "cut:-"}},
	}
	for _, check := range table {
		got := readGlassCutter(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
