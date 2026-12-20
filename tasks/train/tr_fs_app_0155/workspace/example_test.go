package main

import (
	"slices"
	"testing"
)

func TestExamplereadGalleyAnchors(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"6\nmark a 2 L\nmark b 2 R\nins 2 3\ncut 3 6", []string{"a:2:L", "b:3:R", "len:6"}},
	}
	for _, check := range table {
		got := readGalleyAnchors(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
