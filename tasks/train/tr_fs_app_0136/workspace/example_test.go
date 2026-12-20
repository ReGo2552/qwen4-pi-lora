package main

import (
	"slices"
	"testing"
)

func TestExamplereadCargoIndex(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"8 3\n2 2\n2 2", []string{"ok 2,2", "no 2,2"}},
	}
	for _, check := range table {
		got := readCargoIndex(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
