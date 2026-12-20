package main

import (
	"slices"
	"testing"
)

func TestExamplereadTracingLayers(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a b a c\na", []string{"c/b/a"}},
	}
	for _, check := range table {
		got := readTracingLayers(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
