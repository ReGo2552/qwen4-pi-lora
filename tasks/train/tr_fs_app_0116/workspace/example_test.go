package main

import (
	"slices"
	"testing"
)

func TestExamplereadStudioFader(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A touch\nB release\nA set 8", []string{"A:8"}},
	}
	for _, check := range table {
		got := readStudioFader(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
