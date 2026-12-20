package main

import (
	"slices"
	"testing"
)

func TestExamplereadPaperVellum(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"А, топот\nкит\n\nA-a!", []string{"2", "2"}},
	}
	for _, check := range table {
		got := readPaperVellum(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
