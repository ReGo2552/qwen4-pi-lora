package main

import (
	"slices"
	"testing"
)

func TestExamplereadCastStrokes(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"dip jade\nstroke 2\nstroke 3\nstroke 3", []string{"jade:2/0", "jade:3/0", "jade:1/2"}},
	}
	for _, check := range table {
		got := readCastStrokes(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
