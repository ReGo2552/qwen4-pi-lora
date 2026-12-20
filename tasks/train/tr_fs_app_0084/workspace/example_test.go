package main

import (
	"slices"
	"testing"
)

func TestExamplereadPatchNotes(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a > b\nb > c\n? a b", []string{"a=c", "b=c"}},
	}
	for _, check := range table {
		got := readPatchNotes(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
