package main

import (
	"slices"
	"testing"
)

func TestExamplereadStudioStools(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0 A 3\n1 B 2\n3 C 1", []string{"A:1", "B:2", "C:1"}},
	}
	for _, check := range table {
		got := readStudioStools(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
