package main

import (
	"slices"
	"testing"
)

func TestExamplereadCartonDrawers(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"10\n4 6 1", []string{"10", "1"}},
	}
	for _, check := range table {
		got := readCartonDrawers(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
